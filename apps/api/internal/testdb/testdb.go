// Package testdb binds stery-kit/testdb to this product's migrations and database-name prefix.
package testdb

import (
	"database/sql"
	"net/url"
	"testing"

	kit "github.com/Briyantama/stery-kit/go/testdb"

	"github.com/Briyantama/HRIS-Stery/internal/db"
)

const prefix = "hris"

// New returns a fresh, empty database dropped when the test ends; skips without TEST_DATABASE_URL.
func New(t *testing.T) *sql.DB { t.Helper(); return kit.New(t, prefix) }

// NewMigrated returns a fresh database with every migration applied.
func NewMigrated(t *testing.T) *sql.DB { t.Helper(); return kit.NewMigrated(t, prefix, db.Migrations) }

// NewMigratedURL is NewMigrated returning the connection URL for pgxpool.New. The URL logs in as the
// test server's user but runs every session as hris_app, the role the service runs as (no BYPASSRLS),
// so repository tests meet the same RLS and grants as production. Migrations still ran as that user.
// ponytail: SET ROLE via the startup parameter; a session can RESET ROLE. Use a real LOGIN role if tests ever need to resist that.
func NewMigratedURL(t *testing.T) string {
	t.Helper()
	u, err := url.Parse(kit.NewMigratedURL(t, prefix, db.Migrations))
	if err != nil {
		t.Fatalf("parse test database url: %v", err)
	}
	q := u.Query()
	q.Set("role", "hris_app")
	q.Set("pool_max_conns", "4") // keeps parallel packages under a small server max_connections
	u.RawQuery = q.Encode()
	return u.String()
}
