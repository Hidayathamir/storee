-- +migrate Up
alter table users add column password_reset_sent_at timestamptz;

-- +migrate Down
alter table users drop column password_reset_sent_at;
