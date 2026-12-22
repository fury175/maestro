-- name: CreateJob :one
insert into jobs (workflow_id, user_id, title, payload)
values (@workflow_id, @user_id, @title, coalesce(@payload, '{}'::jsonb))
returning id, workflow_id, title, status, created_at, updated_at;

-- name: GetJob :one
select id, workflow_id, title, status, payload, result, retries, created_at, updated_at
from jobs
where id = @id and user_id = @user_id and is_deleted = false;

-- name: UpdateJob :one
update jobs
set title = coalesce(sqlc.narg('title'), title),
    payload = coalesce(sqlc.narg('payload'), payload),
    updated_at = now()
where id = @id and user_id = @user_id and is_deleted = false
returning id, workflow_id, title, status, payload, created_at, updated_at;

-- name: UpdateJobStatus :one
update jobs
set status = @status, updated_at = now()
where id = @id and user_id = @user_id and is_deleted = false
  and status = any (case @status::job_status
          when 'queued'  then array['pending', 'failed', 'success']::job_status[]
          when 'running' then array['queued']::job_status[]
          when 'success' then array['running']::job_status[]
          when 'failed'  then array['queued', 'running']::job_status[]
          else '{}'::job_status[]
        end)
returning id, status, updated_at;

-- name: AttachJobCredentials :execrows
insert into job_credentials (job_id, credential_id)
select @job_id, unnest(@credential_ids::bigint[])
on conflict do nothing;

-- name: DetachJobCredentials :exec
delete from job_credentials
where job_id = @job_id;

-- name: ListJobCredentialIds :many
select credential_id from job_credentials
where job_id = @job_id;

-- name: SoftDeleteJob :execrows
update jobs
set is_deleted = true, updated_at = now()
where id = @id and user_id = @user_id and is_deleted = false;

-- name: RestoreJob :execrows
update jobs
set is_deleted = false, updated_at = now()
where id = @id and user_id = @user_id and is_deleted = true;

-- name: HardDeleteJob :execrows
delete from jobs
where id = @id and user_id = @user_id;
