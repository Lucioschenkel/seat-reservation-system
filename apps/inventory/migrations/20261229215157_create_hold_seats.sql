-- +goose Up
CREATE TABLE hold_seats (
  seat_id INTEGER PRIMARY KEY,
  hold_id UUID NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  FOREIGN KEY(hold_id) REFERENCES holds(id) ON DELETE CASCADE,
  FOREIGN KEY(seat_id) REFERENCES seats(id)
);
CREATE INDEX idx_hold_seats_hold_id ON hold_seats(hold_id);

-- +goose Down
DROP TABLE hold_seats;
