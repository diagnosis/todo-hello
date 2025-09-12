-- +goose Up
-- +goose StatementBegin

-- 1) timestamps (idempotent)
ALTER TABLE tasks
    ADD COLUMN IF NOT EXISTS created_at timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN IF NOT EXISTS updated_at timestamptz NOT NULL DEFAULT now();

-- 2) BACKFILL: ensure every tasks.owner_id points to an existing users.id
DO $$
DECLARE
fallback_user_id BIGINT;
BEGIN
  -- pick any existing user as fallback
SELECT id INTO fallback_user_id FROM users ORDER BY id LIMIT 1;

-- if no users exist, create a system user
IF fallback_user_id IS NULL THEN
    INSERT INTO users (email, password_hash)
    VALUES ('system@local', 'x')   -- dummy hash for migration only
    RETURNING id INTO fallback_user_id;
END IF;

  -- set owner_id to fallback for all rows that don't match a user
UPDATE tasks t
SET owner_id = fallback_user_id
WHERE NOT EXISTS (
    SELECT 1 FROM users u WHERE u.id = t.owner_id
);
END
$$;

-- 3) add FK to users(id)
DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1
    FROM pg_constraint
    WHERE conname = 'tasks_owner_fk'
  ) THEN
ALTER TABLE tasks
    ADD CONSTRAINT tasks_owner_fk
        FOREIGN KEY (owner_id) REFERENCES users(id)
            ON DELETE CASCADE;
END IF;
END
$$;

-- 4) trigger to auto-update updated_at
CREATE OR REPLACE FUNCTION set_updated_at() RETURNS trigger AS $$
BEGIN
  NEW.updated_at = now();
RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_tasks_set_updated_at ON tasks;
CREATE TRIGGER trg_tasks_set_updated_at
    BEFORE UPDATE ON tasks
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();

-- helpful indexes
CREATE INDEX IF NOT EXISTS idx_tasks_owner ON tasks(owner_id);
CREATE INDEX IF NOT EXISTS idx_tasks_done  ON tasks(done);

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin

DROP TRIGGER IF EXISTS trg_tasks_set_updated_at ON tasks;
DROP FUNCTION IF EXISTS set_updated_at();

ALTER TABLE tasks
DROP CONSTRAINT IF EXISTS tasks_owner_fk;

ALTER TABLE tasks
DROP COLUMN IF EXISTS updated_at,
  DROP COLUMN IF EXISTS created_at;

DROP INDEX IF EXISTS idx_tasks_owner;
DROP INDEX IF EXISTS idx_tasks_done;

-- +goose StatementEnd