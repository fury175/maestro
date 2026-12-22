-- +goose Up
create table if not exists credentials (
    id          bigint generated always as identity primary key,
    user_id     text not null,
    name        text not null,
    provider    text not null,
    secret      bytea not null,
    key_version smallint not null default 1,
    is_deleted  boolean not null default false,
    created_at  timestamptz not null default now(),
    updated_at  timestamptz not null default now()
);

create unique index credentials_user_name_active
    on credentials (user_id, name)
    where is_deleted = false;

-- +goose Down
drop table if exists credentials;
