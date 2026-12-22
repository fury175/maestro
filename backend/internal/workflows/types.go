package workflows

import (
	"github.com/booscaaa/go-paginate/v4/paginate"
	"github.com/jackc/pgx/v5/pgtype"
)

type CreateWorkflowPayload struct {
	Body struct {
		Title          string         `json:"title" minLength:"2"`
		Description    *string        `json:"description,omitempty"`
		OrganizationID *string        `json:"organization_id,omitempty"`
		Note           *string        `json:"note,omitempty"`
		Meta           map[string]any `json:"meta,omitempty"`
	}
}

type CreateWorkflowResponse struct {
	Body GetWorkflowResult
}

type GetWorkflowParam struct {
	Id int64 `path:"id"`
}

// GetWorkflowResult is a workflow with meta decoded into a JSON object.
type GetWorkflowResult struct {
	ID             int64              `json:"id"`
	Title          string             `json:"title"`
	Description    *string            `json:"description"`
	OrganizationID *string            `json:"organization_id"`
	Note           *string            `json:"note"`
	Meta           map[string]any     `json:"meta"`
	JobCount       int64              `json:"job_count"`
	CreatedAt      pgtype.Timestamptz `json:"created_at"`
	UpdatedAt      pgtype.Timestamptz `json:"updated_at"`
}

type GetWorkflowResponse struct {
	Body GetWorkflowResult
}

type DeleteWorkflowParam struct {
	Id   int64 `path:"id"`
	Hard bool  `query:"hard"`
}

// DeleteWorkflowResponse has no Body field, so huma responds with 204 No Content.
type DeleteWorkflowResponse struct{}

type UpdateWorkflowPayload struct {
	Id   int64 `path:"id"`
	Body struct {
		Title       string         `json:"title" minLength:"2"`
		Description *string        `json:"description,omitempty"`
		Note        *string        `json:"note,omitempty"`
		Meta        map[string]any `json:"meta,omitempty"`
	}
}

type UpdateWorkflowResponse struct {
	Body GetWorkflowResult
}

type RestoreWorkflowParam struct {
	Id int64 `path:"id"`
}

// RestoreWorkflowResponse has no Body field, so huma responds with 204 No Content.
type RestoreWorkflowResponse struct{}

type GetWorkflowsParams struct {
	Cursor       string   `query:"cursor" doc:"Opaque cursor from links.next of the previous page; omit for the first page"`
	Limit        int      `query:"limit" default:"10" minimum:"1" maximum:"100"`
	Search       string   `query:"search" doc:"Case-insensitive substring match on title and description"`
	Sort         []string `query:"sort" default:"-created_at,-id" enum:"id,-id,title,-title,description,-description,note,-note,created_at,-created_at,updated_at,-updated_at,job_count,-job_count" doc:"Sort columns and directions; - prefix for descending"`
	SearchFields []string `query:"search_fields" default:"title,description" enum:"title,description" doc:"Columns to search in"`
	Deleted      bool     `query:"deleted" doc:"Return soft-deleted workflows instead of active ones"`
}

// WorkflowListItem is the list projection of a workflow: the plain columns
// plus the live job count from the joined aggregate. Its json tags double
// as the pagination cursor columns (id, created_at).
type WorkflowListItem struct {
	ID             int64              `json:"id"`
	Title          string             `json:"title"`
	Description    pgtype.Text        `json:"description"`
	OrganizationID pgtype.Text        `json:"organization_id"`
	Note           pgtype.Text        `json:"note"`
	CreatedAt      pgtype.Timestamptz `json:"created_at"`
	UpdatedAt      pgtype.Timestamptz `json:"updated_at"`
	JobCount       int64              `json:"job_count"`
}

type ListWorkflowsResponse struct {
	Body paginate.CursorPage[WorkflowListItem]
}
