package db_test

import (
	"context"
	"testing"

	"github.com/Briyantama/HRIS-Stery/internal/db"
	"github.com/Briyantama/HRIS-Stery/internal/testdb"
)

// Every Down must work and leave a database the Ups can build again.
func TestMigrations_upDownUp(t *testing.T) {
	ctx := context.Background()
	conn := testdb.New(t)

	if err := db.Up(ctx, conn); err != nil {
		t.Fatalf("first up: %v", err)
	}
	if err := db.Down(ctx, conn); err != nil {
		t.Fatalf("down: %v", err)
	}
	var schemas int
	if err := conn.QueryRowContext(ctx, `SELECT count(*) FROM pg_namespace WHERE nspname IN ('auth','employee','attendance','leave','notification','audit','document')`).Scan(&schemas); err != nil || schemas != 0 {
		t.Fatalf("after down: %d product schemas left, err=%v", schemas, err)
	}
	if err := db.Up(ctx, conn); err != nil {
		t.Fatalf("second up: %v", err)
	}
}
