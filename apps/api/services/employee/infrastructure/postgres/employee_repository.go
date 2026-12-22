package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Briyantama/HRIS-Stery/services/employee/domain"
	"github.com/Briyantama/stery-kit/go/pgtenant"
	"github.com/Briyantama/stery-kit/go/piicrypt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	piiPurposeBirthDate  = "employee.birth_date"
	piiPurposeNationalID = "employee.national_id"
	piiPurposeTaxID      = "employee.tax_id"

	employeeSelectCols = `
			SELECT id, tenant_id, email, COALESCE(phone, ''), full_name, gender, birth_date,
			       COALESCE(national_id, ''), COALESCE(tax_id, ''),
			       department_id, position_id, manager_id, status, contract_type, join_date, termination_date, created_at, updated_at
			FROM employee.employees`
)

// EmployeeRepository implements domain.EmployeeRepository using PostgreSQL with RLS.
type EmployeeRepository struct {
	pool *pgxpool.Pool
	pii  *piicrypt.Cipher
}

// NewEmployeeRepository creates a new Postgres employee repository.
// An optional piicrypt.Cipher enables field-level encryption for birth_date, national_id, and tax_id.
func NewEmployeeRepository(pool *pgxpool.Pool, pii ...*piicrypt.Cipher) *EmployeeRepository {
	var cipher *piicrypt.Cipher
	if len(pii) > 0 {
		cipher = pii[0]
	}
	return &EmployeeRepository{pool: pool, pii: cipher}
}

func (r *EmployeeRepository) encryptPII(birthDate *time.Time, nationalID, taxID string) (*string, string, string, error) {
	var bd *string
	if birthDate != nil {
		s := birthDate.UTC().Format(time.DateOnly)
		if r.pii != nil {
			enc, err := r.pii.Encrypt(piiPurposeBirthDate, s)
			if err != nil {
				return nil, "", "", fmt.Errorf("encrypt birth_date: %w", err)
			}
			s = enc
		}
		bd = &s
	}

	nid := nationalID
	if nid != "" && r.pii != nil {
		enc, err := r.pii.Encrypt(piiPurposeNationalID, nid)
		if err != nil {
			return nil, "", "", fmt.Errorf("encrypt national_id: %w", err)
		}
		nid = enc
	}

	tid := taxID
	if tid != "" && r.pii != nil {
		enc, err := r.pii.Encrypt(piiPurposeTaxID, tid)
		if err != nil {
			return nil, "", "", fmt.Errorf("encrypt tax_id: %w", err)
		}
		tid = enc
	}

	return bd, nid, tid, nil
}

func (r *EmployeeRepository) decryptPII(birthDateRaw *string, nationalIDRaw, taxIDRaw string) (*time.Time, string, string, error) {
	var birthDate *time.Time
	if birthDateRaw != nil && *birthDateRaw != "" {
		s := *birthDateRaw
		if r.pii != nil {
			dec, err := r.pii.Decrypt(piiPurposeBirthDate, s)
			if err != nil {
				return nil, "", "", fmt.Errorf("decrypt birth_date: %w", err)
			}
			s = dec
		}
		t, err := time.Parse(time.DateOnly, s)
		if err != nil {
			return nil, "", "", fmt.Errorf("parse birth_date: %w", err)
		}
		birthDate = &t
	}

	nid := nationalIDRaw
	if nid != "" && r.pii != nil {
		dec, err := r.pii.Decrypt(piiPurposeNationalID, nid)
		if err != nil {
			return nil, "", "", fmt.Errorf("decrypt national_id: %w", err)
		}
		nid = dec
	}

	tid := taxIDRaw
	if tid != "" && r.pii != nil {
		dec, err := r.pii.Decrypt(piiPurposeTaxID, tid)
		if err != nil {
			return nil, "", "", fmt.Errorf("decrypt tax_id: %w", err)
		}
		tid = dec
	}

	return birthDate, nid, tid, nil
}

func (r *EmployeeRepository) scanEmployee(scan func(dest ...any) error) (*domain.Employee, error) {
	var (
		empID, tenantIDStr, deptID, posID string
		email, phone, fullName            string
		gender, status, contract          string
		managerID                         *string
		terminationDate                   *time.Time
		birthDateRaw                      *string
		nationalIDRaw, taxIDRaw           string
		joinDate, createdAt, updatedAt    time.Time
	)
	if err := scan(
		&empID, &tenantIDStr, &email, &phone, &fullName, &gender, &birthDateRaw, &nationalIDRaw, &taxIDRaw,
		&deptID, &posID, &managerID, &status, &contract, &joinDate, &terminationDate, &createdAt, &updatedAt,
	); err != nil {
		return nil, err
	}

	birthDate, nationalID, taxID, err := r.decryptPII(birthDateRaw, nationalIDRaw, taxIDRaw)
	if err != nil {
		return nil, err
	}

	var mid *domain.EmployeeID
	if managerID != nil {
		m := domain.MustNewEmployeeID(*managerID)
		mid = &m
	}

	emp, err := domain.RehydrateEmployee(
		domain.MustNewEmployeeID(empID),
		domain.MustNewTenantID(tenantIDStr),
		email, phone, fullName,
		domain.Gender(gender),
		birthDate,
		nationalID, taxID,
		domain.MustNewDepartmentID(deptID),
		domain.MustNewPositionID(posID),
		mid,
		domain.EmploymentStatus(status),
		domain.ContractType(contract),
		joinDate,
		terminationDate,
		createdAt, updatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("rehydrate employee: %w", err)
	}
	return emp, nil
}

// Create persists a new employee.
func (r *EmployeeRepository) Create(ctx context.Context, employee *domain.Employee) error {
	birthDate, nationalID, taxID, err := r.encryptPII(employee.BirthDate(), employee.NationalID(), employee.TaxID())
	if err != nil {
		return err
	}
	return pgtenant.WithTenantTx(ctx, r.pool, employee.TenantID().String(), "", func(tx pgx.Tx) error {
		query := `
			INSERT INTO employee.employees
			(id, tenant_id, email, phone, full_name, gender, birth_date, national_id, tax_id,
			 department_id, position_id, manager_id, status, contract_type, join_date, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
		`
		_, err := tx.Exec(ctx, query,
			employee.ID().String(),
			employee.TenantID().String(),
			employee.Email(),
			employee.Phone(),
			employee.FullName(),
			string(employee.Gender()),
			birthDate,
			nationalID,
			taxID,
			employee.DepartmentID().String(),
			employee.PositionID().String(),
			managerIDOrNil(employee.ManagerID()),
			string(employee.Status()),
			string(employee.ContractType()),
			employee.JoinDate(),
			employee.CreatedAt(),
			employee.UpdatedAt(),
		)
		if err != nil {
			if isUniqueViolation(err) {
				return fmt.Errorf("employee already exists: %w", domain.ErrConflict)
			}
			return fmt.Errorf("insert employee: %w", err)
		}
		return nil
	})
}

// GetByID retrieves an employee by ID within a tenant.
func (r *EmployeeRepository) GetByID(ctx context.Context, tenantID domain.TenantID, id domain.EmployeeID) (*domain.Employee, error) {
	var employee *domain.Employee
	err := pgtenant.WithTenantTx(ctx, r.pool, tenantID.String(), "", func(tx pgx.Tx) error {
		row := tx.QueryRow(ctx, employeeSelectCols+` WHERE id = $1`, id.String())
		emp, err := r.scanEmployee(row.Scan)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("employee not found: %w", domain.ErrNotFound)
		}
		if err != nil {
			return fmt.Errorf("query employee: %w", err)
		}
		employee = emp
		return nil
	})
	if err != nil {
		return nil, err
	}
	return employee, nil
}

// GetByTenantAndEmail retrieves an employee by email within a tenant.
func (r *EmployeeRepository) GetByTenantAndEmail(ctx context.Context, tenantID domain.TenantID, email string) (*domain.Employee, error) {
	var employee *domain.Employee
	err := pgtenant.WithTenantTx(ctx, r.pool, tenantID.String(), "", func(tx pgx.Tx) error {
		row := tx.QueryRow(ctx, employeeSelectCols+` WHERE tenant_id = $1 AND email = $2`, tenantID.String(), email)
		emp, err := r.scanEmployee(row.Scan)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("query employee by email: %w", err)
		}
		employee = emp
		return nil
	})
	if err != nil {
		return nil, err
	}
	return employee, nil
}

// Update persists changes to an employee.
func (r *EmployeeRepository) Update(ctx context.Context, employee *domain.Employee) error {
	birthDate, nationalID, taxID, err := r.encryptPII(employee.BirthDate(), employee.NationalID(), employee.TaxID())
	if err != nil {
		return err
	}
	return pgtenant.WithTenantTx(ctx, r.pool, employee.TenantID().String(), "", func(tx pgx.Tx) error {
		query := `
			UPDATE employee.employees
			SET email = $1, phone = $2, full_name = $3, gender = $4, birth_date = $5, national_id = $6, tax_id = $7,
			    department_id = $8, position_id = $9, manager_id = $10, status = $11, contract_type = $12,
			    join_date = $13, termination_date = $14, updated_at = $15
			WHERE id = $16
		`
		result, err := tx.Exec(ctx, query,
			employee.Email(),
			employee.Phone(),
			employee.FullName(),
			string(employee.Gender()),
			birthDate,
			nationalID,
			taxID,
			employee.DepartmentID().String(),
			employee.PositionID().String(),
			managerIDOrNil(employee.ManagerID()),
			string(employee.Status()),
			string(employee.ContractType()),
			employee.JoinDate(),
			employee.TerminationDate(),
			employee.UpdatedAt(),
			employee.ID().String(),
		)
		if err != nil {
			return fmt.Errorf("update employee: %w", err)
		}
		if result.RowsAffected() == 0 {
			return fmt.Errorf("employee not found: %w", domain.ErrNotFound)
		}
		return nil
	})
}

// Delete removes an employee record (soft or hard, depends on policy).
func (r *EmployeeRepository) Delete(ctx context.Context, tenantID domain.TenantID, id domain.EmployeeID) error {
	return pgtenant.WithTenantTx(ctx, r.pool, tenantID.String(), "", func(tx pgx.Tx) error {
		query := `DELETE FROM employee.employees WHERE id = $1`
		result, err := tx.Exec(ctx, query, id.String())
		if err != nil {
			return fmt.Errorf("delete employee: %w", err)
		}
		if result.RowsAffected() == 0 {
			return fmt.Errorf("employee not found: %w", domain.ErrNotFound)
		}
		return nil
	})
}

// ListByTenant retrieves all employees for a tenant with optional filters.
func (r *EmployeeRepository) ListByTenant(ctx context.Context, tenantID domain.TenantID, filters domain.EmployeeFilters) ([]*domain.Employee, error) {
	var employees []*domain.Employee
	err := pgtenant.WithTenantTx(ctx, r.pool, tenantID.String(), "", func(tx pgx.Tx) error {
		where, args := employeeWhere(tenantID, filters)
		argNum := len(args) + 1
		query := employeeSelectCols + where + fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", argNum, argNum+1)
		args = append(args, filters.Limit, filters.Offset)

		rows, err := tx.Query(ctx, query, args...)
		if err != nil {
			return fmt.Errorf("query employees: %w", err)
		}
		defer rows.Close()

		for rows.Next() {
			emp, err := r.scanEmployee(rows.Scan)
			if err != nil {
				return fmt.Errorf("scan employee: %w", err)
			}
			employees = append(employees, emp)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return employees, nil
}

// CountByTenant counts the employees matching the filters, ignoring Limit and Offset.
func (r *EmployeeRepository) CountByTenant(ctx context.Context, tenantID domain.TenantID, filters domain.EmployeeFilters) (int, error) {
	var total int
	err := pgtenant.WithTenantTx(ctx, r.pool, tenantID.String(), "", func(tx pgx.Tx) error {
		where, args := employeeWhere(tenantID, filters)
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM employee.employees"+where, args...).Scan(&total); err != nil {
			return fmt.Errorf("count employees: %w", err)
		}
		return nil
	})
	return total, err
}

// employeeWhere builds the WHERE clause shared by list and count.
func employeeWhere(tenantID domain.TenantID, filters domain.EmployeeFilters) (string, []any) {
	where := " WHERE tenant_id = $1"
	args := []any{tenantID.String()}
	if filters.Status != nil {
		args = append(args, string(*filters.Status))
		where += fmt.Sprintf(" AND status = $%d", len(args))
	}
	if filters.DepartmentID != nil {
		args = append(args, filters.DepartmentID.String())
		where += fmt.Sprintf(" AND department_id = $%d", len(args))
	}
	if filters.SearchText != "" {
		args = append(args, "%"+likeEscaper.Replace(filters.SearchText)+"%")
		where += fmt.Sprintf(" AND (full_name ILIKE $%d OR email ILIKE $%d)", len(args), len(args))
	}
	return where, args
}

// likeEscaper neutralises LIKE metacharacters (backslash is Postgres' default escape).
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// isUniqueViolation reports whether err is a Postgres unique constraint violation.
func isUniqueViolation(err error) bool {
	var pe *pgconn.PgError
	return errors.As(err, &pe) && pe.Code == "23505"
}

// GetByManager retrieves direct reports of a manager.
func (r *EmployeeRepository) GetByManager(ctx context.Context, tenantID domain.TenantID, managerID domain.EmployeeID) ([]*domain.Employee, error) {
	var employees []*domain.Employee
	err := pgtenant.WithTenantTx(ctx, r.pool, tenantID.String(), "", func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, employeeSelectCols+` WHERE tenant_id = $1 AND manager_id = $2`, tenantID.String(), managerID.String())
		if err != nil {
			return fmt.Errorf("query by manager: %w", err)
		}
		defer rows.Close()

		for rows.Next() {
			emp, err := r.scanEmployee(rows.Scan)
			if err != nil {
				return fmt.Errorf("scan employee: %w", err)
			}
			employees = append(employees, emp)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return employees, nil
}

// Helper function to convert *EmployeeID to *string for NULL insertion.
func managerIDOrNil(mid *domain.EmployeeID) *string {
	if mid == nil {
		return nil
	}
	s := mid.String()
	return &s
}
