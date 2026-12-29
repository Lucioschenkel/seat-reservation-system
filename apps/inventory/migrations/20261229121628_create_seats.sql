-- +goose Up
CREATE TYPE seat_status AS ENUM ('available', 'held', 'sold');
CREATE TABLE seats (
  id INTEGER PRIMARY KEY,
  price INTEGER NOT NULL,
  label TEXT NOT NULL,
  status seat_status NOT NULL DEFAULT 'available',
  version INTEGER NOT NULL DEFAULT 0,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE seats;
DROP TYPE seat_status;
