package migrations

import (
	"context"
	"embed"
	"errors"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
)

//go:embed *.sql
var scripts embed.FS

const ReferenceMediaDir = "migrations/000002"

const ReferenceVersion = "34215cb0a9e36a789639a920635cffe2de35900cff6e349b2829f73ef8a3c8c5"

func Schema() ([]byte, error) {
	schema, err := scripts.ReadFile("000001_create_catalog.up.sql")
	if err != nil {
		return nil, fmt.Errorf("read catalog schema: %w", err)
	}

	return schema, nil
}

func ReferenceSQL() ([]byte, error) {
	seed, err := scripts.ReadFile("000002_seed_public_catalog.up.sql")
	if err != nil {
		return nil, fmt.Errorf("read reference migration: %w", err)
	}

	return seed, nil
}

// Apply updates a database using the same paired SQL files available to operators.
func Apply(ctx context.Context, pool *pgxpool.Pool, steps int) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	source, err := iofs.New(scripts, ".")
	if err != nil {
		return fmt.Errorf("load SQL migrations: %w", err)
	}

	connection := stdlib.OpenDBFromPool(pool)

	driver, err := pgx.WithInstance(connection, &pgx.Config{})
	if err != nil {
		_ = connection.Close()

		return fmt.Errorf("open migration database: %w", err)
	}

	runner, err := migrate.NewWithInstance("iofs", source, "pgx", driver)
	if err != nil {
		_ = driver.Close()

		return fmt.Errorf("create migration runner: %w", err)
	}

	defer func() { _, _ = runner.Close() }()

	stop := context.AfterFunc(ctx, func() {
		select {
		case runner.GracefulStop <- true:
		default:
		}
	})
	defer stop()

	if steps == 0 {
		err = runner.Up()
	} else {
		err = runner.Steps(steps)
	}

	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("apply catalog migrations: %w", err)
	}

	return nil
}
