package migrate

import (
	"fmt"
	"log"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

// Up runs all pending migrations. dsn must be a postgres:// URL understood by
// golang-migrate (e.g. "postgres://user:pass@host:port/db?sslmode=disable").
// migrationPath is the source URL, e.g. "file://migrations".
func Up(dsn, migrationPath string) error {
	if migrationPath == "" {
		migrationPath = "file://migrations"
	}
	m, err := migrate.New(migrationPath, dsn)
	if err != nil {
		return fmt.Errorf("migrate new: %w", err)
	}
	defer func() {
		if _, err := m.Close(); err != nil {
			log.Printf("migrate close: %v", err)
		}
	}()

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("migrate up: %w", err)
	}
	return nil
}
