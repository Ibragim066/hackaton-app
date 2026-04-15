-- +goose Up
ALTER TABLE users
  ADD COLUMN IF NOT EXISTS team_role TEXT NULL CHECK (team_role IN ('frontend', 'backend', 'fullstack', 'designer', 'qa', 'pm')),
  ADD COLUMN IF NOT EXISTS looking_for_team BOOLEAN NOT NULL DEFAULT true,
  ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT now();

-- +goose Down
ALTER TABLE users
  DROP COLUMN IF EXISTS created_at,
  DROP COLUMN IF EXISTS looking_for_team,
  DROP COLUMN IF EXISTS team_role;
