-- name: CreateWorkflow :one
insert into workflows (user_id, title, description, organization_id, note, meta)
values (@user_id, @title, @description, @organization_id, @note, coalesce(@meta, '{}'::jsonb))
returning id, title, description, note, created_at, updated_at;

-- name: GetWorkflow :one
select w.id, w.title, w.description, w.organization_id, w.note, w.meta, w.created_at, w.updated_at,
    count(j.id) as job_count
from workflows w
left join jobs j on j.workflow_id = w.id and j.is_deleted = false
where w.id = @id and w.user_id = @user_id and w.is_deleted = false
group by w.id;

-- name: ValidateWorkflow :execrows
select 1 from workflows
where id = @id and user_id = @user_id and is_deleted = false;

-- name: UpdateWorkflow :one
update workflows
set title = @title, description = @description, note = @note, meta = coalesce(@meta, '{}'::jsonb), updated_at = now()
where id = @id and user_id = @user_id and is_deleted = false
returning id, title, description, note, meta, created_at, updated_at;

-- name: SoftDeleteWorkflow :execrows
update workflows
set is_deleted = true, updated_at = now()
where id = @id and user_id = @user_id and is_deleted = false;

-- name: RestoreWorkflow :execrows
update workflows
set is_deleted = false, updated_at = now()
where id = @id and user_id = @user_id and is_deleted = true;

-- name: HardDeleteWorkflow :execrows
delete from workflows
where id = @id and user_id = @user_id;