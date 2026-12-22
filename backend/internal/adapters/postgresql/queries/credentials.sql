-- name: CreateCredential :one
insert into credentials (user_id, name, provider, secret)
values (@user_id, @name, @provider, @secret)
returning id, name, provider, created_at, updated_at;

-- name: GetCredential :one
select id, name, provider, key_version, created_at, updated_at
from credentials
where id = @id and user_id = @user_id and is_deleted = false;

-- name: ListCredentialsByIds :many
select id from credentials
where id = any(@credential_ids::bigint[]) and user_id = @user_id and is_deleted = false;

-- name: UpdateCredential :one
update credentials
set name = @name, provider = @provider, secret = @secret,
    key_version = @key_version, updated_at = now()
where id = @id and user_id = @user_id and is_deleted = false
returning id, name, provider, created_at, updated_at;

-- name: SoftDeleteCredential :execrows
update credentials
set is_deleted = true, updated_at = now()
where id = @id and user_id = @user_id and is_deleted = false;

-- name: RestoreCredential :execrows
update credentials
set is_deleted = false, updated_at = now()
where id = @id and user_id = @user_id and is_deleted = true;

-- name: HardDeleteCredential :execrows
delete from credentials
where id = @id and user_id = @user_id;

-- name: PurgeDeletedCredentials :execrows
delete from credentials c
where c.is_deleted = true
  and c.updated_at < now() - interval '30 days'
  -- still attached to a job: purging it would break the FK, so skip
  and not exists (select 1 from job_credentials jc where jc.credential_id = c.id);

-- name: RotateCredentialKey :execrows
update credentials
set secret = @new_secret, key_version = @new_key_version, updated_at = now()
where id = @id and secret = @old_secret;
