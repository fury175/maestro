-- +goose Up
create type job_status as enum ('pending', 'queued', 'running', 'success', 'failed');

create table if not exists jobs (
    id          bigint generated always as identity primary key,
    workflow_id bigint not null references workflows (id) on delete cascade,
    user_id     text not null,
    title       text not null,
    status      job_status not null default 'pending',
    payload     jsonb not null default '{}',
    result      jsonb,
    retries     int not null default 0,
    is_deleted  boolean not null default false,
    created_at  timestamptz not null default now(),
    updated_at  timestamptz not null default now()
);

-- worker queue: serves `where status = 'queued' and is_deleted = false order by id limit $n for update skip locked`
create index jobs_queued_idx on jobs (id)
    where status = 'queued' and is_deleted = false;

-- list a workflow's jobs (also speeds up cascade deletes)
create index jobs_workflow_id_idx on jobs (workflow_id);

-- list a user's jobs: keyset pagination (where user_id = $1 and id < $cursor order by id desc)
create index jobs_user_id_idx on jobs (user_id, id);

-- one job may use many credentials
create table if not exists job_credentials (
    job_id        bigint not null references jobs (id) on delete cascade,
    credential_id bigint not null references credentials (id),
    primary key (job_id, credential_id)
);

-- reverse lookup: which jobs reference a credential (rotation/deletion audit)
create index job_credentials_credential_id_idx on job_credentials (credential_id);

-- +goose Down
-- job_credentials references jobs, so it must be dropped first
drop table if exists job_credentials;
drop table if exists jobs;
drop type if exists job_status;
