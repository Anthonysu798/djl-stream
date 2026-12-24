-- +goose Up
-- +goose StatementBegin
-- How the visitor who asked for the notifications had signed in to a private
-- stream. Empty when nobody had to, and for everything from before.
ALTER TABLE notifications ADD COLUMN session TEXT NOT NULL DEFAULT '';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE notifications DROP COLUMN session;
-- +goose StatementEnd
