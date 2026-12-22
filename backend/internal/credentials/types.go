package credentials

import (
	"github.com/booscaaa/go-paginate/v4/paginate"
	repo "github.com/fury175/maestro/backend/internal/adapters/postgresql/sqlc"
)

type CreateCredentialPayload struct {
	Body struct {
		Name     string `json:"name" minLength:"2"`
		Provider string `json:"provider" minLength:"2"`
		Secret   string `json:"secret" minLength:"2"`
	}
}

type CreateCredentialResponse struct {
	Body repo.CreateCredentialRow
}

type GetCredentialParam struct {
	Id int64 `path:"id"`
}

type GetCredentialResponse struct {
	Body repo.GetCredentialRow
}

type UpdateCredentialPayload struct {
	Id   int64 `path:"id"`
	Body struct {
		Name     string `json:"name" minLength:"2"`
		Provider string `json:"provider" minLength:"2"`
		Secret   string `json:"secret" minLength:"2"`
	}
}

type UpdateCredentialResponse struct {
	Body repo.UpdateCredentialRow
}

type DeleteCredentialParam struct {
	Id   int64 `path:"id"`
	Hard bool  `query:"hard"`
}

// DeleteCredentialResponse has no Body field, so huma responds with 204 No Content.
type DeleteCredentialResponse struct{}

type RestoreCredentialParam struct {
	Id int64 `path:"id"`
}

// RestoreCredentialResponse has no Body field, so huma responds with 204 No Content.
type RestoreCredentialResponse struct{}

type GetCredentialsParams struct {
	Cursor       string   `query:"cursor" doc:"Opaque cursor from links.next of the previous page; omit for the first page"`
	Limit        int      `query:"limit" default:"10" minimum:"1" maximum:"100"`
	Search       string   `query:"search" doc:"Case-insensitive substring match on name and provider"`
	Sort         []string `query:"sort" default:"-created_at,-id" enum:"id,-id,name,-name,provider,-provider,created_at,-created_at,updated_at,-updated_at" doc:"Sort columns and directions; - prefix for descending"`
	SearchFields []string `query:"search_fields" default:"name,provider" enum:"name,provider" doc:"Columns to search in"`
	Deleted      bool     `query:"deleted" doc:"Return soft-deleted credentials instead of active ones"`
}

type ListCredentialsResponse struct {
	Body paginate.CursorPage[repo.GetCredentialRow]
}
