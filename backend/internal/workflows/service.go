package workflows

import (
	"context"
	"errors"
	"net/url"

	"github.com/booscaaa/go-paginate/v4/paginate"
	pgdb "github.com/fury175/maestro/backend/internal/adapters/postgresql"
	repo "github.com/fury175/maestro/backend/internal/adapters/postgresql/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

var (
	ErrWorkflowNotFound = errors.New("workflow not found")
	ErrWorkflowInUse    = errors.New("workflow has jobs")
)

type Service interface {
	CreateWorkflow(ctx context.Context, userID string, args CreateWorkflowPayload) (GetWorkflowResult, error)
	GetWorkflow(ctx context.Context, userID string, args GetWorkflowParam) (GetWorkflowResult, error)
	GetWorkflows(ctx context.Context, userID string, args GetWorkflowsParams, baseURL *url.URL) (paginate.CursorPage[WorkflowListItem], error)
	UpdateWorkflow(ctx context.Context, userID string, args UpdateWorkflowPayload) (GetWorkflowResult, error)
	DeleteWorkflow(ctx context.Context, userID string, args DeleteWorkflowParam) error
	RestoreWorkflow(ctx context.Context, userID string, args RestoreWorkflowParam) error
}

type svc struct {
	repo repo.Querier
	db   *pgdb.PgxDB
}

func NewService(repo repo.Querier, db *pgdb.PgxDB) Service {
	return &svc{repo: repo, db: db}
}

func (s *svc) GetWorkflows(ctx context.Context, userID string, args GetWorkflowsParams, baseURL *url.URL) (paginate.CursorPage[WorkflowListItem], error) {
	where := "user_id = ? and is_deleted = false"
	if args.Deleted {
		where = "user_id = ? and is_deleted = true"
	}

	b := paginate.NewBuilder().
		Table("workflows").
		Model(repo.Workflow{}).
		Select("id", "title", "description", "organization_id", "note", "created_at", "updated_at", "coalesce(jc.job_count, 0) as job_count").
		LeftJoin("(select workflow_id, count(*) as job_count from jobs where is_deleted = false group by workflow_id) as jc", "jc.workflow_id = workflows.id").
		Where(where, userID)

	return pgdb.ListPage[WorkflowListItem](ctx, s.db, b, pgdb.PageQuery{
		Cursor:       args.Cursor,
		Limit:        args.Limit,
		Sort:         args.Sort,
		Search:       args.Search,
		SearchFields: args.SearchFields,
	}, baseURL)
}

func (s *svc) CreateWorkflow(ctx context.Context, userID string, args CreateWorkflowPayload) (GetWorkflowResult, error) {
	row, err := s.repo.CreateWorkflow(ctx, repo.CreateWorkflowParams{
		UserID:         userID,
		Title:          args.Body.Title,
		Description:    toPgText(args.Body.Description),
		OrganizationID: toPgText(args.Body.OrganizationID),
		Note:           toPgText(args.Body.Note),
		Meta:           args.Body.Meta,
	})
	if err != nil {
		return GetWorkflowResult{}, err
	}
	return s.GetWorkflow(ctx, userID, GetWorkflowParam{Id: row.ID})
}

func (s *svc) GetWorkflow(ctx context.Context, userID string, args GetWorkflowParam) (GetWorkflowResult, error) {
	row, err := s.repo.GetWorkflow(ctx, repo.GetWorkflowParams{
		ID:     args.Id,
		UserID: userID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return GetWorkflowResult{}, ErrWorkflowNotFound
		}
		return GetWorkflowResult{}, err
	}

	return GetWorkflowResult{
		ID:             row.ID,
		Title:          row.Title,
		Description:    fromPgText(row.Description),
		OrganizationID: fromPgText(row.OrganizationID),
		Note:           fromPgText(row.Note),
		Meta:           row.Meta,
		JobCount:       row.JobCount,
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      row.UpdatedAt,
	}, nil
}

func (s *svc) DeleteWorkflow(ctx context.Context, userID string, args DeleteWorkflowParam) error {
	var (
		rows int64
		err  error
	)
	if args.Hard {
		rows, err = s.repo.HardDeleteWorkflow(ctx, repo.HardDeleteWorkflowParams{
			ID:     args.Id,
			UserID: userID,
		})
	} else {
		rows, err = s.repo.SoftDeleteWorkflow(ctx, repo.SoftDeleteWorkflowParams{
			ID:     args.Id,
			UserID: userID,
		})
	}
	if err != nil {
		// is a restricting FK
		if pgdb.IsForeignKeyViolation(err) {
			return ErrWorkflowInUse
		}
		return err
	}
	if rows == 0 {
		return ErrWorkflowNotFound
	}
	return nil
}

func (s *svc) UpdateWorkflow(ctx context.Context, userID string, args UpdateWorkflowPayload) (GetWorkflowResult, error) {
	row, err := s.repo.UpdateWorkflow(ctx, repo.UpdateWorkflowParams{
		ID:          args.Id,
		UserID:      userID,
		Title:       args.Body.Title,
		Description: toPgText(args.Body.Description),
		Note:        toPgText(args.Body.Note),
		Meta:        args.Body.Meta,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return GetWorkflowResult{}, ErrWorkflowNotFound
		}
		return GetWorkflowResult{}, err
	}

	return s.GetWorkflow(ctx, userID, GetWorkflowParam{Id: row.ID})
}

func (s *svc) RestoreWorkflow(ctx context.Context, userID string, args RestoreWorkflowParam) error {
	rows, err := s.repo.RestoreWorkflow(ctx, repo.RestoreWorkflowParams{
		ID:     args.Id,
		UserID: userID,
	})
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrWorkflowNotFound
	}
	return nil
}

func toPgText(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

func fromPgText(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}
