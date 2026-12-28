-- +migrate Up
ALTER TABLE users ADD COLUMN verification_sent_at timestamptz;

-- +migrate Down
ALTER TABLE users DROP COLUMN verification_sent_at;
