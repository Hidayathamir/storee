-- +migrate Up
alter table users add column password_reset_sent_at timestamptz;
create index idx_users_email_lower on users (lower(email));

-- +migrate Down
drop index idx_users_email_lower;
alter table users drop column password_reset_sent_at;
