package testdb_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Briyantama/HRIS-Stery/internal/testdb"
)

func TestNewMigrated_returnsIndependentMigratedDatabases(t *testing.T) {
	// Arrange
	first := testdb.NewMigrated(t)
	second := testdb.NewMigrated(t)

	// Act
	if _, err := first.Exec(`CREATE SCHEMA only_in_first`); err != nil {
		t.Fatalf("create schema in the first database: %v", err)
	}
	var inFirst, inSecond, bootstrapped, applied int
	_ = first.QueryRow(`SELECT count(*) FROM pg_namespace WHERE nspname = 'only_in_first'`).Scan(&inFirst)
	_ = second.QueryRow(`SELECT count(*) FROM pg_namespace WHERE nspname = 'only_in_first'`).Scan(&inSecond)
	_ = second.QueryRow(`SELECT count(*) FROM pg_namespace WHERE nspname = 'auth'`).Scan(&bootstrapped)
	_ = second.QueryRow(`SELECT count(*) FROM goose_db_version WHERE is_applied`).Scan(&applied)

	// Assert
	if inFirst != 1 || inSecond != 0 {
		t.Errorf("schema in first=%d second=%d, want 1 and 0: the copies must not share state", inFirst, inSecond)
	}
	if bootstrapped != 1 || applied < 1 {
		t.Errorf("auth schema=%d applied=%d: the copy is not migrated", bootstrapped, applied)
	}
}

func TestNewMigratedURL_runsAsAppRole(t *testing.T) {
	pool, err := pgxpool.New(context.Background(), testdb.NewMigratedURL(t))
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	var user string
	var bypass bool
	err = pool.QueryRow(context.Background(), `SELECT current_user, (SELECT rolbypassrls OR rolsuper FROM pg_roles WHERE rolname = current_user)`).Scan(&user, &bypass)

	if err != nil || user != "hris_app" || bypass {
		t.Fatalf("current_user=%q bypass=%v err=%v; want hris_app without bypass", user, bypass, err)
	}
}
