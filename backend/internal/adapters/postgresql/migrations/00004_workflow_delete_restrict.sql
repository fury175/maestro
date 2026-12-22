-- +goose Up
alter table jobs drop constraint jobs_workflow_id_fkey;
alter table jobs add constraint jobs_workflow_id_fkey
    foreign key (workflow_id) references workflows (id) on delete restrict;

-- +goose Down
alter table jobs drop constraint jobs_workflow_id_fkey;
alter table jobs add constraint jobs_workflow_id_fkey
    foreign key (workflow_id) references workflows (id) on delete cascade;
