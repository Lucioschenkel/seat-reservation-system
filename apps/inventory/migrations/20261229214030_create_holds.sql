-- +goose Up
CREATE TYPE hold_status AS ENUM ('active', 'confirmed');
CREATE TABLE holds (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  status hold_status NOT NULL DEFAULT 'active',
  idempotency_key UUID UNIQUE NOT NULL,
  expires_at timestamptz NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_holds_expires_at ON holds(expires_at) WHERE status = 'active';

-- +goose Down
DROP TABLE holds;
DROP TYPE hold_status;
