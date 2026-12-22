package postgres_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Briyantama/HRIS-Stery/internal/testdb"
	"github.com/Briyantama/HRIS-Stery/services/employee/domain"
	"github.com/Briyantama/HRIS-Stery/services/employee/infrastructure/postgres"
	"github.com/Briyantama/stery-kit/go/pgtenant"
	"github.com/Briyantama/stery-kit/go/piicrypt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestEmployeeRepository_PIIEncryption(t *testing.T) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, testdb.NewMigratedURL(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	cipher1, err := piicrypt.New(piicrypt.Config{
		Key:       []byte("0123456789abcdef0123456789abcdef"),
		BlindSalt: []byte("0123456789abcdef"),
	})
	if err != nil {
		t.Fatal(err)
	}
	cipher2, err := piicrypt.New(piicrypt.Config{
		Key:       []byte("fedcba9876543210fedcba9876543210"),
		BlindSalt: []byte("0123456789abcdef"),
	})
	if err != nil {
		t.Fatal(err)
	}

	tenantID := domain.MustNewTenantID("550e8400-e29b-41d4-a716-446655440000")
	deptRepo := postgres.NewDepartmentRepository(pool)
	posRepo := postgres.NewPositionRepository(pool)
	empRepo := postgres.NewEmployeeRepository(pool, cipher1)

	dept, err := domain.NewDepartment(tenantID, "Engineering")
	if err != nil {
		t.Fatal(err)
	}
	if err := deptRepo.Create(ctx, dept); err != nil {
		t.Fatalf("create department: %v", err)
	}
	pos, err := domain.NewPosition(tenantID, "Software Engineer", domain.LevelSenior)
	if err != nil {
		t.Fatal(err)
	}
	if err := posRepo.Create(ctx, pos); err != nil {
		t.Fatalf("create position: %v", err)
	}

	emp, err := domain.NewEmployee(tenantID, "pii@example.com", "PII User", dept.ID(), pos.ID())
	if err != nil {
		t.Fatal(err)
	}
	bd1 := time.Date(1990, 1, 15, 0, 0, 0, 0, time.UTC)
	nik1 := "3171010101900001"
	npwp1 := "12.345.678.9-012.345"
	if err := emp.SetPII(&bd1, nik1, npwp1); err != nil {
		t.Fatal(err)
	}
	if err := empRepo.Create(ctx, emp); err != nil {
		t.Fatalf("create employee: %v", err)
	}

	// Verify raw SQL stores v1. ciphertext and never plaintext.
	var rawBD, rawNIK, rawNPWP string
	err = pgtenant.WithTenantTx(ctx, pool, tenantID.String(), "", func(tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			`SELECT birth_date, national_id, tax_id FROM employee.employees WHERE id = $1`,
			emp.ID().String(),
		).Scan(&rawBD, &rawNIK, &rawNPWP)
	})
	if err != nil {
		t.Fatalf("raw select: %v", err)
	}
	for name, val := range map[string]string{"birth_date": rawBD, "national_id": rawNIK, "tax_id": rawNPWP} {
		if !strings.HasPrefix(val, "v1.") {
			t.Errorf("raw %s = %q, want v1. prefix", name, val)
		}
	}
	if strings.Contains(rawBD, "1990-01-15") || strings.Contains(rawNIK, nik1) || strings.Contains(rawNPWP, npwp1) {
		t.Errorf("raw columns leaked plaintext: bd=%q nik=%q npwp=%q", rawBD, rawNIK, rawNPWP)
	}

	// GetByID round-trips plaintext.
	got, err := empRepo.GetByID(ctx, tenantID, emp.ID())
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.BirthDate() == nil || got.BirthDate().UTC().Format(time.DateOnly) != "1990-01-15" {
		t.Errorf("BirthDate = %v, want 1990-01-15", got.BirthDate())
	}
	if got.NationalID() != nik1 || got.TaxID() != npwp1 {
		t.Errorf("PII = %q / %q, want %q / %q", got.NationalID(), got.TaxID(), nik1, npwp1)
	}

	// Update re-encrypts and round-trips new plaintext.
	bd2 := time.Date(1995, 8, 20, 0, 0, 0, 0, time.UTC)
	nik2 := "3171020202950002"
	npwp2 := "98.765.432.1-098.765"
	if err := got.SetPII(&bd2, nik2, npwp2); err != nil {
		t.Fatal(err)
	}
	if err := empRepo.Update(ctx, got); err != nil {
		t.Fatalf("Update: %v", err)
	}
	got2, err := empRepo.GetByID(ctx, tenantID, emp.ID())
	if err != nil {
		t.Fatalf("GetByID after update: %v", err)
	}
	if got2.BirthDate() == nil || got2.BirthDate().UTC().Format(time.DateOnly) != "1995-08-20" {
		t.Errorf("updated BirthDate = %v, want 1995-08-20", got2.BirthDate())
	}
	if got2.NationalID() != nik2 || got2.TaxID() != npwp2 {
		t.Errorf("updated PII = %q / %q, want %q / %q", got2.NationalID(), got2.TaxID(), nik2, npwp2)
	}

	// Wrong-key cipher fails with piicrypt.ErrInvalid.
	wrongRepo := postgres.NewEmployeeRepository(pool, cipher2)
	if _, err := wrongRepo.GetByID(ctx, tenantID, emp.ID()); !errors.Is(err, piicrypt.ErrInvalid) {
		t.Errorf("wrong key GetByID err = %v, want piicrypt.ErrInvalid", err)
	}
}
