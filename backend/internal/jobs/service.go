package jobs

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/booscaaa/go-paginate/v4/paginate"
	pgdb "github.com/fury175/maestro/backend/internal/adapters/postgresql"
	repo "github.com/fury175/maestro/backend/internal/adapters/postgresql/sqlc"
	"github.com/fury175/maestro/backend/internal/credentials"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

var (
	ErrJobNotFound       = errors.New("job not found")
	ErrWorkflowNotFound  = errors.New("workflow not found")
	ErrNoUpdateFields    = errors.New("no updatable fields provided")
	ErrInvalidTransition = errors.New("invalid status transition")
)

type Service interface {
	CreateJob(ctx context.Context, userID string, args CreateJobPayload) (GetJobResult, error)
	GetJob(ctx context.Context, userID string, args GetJobParam) (GetJobResult, error)
	GetJobs(ctx context.Context, userID string, args GetJobsParams, baseURL *url.URL) (paginate.CursorPage[repo.GetJobRow], error)
	UpdateJob(ctx context.Context, userID string, args UpdateJobPayload) (GetJobResult, error)
	UpdateJobStatus(ctx context.Context, userID string, args UpdateJobStatusPayload) (GetJobResult, error)
	DeleteJob(ctx context.Context, userID string, args DeleteJobParam) error
	RestoreJob(ctx context.Context, userID string, args RestoreJobParam) error
}

type svc struct {
	repo  repo.Querier
	db    *pgdb.PgxDB
	creds credentials.Service
}

func NewService(q repo.Querier, db *pgdb.PgxDB, creds credentials.Service) Service {
	return &svc{repo: q, db: db, creds: creds}
}

func (s *svc) GetJobs(ctx context.Context, userID string, args GetJobsParams, baseURL *url.URL) (paginate.CursorPage[repo.GetJobRow], error) {
	where := "user_id = ? and workflow_id = ? and is_deleted = false"
	if args.Deleted {
		where = "user_id = ? and workflow_id = ? and is_deleted = true"
	}

	b := paginate.NewBuilder().
		Table("jobs").
		Model(repo.Job{}).
		Select("id", "workflow_id", "title", "status", "payload", "result", "retries", "created_at", "updated_at").
		Where(where, userID, args.Id)

	return pgdb.ListPage[repo.GetJobRow](ctx, s.db, b, pgdb.PageQuery{
		Cursor:       args.Cursor,
		Limit:        args.Limit,
		Sort:         args.Sort,
		Search:       args.Search,
		SearchFields: args.SearchFields,
	}, baseURL)
}

func (s *svc) CreateJob(ctx context.Context, userID string, args CreateJobPayload) (GetJobResult, error) {
	credentialIds := dedupe(args.Body.CredentialIds)
	if err := s.creds.ValidateCredentials(ctx, userID, credentialIds); err != nil {
		return GetJobResult{}, err
	}

	var jobID int64
	err := s.db.WithTransaction(ctx, func(q repo.Querier) error {
		// the FK alone would accept a soft-deleted or another user's workflow
		rows, err := q.ValidateWorkflow(ctx, repo.ValidateWorkflowParams{
			ID:     args.Body.WorkflowId,
			UserID: userID,
		})
		if err != nil {
			return err
		}
		if rows == 0 {
			return ErrWorkflowNotFound
		}

		created, err := q.CreateJob(ctx, repo.CreateJobParams{
			WorkflowID: args.Body.WorkflowId,
			UserID:     userID,
			Title:      args.Body.Title,
			Payload:    args.Body.Payload,
		})
		if err != nil {
			// workflow_id is the only FK on jobs
			if pgdb.IsForeignKeyViolation(err) {
				return ErrWorkflowNotFound
			}
			return err
		}
		jobID = created.ID

		if len(credentialIds) > 0 {
			if _, err := q.AttachJobCredentials(ctx, repo.AttachJobCredentialsParams{
				JobID:         created.ID,
				CredentialIds: credentialIds,
			}); err != nil {
				// job_id was just created; only credential_id can fail here
				if pgdb.IsForeignKeyViolation(err) {
					return credentials.ErrCredentialNotFound
				}
				return err
			}
		}
		return nil
	})
	if err != nil {
		return GetJobResult{}, err
	}

	return s.GetJob(ctx, userID, GetJobParam{Id: jobID})
}

func (s *svc) GetJob(ctx context.Context, userID string, args GetJobParam) (GetJobResult, error) {
	row, err := s.repo.GetJob(ctx, repo.GetJobParams{
		ID:     args.Id,
		UserID: userID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return GetJobResult{}, ErrJobNotFound
		}
		return GetJobResult{}, err
	}

	credentialIds, err := s.repo.ListJobCredentialIds(ctx, args.Id)
	if err != nil {
		return GetJobResult{}, err
	}
	if credentialIds == nil {
		credentialIds = []int64{}
	}

	return GetJobResult{
		ID:            row.ID,
		WorkflowID:    row.WorkflowID,
		Title:         row.Title,
		Status:        row.Status,
		Payload:       row.Payload,
		Result:        row.Result,
		Retries:       row.Retries,
		CreatedAt:     row.CreatedAt,
		UpdatedAt:     row.UpdatedAt,
		CredentialIds: credentialIds,
	}, nil
}

func (s *svc) DeleteJob(ctx context.Context, userID string, args DeleteJobParam) error {
	var (
		rows int64
		err  error
	)
	if args.Hard {
		rows, err = s.repo.HardDeleteJob(ctx, repo.HardDeleteJobParams{
			ID:     args.Id,
			UserID: userID,
		})
	} else {
		rows, err = s.repo.SoftDeleteJob(ctx, repo.SoftDeleteJobParams{
			ID:     args.Id,
			UserID: userID,
		})
	}
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrJobNotFound
	}
	return nil
}

func (s *svc) UpdateJob(ctx context.Context, userID string, args UpdateJobPayload) (GetJobResult, error) {
	if args.Body.Title == nil && args.Body.Payload == nil && args.Body.CredentialIds == nil {
		return GetJobResult{}, ErrNoUpdateFields
	}

	credentialIds := args.Body.CredentialIds
	if credentialIds != nil {
		credentialIds = dedupe(credentialIds)
		if err := s.creds.ValidateCredentials(ctx, userID, credentialIds); err != nil {
			return GetJobResult{}, err
		}
	}

	title := pgtype.Text{}
	if args.Body.Title != nil {
		title = pgtype.Text{String: *args.Body.Title, Valid: true}
	}

	err := s.db.WithTransaction(ctx, func(q repo.Querier) error {
		if _, err := q.UpdateJob(ctx, repo.UpdateJobParams{
			ID:      args.Id,
			UserID:  userID,
			Title:   title,
			Payload: args.Body.Payload,
		}); err != nil {
			return err
		}

		if credentialIds != nil {
			if err := q.DetachJobCredentials(ctx, args.Id); err != nil {
				return err
			}
			if len(credentialIds) > 0 {
				if _, err := q.AttachJobCredentials(ctx, repo.AttachJobCredentialsParams{
					JobID:         args.Id,
					CredentialIds: credentialIds,
				}); err != nil {
					// job_id exists; only credential_id can fail here
					if pgdb.IsForeignKeyViolation(err) {
						return credentials.ErrCredentialNotFound
					}
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return GetJobResult{}, ErrJobNotFound
		}
		return GetJobResult{}, err
	}

	return s.GetJob(ctx, userID, GetJobParam{Id: args.Id})
}

func (s *svc) UpdateJobStatus(ctx context.Context, userID string, args UpdateJobStatusPayload) (GetJobResult, error) {
	_, err := s.repo.UpdateJobStatus(ctx, repo.UpdateJobStatusParams{
		ID:     args.Id,
		UserID: userID,
		Status: repo.JobStatus(args.Body.Status),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			current, err := s.repo.GetJob(ctx, repo.GetJobParams{
				ID:     args.Id,
				UserID: userID,
			})
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return GetJobResult{}, ErrJobNotFound
				}
				return GetJobResult{}, err
			}
			return GetJobResult{}, fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, current.Status, args.Body.Status)
		}
		return GetJobResult{}, err
	}
	return s.GetJob(ctx, userID, GetJobParam{Id: args.Id})
}

func (s *svc) RestoreJob(ctx context.Context, userID string, args RestoreJobParam) error {
	rows, err := s.repo.RestoreJob(ctx, repo.RestoreJobParams{
		ID:     args.Id,
		UserID: userID,
	})
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrJobNotFound
	}
	return nil
}

// dedupe returns ids with duplicates removed, preserving order.
func dedupe(ids []int64) []int64 {
	seen := make(map[int64]struct{}, len(ids))
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}
