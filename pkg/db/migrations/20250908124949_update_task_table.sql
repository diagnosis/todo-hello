-- +goose Up
-- +goose StatementBegin
ALTER TABLE tasks ADD COLUMN owner_id BIGINT NOT NULL DEFAULT 0;
-- backfill if needed, then:
ALTER TABLE tasks ALTER COLUMN owner_id DROP DEFAULT;

CREATE INDEX IF NOT EXISTS idx_tasks_owner ON tasks(owner_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE tasks DROP COLUMN owner_id;
-- +goose StatementEnd
