package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
)

const dbURLEnvVar = "DATABASE_URL"

func run(ctx context.Context) error {
	dbURL := os.Getenv(dbURLEnvVar)
	if dbURL == "" {
		return fmt.Errorf("missing %s environment variable", dbURLEnvVar)
	}

	ctx, cancel := context.WithTimeout(ctx, time.Second*10)
	defer cancel()

	conn, err := pgx.Connect(ctx, dbURL)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer conn.Close(ctx)

	cmd, err := conn.Exec(ctx, "INSERT INTO seats (id, label, price) SELECT (r - 1) * 25 + n AS id, chr(64 + r) || n AS label, CASE WHEN r <= 5 THEN 10000 ELSE 5000 END AS price FROM generate_series(1,20) AS r, generate_series(1,25) AS n ON CONFLICT (id) DO NOTHING;")
	if err != nil {
		return fmt.Errorf("failed to execute query: %w", err)
	}
	fmt.Printf("Inserted %d records\n", cmd.RowsAffected())

	return nil
}

func main() {
	err := run(context.Background())
	if err != nil {
		log.Fatalf("failed to seed database: %v", err)
	}
}
