-- +goose Up
create table if not exists workflows (
    id          bigint generated always as identity primary key,
    user_id     text not null,
    title       text not null,
    description text,
    organization_id text,
    note        text,
    meta        jsonb not null default '{}',
    is_deleted  boolean not null default false,
    created_at  timestamptz not null default now(),
    updated_at  timestamptz not null default now()
);

-- list a user's workflows
create index workflows_user_id_idx on workflows (user_id);

-- +goose Down
drop table if exists workflows;
