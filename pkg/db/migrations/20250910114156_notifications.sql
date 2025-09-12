-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS notifications (
                                             id          bigserial PRIMARY KEY,
                                             user_id     bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    type        text   NOT NULL,  -- 'task_assigned' | 'task_completed' | 'task_approved' | 'task_rejected'
    payload     jsonb  NOT NULL,  -- task id, title, etc.
    is_read     boolean NOT NULL DEFAULT false,
    created_at  timestamptz NOT NULL DEFAULT now()
    );

CREATE INDEX IF NOT EXISTS idx_notifications_user   ON notifications(user_id, is_read, created_at DESC);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS notifications;
-- +goose StatementEnd
