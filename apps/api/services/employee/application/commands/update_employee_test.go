package commands_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Briyantama/HRIS-Stery/services/employee/application/commands"
	"github.com/Briyantama/HRIS-Stery/services/employee/domain"
)

type stubEmpRepo struct {
	byID map[string]*domain.Employee
}

func (r *stubEmpRepo) Create(_ context.Context, e *domain.Employee) error {
	r.byID[e.ID().String()] = e
	return nil
}
func (r *stubEmpRepo) GetByID(_ context.Context, _ domain.TenantID, id domain.EmployeeID) (*domain.Employee, error) {
	if e, ok := r.byID[id.String()]; ok {
		return e, nil
	}
	return nil, domain.ErrNotFound
}
func (r *stubEmpRepo) GetByTenantAndEmail(context.Context, domain.TenantID, string) (*domain.Employee, error) {
	return nil, nil
}
func (r *stubEmpRepo) Update(_ context.Context, e *domain.Employee) error {
	r.byID[e.ID().String()] = e
	return nil
}
func (r *stubEmpRepo) Delete(context.Context, domain.TenantID, domain.EmployeeID) error { return nil }
func (r *stubEmpRepo) ListByTenant(context.Context, domain.TenantID, domain.EmployeeFilters) ([]*domain.Employee, error) {
	return nil, nil
}
func (r *stubEmpRepo) CountByTenant(context.Context, domain.TenantID, domain.EmployeeFilters) (int, error) {
	return 0, nil
}
func (r *stubEmpRepo) GetByManager(context.Context, domain.TenantID, domain.EmployeeID) ([]*domain.Employee, error) {
	return nil, nil
}

type stubDeptRepo struct{ byID map[string]*domain.Department }

func (r *stubDeptRepo) Create(_ context.Context, d *domain.Department) error {
	r.byID[d.ID().String()] = d
	return nil
}
func (r *stubDeptRepo) GetByID(_ context.Context, _ domain.TenantID, id domain.DepartmentID) (*domain.Department, error) {
	if d, ok := r.byID[id.String()]; ok {
		return d, nil
	}
	return nil, domain.ErrNotFound
}
func (r *stubDeptRepo) ListByTenant(context.Context, domain.TenantID) ([]*domain.Department, error) {
	return nil, nil
}
func (r *stubDeptRepo) Update(context.Context, *domain.Department) error { return nil }

type stubPosRepo struct{ byID map[string]*domain.Position }

func (r *stubPosRepo) Create(_ context.Context, p *domain.Position) error {
	r.byID[p.ID().String()] = p
	return nil
}
func (r *stubPosRepo) GetByID(_ context.Context, _ domain.TenantID, id domain.PositionID) (*domain.Position, error) {
	if p, ok := r.byID[id.String()]; ok {
		return p, nil
	}
	return nil, domain.ErrNotFound
}
func (r *stubPosRepo) ListByTenant(context.Context, domain.TenantID) ([]*domain.Position, error) {
	return nil, nil
}
func (r *stubPosRepo) Update(context.Context, *domain.Position) error { return nil }

func TestUpdateEmployee_PartialAndPII(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.MustNewTenantID("550e8400-e29b-41d4-a716-446655440000")

	empRepo := &stubEmpRepo{byID: map[string]*domain.Employee{}}
	deptRepo := &stubDeptRepo{byID: map[string]*domain.Department{}}
	posRepo := &stubPosRepo{byID: map[string]*domain.Position{}}

	dept1, _ := domain.NewDepartment(tenantID, "Engineering")
	dept2, _ := domain.NewDepartment(tenantID, "Platform")
	_ = deptRepo.Create(ctx, dept1)
	_ = deptRepo.Create(ctx, dept2)

	pos1, err := domain.NewPosition(tenantID, "Engineer", domain.LevelSenior)
	if err != nil {
		t.Fatalf("NewPosition pos1: %v", err)
	}
	pos2, err := domain.NewPosition(tenantID, "Lead", domain.LevelLead)
	if err != nil {
		t.Fatalf("NewPosition pos2: %v", err)
	}
	_ = posRepo.Create(ctx, pos1)
	_ = posRepo.Create(ctx, pos2)

	mgr, _ := domain.NewEmployee(tenantID, "mgr@example.com", "Manager", dept1.ID(), pos2.ID())
	emp, _ := domain.NewEmployee(tenantID, "dev@example.com", "Dev One", dept1.ID(), pos1.ID())
	_ = empRepo.Create(ctx, mgr)
	_ = empRepo.Create(ctx, emp)

	h := commands.NewUpdateEmployeeHandler(empRepo, deptRepo, posRepo)

	res, err := h.Handle(ctx, commands.UpdateEmployeeCommand{
		TenantID:     tenantID.String(),
		EmployeeID:   emp.ID().String(),
		FullName:     new("Dev Updated"),
		Phone:        new("+628123456789"),
		Gender:       new("FEMALE"),
		BirthDate:    new("1992-05-14"),
		NationalID:   new("3171010101920001"),
		TaxID:        new("12.345.678.9-012.345"),
		DepartmentID: new(dept2.ID().String()),
		PositionID:   new(pos2.ID().String()),
		ManagerID:    new(mgr.ID().String()),
		Status:       new("ON_LEAVE"),
		ContractType: new("FIXED_TERM"),
	})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if res.FullName != "Dev Updated" || res.Phone != "+628123456789" || res.Gender != "FEMALE" {
		t.Errorf("profile mismatch: %+v", res)
	}
	if res.BirthDate == nil || *res.BirthDate != "1992-05-14" || res.NationalID != "3171010101920001" || res.TaxID != "12.345.678.9-012.345" {
		t.Errorf("pii mismatch: %+v", res)
	}
	if res.DepartmentID != dept2.ID().String() || res.PositionID != pos2.ID().String() || res.ManagerID == nil || *res.ManagerID != mgr.ID().String() {
		t.Errorf("org refs mismatch: %+v", res)
	}
	if res.Status != "ON_LEAVE" || res.ContractType != "FIXED_TERM" {
		t.Errorf("status/contract mismatch: %+v", res)
	}

	// Partial update preserves untouched fields and empty ManagerID clears manager.
	res2, err := h.Handle(ctx, commands.UpdateEmployeeCommand{
		TenantID:   tenantID.String(),
		EmployeeID: emp.ID().String(),
		ManagerID:  new(""),
	})
	if err != nil {
		t.Fatalf("partial Handle: %v", err)
	}
	if res2.FullName != "Dev Updated" || res2.NationalID != "3171010101920001" || res2.ManagerID != nil {
		t.Errorf("partial update broke fields: %+v", res2)
	}
}

func TestUpdateEmployee_ValidationAndErrors(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.MustNewTenantID("550e8400-e29b-41d4-a716-446655440000")

	empRepo := &stubEmpRepo{byID: map[string]*domain.Employee{}}
	deptRepo := &stubDeptRepo{byID: map[string]*domain.Department{}}
	posRepo := &stubPosRepo{byID: map[string]*domain.Position{}}

	dept, _ := domain.NewDepartment(tenantID, "Engineering")
	pos, err := domain.NewPosition(tenantID, "Engineer", domain.LevelSenior)
	if err != nil {
		t.Fatalf("NewPosition pos: %v", err)
	}
	_ = deptRepo.Create(ctx, dept)
	_ = posRepo.Create(ctx, pos)

	emp, _ := domain.NewEmployee(tenantID, "dev@example.com", "Dev One", dept.ID(), pos.ID())
	term, _ := domain.NewEmployee(tenantID, "gone@example.com", "Gone", dept.ID(), pos.ID())
	_ = term.Terminate(time.Now().UTC().Add(time.Hour))
	_ = empRepo.Create(ctx, emp)
	_ = empRepo.Create(ctx, term)

	h := commands.NewUpdateEmployeeHandler(empRepo, deptRepo, posRepo)

	cases := []struct {
		name string
		cmd  commands.UpdateEmployeeCommand
		want error
	}{
		{
			name: "missing employee",
			cmd:  commands.UpdateEmployeeCommand{TenantID: tenantID.String(), EmployeeID: domain.GenerateEmployeeID().String(), FullName: new("X")},
			want: domain.ErrNotFound,
		},
		{
			name: "terminated employee",
			cmd:  commands.UpdateEmployeeCommand{TenantID: tenantID.String(), EmployeeID: term.ID().String(), FullName: new("X")},
			want: domain.ErrConflict,
		},
		{
			name: "self manager",
			cmd:  commands.UpdateEmployeeCommand{TenantID: tenantID.String(), EmployeeID: emp.ID().String(), ManagerID: new(emp.ID().String())},
			want: domain.ErrInvalid,
		},
		{
			name: "unknown department",
			cmd:  commands.UpdateEmployeeCommand{TenantID: tenantID.String(), EmployeeID: emp.ID().String(), DepartmentID: new(domain.GenerateDepartmentID().String())},
			want: domain.ErrInvalid,
		},
		{
			name: "unknown position",
			cmd:  commands.UpdateEmployeeCommand{TenantID: tenantID.String(), EmployeeID: emp.ID().String(), PositionID: new(domain.GeneratePositionID().String())},
			want: domain.ErrInvalid,
		},
		{
			name: "unknown manager",
			cmd:  commands.UpdateEmployeeCommand{TenantID: tenantID.String(), EmployeeID: emp.ID().String(), ManagerID: new(domain.GenerateEmployeeID().String())},
			want: domain.ErrInvalid,
		},
		{
			name: "bad birth date",
			cmd:  commands.UpdateEmployeeCommand{TenantID: tenantID.String(), EmployeeID: emp.ID().String(), BirthDate: new("14-05-1992")},
			want: domain.ErrInvalid,
		},
		{
			name: "bad status",
			cmd:  commands.UpdateEmployeeCommand{TenantID: tenantID.String(), EmployeeID: emp.ID().String(), Status: new("BOGUS")},
			want: domain.ErrInvalid,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := h.Handle(ctx, tc.cmd)
			if !errors.Is(err, tc.want) {
				t.Errorf("err = %v, want %v", err, tc.want)
			}
		})
	}
}
