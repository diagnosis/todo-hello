-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS outbox_events (
                                             id          bigserial PRIMARY KEY,
                                             topic       text NOT NULL,    -- 'task.assigned' | 'task.completed' | ...
                                             payload     jsonb NOT NULL,
                                             created_at  timestamptz NOT NULL DEFAULT now(),
    dispatched_at timestamptz
    );

CREATE INDEX IF NOT EXISTS idx_outbox_pending ON outbox_events(dispatched_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS outbox_events;
-- +goose StatementEnd
