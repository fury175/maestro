package jobs

import (
	"github.com/booscaaa/go-paginate/v4/paginate"
	"github.com/jackc/pgx/v5/pgtype"

	repo "github.com/fury175/maestro/backend/internal/adapters/postgresql/sqlc"
)

type CreateJobPayload struct {
	Body struct {
		WorkflowId    int64          `json:"workflow_id"`
		Title         string         `json:"title" minLength:"2"`
		Payload       map[string]any `json:"payload,omitempty"`
		CredentialIds []int64        `json:"credential_ids,omitempty"`
	}
}

type CreateJobResponse struct {
	Body GetJobResult
}

type GetJobParam struct {
	Id int64 `path:"id"`
}

// GetJobResult is a job with payload/result decoded and its credential ids attached.
type GetJobResult struct {
	ID            int64              `json:"id"`
	WorkflowID    int64              `json:"workflow_id"`
	Title         string             `json:"title"`
	Status        repo.JobStatus     `json:"status"`
	Payload       map[string]any     `json:"payload"`
	Result        map[string]any     `json:"result"`
	Retries       int32              `json:"retries"`
	CreatedAt     pgtype.Timestamptz `json:"created_at"`
	UpdatedAt     pgtype.Timestamptz `json:"updated_at"`
	CredentialIds []int64            `json:"credential_ids"`
}

type GetJobResponse struct {
	Body GetJobResult
}

type DeleteJobParam struct {
	Id   int64 `path:"id"`
	Hard bool  `query:"hard"`
}

type DeleteJobResponse struct{}

type UpdateJobPayload struct {
	Id   int64 `path:"id"`
	Body struct {
		Title         *string        `json:"title,omitempty" minLength:"2"`
		Payload       map[string]any `json:"payload,omitempty"`
		CredentialIds []int64        `json:"credential_ids,omitempty"`
	}
}

type UpdateJobResponse struct {
	Body GetJobResult
}

type RestoreJobParam struct {
	Id int64 `path:"id"`
}

type RestoreJobResponse struct{}

type UpdateJobStatusPayload struct {
	Id   int64 `path:"id"`
	Body struct {
		Status string `json:"status" enum:"queued,running,success,failed"`
	}
}

type UpdateJobStatusResponse struct {
	Body GetJobResult
}

type GetJobsParams struct {
	Id           int64    `path:"id" doc:"Workflow id — jobs are always listed under their workflow"`
	Cursor       string   `query:"cursor" doc:"Opaque cursor from links.next of the previous page; omit for the first page"`
	Limit        int      `query:"limit" default:"10" minimum:"1" maximum:"100"`
	Search       string   `query:"search" doc:"Case-insensitive substring match on title"`
	Sort         []string `query:"sort" default:"-created_at,-id" enum:"id,-id,workflow_id,-workflow_id,title,-title,status,-status,retries,-retries,created_at,-created_at,updated_at,-updated_at" doc:"Sort columns and directions; - prefix for descending"`
	SearchFields []string `query:"search_fields" default:"title" enum:"title" doc:"Columns to search in"`
	Deleted      bool     `query:"deleted" doc:"Return soft-deleted jobs instead of active ones"`
}

type ListJobsResponse struct {
	Body paginate.CursorPage[repo.GetJobRow]
}
