-- +migrate Up
-- +migrate StatementBegin
DO $guard$
BEGIN
    IF EXISTS (
        SELECT lower(username) FROM users WHERE deleted_at IS NULL
        GROUP BY lower(username) HAVING count(*) > 1
    ) THEN
        RAISE EXCEPTION 'F40 BLOCKED: resolve case-insensitive active username conflicts before upgrading';
    END IF;
END
$guard$;
-- +migrate StatementEnd
CREATE UNIQUE INDEX idx_users_active_handle ON users (lower(username)) WHERE deleted_at IS NULL;

-- +migrate Down
DROP INDEX idx_users_active_handle;
