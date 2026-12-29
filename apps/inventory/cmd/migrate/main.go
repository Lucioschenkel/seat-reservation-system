package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/Lucioschenkel/seat-reservation-system/apps/inventory/migrations"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

const (
	dbURLEnvVar   = "DATABASE_URL"
	migrationsDir = "migrations"
)

const help = `
Usage (from Nx workspace root): pnpm nx run inventory:migrations -- [command] [args]

Available commands:
create
down
status
up

Note: the create command requires a migration name. All other commands expect no arguments.
`

const (
	migrateUpCommand     = "up"
	migrateDownCommand   = "down"
	migrateCreateCommand = "create"
	migrateStatusCommand = "status"
)

func validateCommand(args []string) (string, error) {
	if len(args) < 2 {
		return "", errors.New(help)
	}

	if args[1] == migrateCreateCommand && len(args) == 2 {
		return "", errors.New(help)
	}

	return args[1], nil
}

func migrateUp(ctx context.Context, provider *goose.Provider) error {
	result, err := provider.Up(ctx)
	if err != nil {
		return fmt.Errorf("failed to run up migrations: %w", err)
	}

	fmt.Printf("successfully ran up migrations: %v\n", result)
	return nil
}

func migrateDown(ctx context.Context, provider *goose.Provider) error {
	result, err := provider.Down(ctx)
	if err != nil {
		return fmt.Errorf("failed to run down migrations: %w", err)
	}

	fmt.Printf("successfully ran down migrations: %v\n", result)
	return nil
}

func migrationsStatus(ctx context.Context, provider *goose.Provider) error {
	result, err := provider.Status(ctx)
	if err != nil {
		return fmt.Errorf("failed to get migrations status: %w", err)
	}

	for _, migration := range result {
		fmt.Printf("%s: %s\n", migration.State, migration.Source.Path)
	}

	return nil
}

func migrationCreate(args []string) error {
	return goose.Create(nil, migrationsDir, strings.Join(args[2:], "_"), "sql")
}

func run(ctx context.Context, args []string, dbURL string) error {
	command, err := validateCommand(args)
	if err != nil {
		return err
	}

	if command == migrateCreateCommand {
		return migrationCreate(args)
	}

	if dbURL == "" {
		return fmt.Errorf("missing database URL")
	}

	db, err := sql.Open("pgx", dbURL)
	if err != nil {
		return fmt.Errorf("failed to initialize db: %w", err)
	}
	defer db.Close()

	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations.Files)
	if err != nil {
		return fmt.Errorf("failed to initialize goose provider: %w", err)
	}

	switch command {
	case migrateUpCommand:
		return migrateUp(ctx, provider)
	case migrateDownCommand:
		return migrateDown(ctx, provider)
	case migrateStatusCommand:
		return migrationsStatus(ctx, provider)
	default:
		return errors.New(help)
	}
}

func main() {
	dbURL := os.Getenv(dbURLEnvVar)
	err := run(context.Background(), os.Args, dbURL)
	if err != nil {
		log.Fatal(err)
	}
}
