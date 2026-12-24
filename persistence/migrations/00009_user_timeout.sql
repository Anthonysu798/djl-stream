-- +goose Up
-- +goose StatementBegin
-- Until when a chat user can read but not write. A time in the past counts as
-- no timeout, so nothing has to clean it up.
ALTER TABLE users ADD COLUMN timeout_until TIMESTAMP;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE users DROP COLUMN timeout_until;
-- +goose StatementEnd
