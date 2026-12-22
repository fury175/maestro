package credentials

import (
	"context"
	"errors"
	"net/url"

	"github.com/booscaaa/go-paginate/v4/paginate"
	pgdb "github.com/fury175/maestro/backend/internal/adapters/postgresql"
	repo "github.com/fury175/maestro/backend/internal/adapters/postgresql/sqlc"
	"github.com/fury175/maestro/backend/internal/crypto"
	"github.com/jackc/pgx/v5"
)

var (
	ErrCredentialExists   = errors.New("credential already exists")
	ErrCredentialNotFound = errors.New("credential not found")
	ErrCredentialInUse    = errors.New("credential is used by jobs")
)

type Service interface {
	GetCredentials(ctx context.Context, userID string, args GetCredentialsParams, baseURL *url.URL) (paginate.CursorPage[repo.GetCredentialRow], error)
	CreateCredential(ctx context.Context, userID string, args CreateCredentialPayload) (repo.CreateCredentialRow, error)
	GetCredential(ctx context.Context, userID string, args GetCredentialParam) (repo.GetCredentialRow, error)
	UpdateCredential(ctx context.Context, userID string, args UpdateCredentialPayload) (repo.UpdateCredentialRow, error)
	DeleteCredential(ctx context.Context, userID string, args DeleteCredentialParam) error
	RestoreCredential(ctx context.Context, userID string, args RestoreCredentialParam) error
	ValidateCredentials(ctx context.Context, userID string, ids []int64) error
}

type svc struct {
	repo   repo.Querier
	db     *pgdb.PgxDB
	cipher *crypto.Cipher
}

func NewService(repo repo.Querier, db *pgdb.PgxDB, cipher *crypto.Cipher) Service {
	return &svc{repo: repo, db: db, cipher: cipher}
}

func (s *svc) GetCredentials(ctx context.Context, userID string, args GetCredentialsParams, baseURL *url.URL) (paginate.CursorPage[repo.GetCredentialRow], error) {
	where := "user_id = ? and is_deleted = false"
	if args.Deleted {
		where = "user_id = ? and is_deleted = true"
	}

	b := paginate.NewBuilder().
		Table("credentials").
		Model(repo.Credential{}).
		Select("id", "name", "provider", "key_version", "created_at", "updated_at").
		Where(where, userID)

	return pgdb.ListPage[repo.GetCredentialRow](ctx, s.db, b, pgdb.PageQuery{
		Cursor:       args.Cursor,
		Limit:        args.Limit,
		Sort:         args.Sort,
		Search:       args.Search,
		SearchFields: args.SearchFields,
	}, baseURL)
}

func (s *svc) CreateCredential(ctx context.Context, userID string, args CreateCredentialPayload) (repo.CreateCredentialRow, error) {
	enc, err := s.cipher.Encrypt(args.Body.Secret)
	if err != nil {
		return repo.CreateCredentialRow{}, err
	}

	creds, err := s.repo.CreateCredential(ctx, repo.CreateCredentialParams{
		UserID:   userID,
		Name:     args.Body.Name,
		Provider: args.Body.Provider,
		Secret:   []byte(enc),
	})
	if err != nil {
		if pgdb.IsUniqueViolation(err) {
			return repo.CreateCredentialRow{}, ErrCredentialExists
		}
		return repo.CreateCredentialRow{}, err
	}
	return creds, nil
}

func (s *svc) GetCredential(ctx context.Context, userID string, args GetCredentialParam) (repo.GetCredentialRow, error) {
	row, err := s.repo.GetCredential(ctx, repo.GetCredentialParams{
		ID:     args.Id,
		UserID: userID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return repo.GetCredentialRow{}, ErrCredentialNotFound
		}
		return repo.GetCredentialRow{}, err
	}

	return row, nil
}

func (s *svc) UpdateCredential(ctx context.Context, userID string, args UpdateCredentialPayload) (repo.UpdateCredentialRow, error) {
	enc, err := s.cipher.Encrypt(args.Body.Secret)
	if err != nil {
		return repo.UpdateCredentialRow{}, err
	}

	row, err := s.repo.UpdateCredential(ctx, repo.UpdateCredentialParams{
		Name:       args.Body.Name,
		Provider:   args.Body.Provider,
		Secret:     []byte(enc),
		KeyVersion: 1, // TODO: current key version once rotation lands
		ID:         args.Id,
		UserID:     userID,
	})
	if err != nil {
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			return repo.UpdateCredentialRow{}, ErrCredentialNotFound
		case pgdb.IsUniqueViolation(err):
			return repo.UpdateCredentialRow{}, ErrCredentialExists
		default:
			return repo.UpdateCredentialRow{}, err
		}
	}

	return row, nil
}

func (s *svc) DeleteCredential(ctx context.Context, userID string, args DeleteCredentialParam) error {
	var (
		rows int64
		err  error
	)
	if args.Hard {
		rows, err = s.repo.HardDeleteCredential(ctx, repo.HardDeleteCredentialParams{
			ID:     args.Id,
			UserID: userID,
		})
	} else {
		rows, err = s.repo.SoftDeleteCredential(ctx, repo.SoftDeleteCredentialParams{
			ID:     args.Id,
			UserID: userID,
		})
	}
	if err != nil {
		// is a restricting FK
		if pgdb.IsForeignKeyViolation(err) {
			return ErrCredentialInUse
		}
		return err
	}
	if rows == 0 {
		return ErrCredentialNotFound
	}
	return nil
}

func (s *svc) RestoreCredential(ctx context.Context, userID string, args RestoreCredentialParam) error {
	rows, err := s.repo.RestoreCredential(ctx, repo.RestoreCredentialParams{
		ID:     args.Id,
		UserID: userID,
	})
	if err != nil {
		// another active credential already owns this name
		if pgdb.IsUniqueViolation(err) {
			return ErrCredentialExists
		}
		return err
	}
	if rows == 0 {
		return ErrCredentialNotFound
	}
	return nil
}

func (s *svc) ValidateCredentials(ctx context.Context, userID string, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	found, err := s.repo.ListCredentialsByIds(ctx, repo.ListCredentialsByIdsParams{
		CredentialIds: ids,
		UserID:        userID,
	})
	if err != nil {
		return err
	}
	if len(found) != len(ids) {
		return ErrCredentialNotFound
	}
	return nil
}
