package db_test

import (
	"context"
	"testing"

	"github.com/Briyantama/HRIS-Stery/internal/testdb"
)

var forcedTables = []string{
	"attendance.attendance_records", "leave.leave_types", "leave.leave_requests", "leave.leave_balances",
	"notification.notifications", "notification.notification_channel_configs",
}

func TestMigrations_forceRLSOnEveryTenantTable(t *testing.T) {
	conn := testdb.NewMigrated(t)
	for _, table := range forcedTables {
		var forced bool
		if err := conn.QueryRow(`SELECT relforcerowsecurity FROM pg_class WHERE oid = $1::regclass`, table).Scan(&forced); err != nil || !forced {
			t.Errorf("%s: relforcerowsecurity=%v err=%v, want true", table, forced, err)
		}
	}
}

// A table owner without BYPASSRLS must be held to the tenant policy.
func TestMigrations_forcedRLSBindsTableOwner(t *testing.T) {
	ctx := context.Background()
	conn := testdb.NewMigrated(t)
	c, err := conn.Conn(ctx) // roles and SET ROLE are per session
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	must := func(q string, args ...any) {
		t.Helper()
		if _, err := c.ExecContext(ctx, q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}

	const owner = "rls_force_test_owner"
	must(`DROP ROLE IF EXISTS ` + owner)
	must(`CREATE ROLE ` + owner + ` NOLOGIN NOSUPERUSER NOBYPASSRLS`)
	t.Cleanup(func() { // the role is cluster-wide: release it so it can be dropped
		_, _ = c.ExecContext(ctx, `RESET ROLE`)
		_, _ = c.ExecContext(ctx, `DROP OWNED BY `+owner)
		_, _ = c.ExecContext(ctx, `DROP ROLE `+owner)
	})
	must(`GRANT USAGE ON SCHEMA leave TO ` + owner)
	must(`ALTER TABLE leave.leave_types OWNER TO ` + owner)
	// The migration user is a superuser here and so bypasses RLS to seed two tenants.
	must(`INSERT INTO leave.leave_types (tenant_id, code, name, max_days_per_year) VALUES
		('00000000-0000-0000-0000-00000000000a', 'A', 'a', 1), ('00000000-0000-0000-0000-00000000000b', 'B', 'b', 1)`)

	must(`SET ROLE ` + owner)
	must(`SELECT set_config('app.tenant_id', '00000000-0000-0000-0000-00000000000a', false)`)
	var n int
	if err := c.QueryRowContext(ctx, `SELECT count(*) FROM leave.leave_types`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("owner sees %d rows, err=%v; want 1 (own tenant only)", n, err)
	}
}
