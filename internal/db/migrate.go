package db

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"helix-api/internal/config"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

func RunMigration(ctx context.Context, cfg config.DBConfig, cmd string, step *int, force bool) error {
	db, err := sql.Open("postgres", cfg.GetDSN())
	if err != nil {
		fmt.Println("failed to open db connection for migration")
		return err
	}
	fmt.Println(cfg.GetDSN())
	defer db.Close()
	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		fmt.Println("postgres.withinstance failed")
		return err
	}
	migrateSrc, err := iofs.New(migrationFS, "migrations")
	m, err := migrate.NewWithInstance("iofs", migrateSrc, "postgres", driver)
	if err != nil {
		fmt.Println("migrate.newinstance failed")
		return err
	}
	printVersion := func() error {
		v, d, err := m.Version()
		if err != nil {
			return err
		}
		fmt.Printf("Version=%d, dirty=%v\n", v, d)
		return nil
	}

	switch cmd {
	case "up":
		if force {
			v, d, err := m.Version()
			if err != nil {
				return err
			}
			if d && v > 0 {
				m.Force(int(v) - 1)
			}
		}
		fmt.Println("running migrate up")
		return m.Up()
	case "down":
		return m.Down()
	case "version":
		return printVersion()
	default:
		return fmt.Errorf("invalid migrate command %s", cmd)
	}
}
