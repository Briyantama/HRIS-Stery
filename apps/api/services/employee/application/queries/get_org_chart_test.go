package queries_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Briyantama/HRIS-Stery/services/employee/application/queries"
	"github.com/Briyantama/HRIS-Stery/services/employee/domain"
)

type orgEmpRepo struct {
	employees []*domain.Employee
	lastLimit int32
}

func (r *orgEmpRepo) Create(context.Context, *domain.Employee) error { return nil }
func (r *orgEmpRepo) GetByID(context.Context, domain.TenantID, domain.EmployeeID) (*domain.Employee, error) {
	return nil, domain.ErrNotFound
}
func (r *orgEmpRepo) GetByTenantAndEmail(context.Context, domain.TenantID, string) (*domain.Employee, error) {
	return nil, nil
}
func (r *orgEmpRepo) Update(context.Context, *domain.Employee) error                   { return nil }
func (r *orgEmpRepo) Delete(context.Context, domain.TenantID, domain.EmployeeID) error { return nil }
func (r *orgEmpRepo) ListByTenant(_ context.Context, _ domain.TenantID, f domain.EmployeeFilters) ([]*domain.Employee, error) {
	r.lastLimit = f.Limit
	return r.employees, nil
}
func (r *orgEmpRepo) CountByTenant(context.Context, domain.TenantID, domain.EmployeeFilters) (int, error) {
	return len(r.employees), nil
}
func (r *orgEmpRepo) GetByManager(context.Context, domain.TenantID, domain.EmployeeID) ([]*domain.Employee, error) {
	return nil, nil
}

func TestGetOrgChart_TreeAndSubtree(t *testing.T) {
	ctx := context.Background()
	tenantID := domain.MustNewTenantID("550e8400-e29b-41d4-a716-446655440000")
	deptID := domain.GenerateDepartmentID()
	posID := domain.GeneratePositionID()

	ceo, _ := domain.NewEmployee(tenantID, "ceo@example.com", "CEO", deptID, posID)
	vp, _ := domain.NewEmployee(tenantID, "vp@example.com", "VP", deptID, posID)
	dev, _ := domain.NewEmployee(tenantID, "dev@example.com", "Dev", deptID, posID)
	goneMgr, _ := domain.NewEmployee(tenantID, "gone@example.com", "Gone Manager", deptID, posID)
	orphan, _ := domain.NewEmployee(tenantID, "orphan@example.com", "Orphan", deptID, posID)

	ceoID := ceo.ID()
	vpID := vp.ID()
	goneID := goneMgr.ID()
	_ = vp.SetManager(&ceoID)
	_ = dev.SetManager(&vpID)
	_ = orphan.SetManager(&goneID)
	_ = goneMgr.Terminate(time.Now().UTC().Add(time.Hour))

	repo := &orgEmpRepo{employees: []*domain.Employee{ceo, vp, dev, goneMgr, orphan}}
	h := queries.NewGetOrgChartHandler(repo)

	res, err := h.Handle(ctx, queries.GetOrgChartQuery{TenantID: tenantID.String()})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if repo.lastLimit != 1000 {
		t.Errorf("limit = %d, want 1000", repo.lastLimit)
	}
	if len(res.Roots) != 2 {
		t.Fatalf("roots = %d, want 2 (CEO + orphan whose manager terminated)", len(res.Roots))
	}
	if res.Roots[0].ID != ceo.ID().String() || len(res.Roots[0].Reports) != 1 || res.Roots[0].Reports[0].ID != vp.ID().String() {
		t.Fatalf("unexpected CEO branch: %+v", res.Roots[0])
	}
	if len(res.Roots[0].Reports[0].Reports) != 1 || res.Roots[0].Reports[0].Reports[0].ID != dev.ID().String() {
		t.Fatalf("unexpected VP branch: %+v", res.Roots[0].Reports[0])
	}
	if res.Roots[1].ID != orphan.ID().String() {
		t.Errorf("second root = %s, want orphan %s", res.Roots[1].ID, orphan.ID())
	}

	// Subtree rooted at VP.
	sub, err := h.Handle(ctx, queries.GetOrgChartQuery{TenantID: tenantID.String(), RootID: vp.ID().String()})
	if err != nil {
		t.Fatalf("subtree Handle: %v", err)
	}
	if len(sub.Roots) != 1 || sub.Roots[0].ID != vp.ID().String() || len(sub.Roots[0].Reports) != 1 {
		t.Fatalf("unexpected subtree: %+v", sub.Roots)
	}

	// Terminated or missing RootID returns ErrNotFound.
	for _, id := range []string{goneMgr.ID().String(), domain.GenerateEmployeeID().String()} {
		if _, err := h.Handle(ctx, queries.GetOrgChartQuery{TenantID: tenantID.String(), RootID: id}); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("root %s: err = %v, want ErrNotFound", id, err)
		}
	}

	// Invalid RootID returns ErrInvalid.
	if _, err := h.Handle(ctx, queries.GetOrgChartQuery{TenantID: tenantID.String(), RootID: "not-a-uuid"}); !errors.Is(err, domain.ErrInvalid) {
		t.Errorf("invalid root: err = %v, want ErrInvalid", err)
	}
}
