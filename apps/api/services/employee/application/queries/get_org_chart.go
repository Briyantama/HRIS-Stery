package queries

import (
	"context"
	"fmt"

	"github.com/Briyantama/HRIS-Stery/services/employee/domain"
)

const orgChartLimit = 1000

// GetOrgChartQuery requests the tenant's reporting hierarchy, optionally rooted at RootID.
type GetOrgChartQuery struct {
	TenantID string
	RootID   string
}

// OrgNode is one employee and their direct reports in the org chart.
type OrgNode struct {
	ID           string     `json:"id"`
	FullName     string     `json:"full_name"`
	Email        string     `json:"email"`
	DepartmentID string     `json:"department_id"`
	PositionID   string     `json:"position_id"`
	ManagerID    *string    `json:"manager_id"`
	Status       string     `json:"status"`
	Reports      []*OrgNode `json:"reports"`
}

// GetOrgChartResult holds the top-level nodes of the org chart (or the single requested root).
type GetOrgChartResult struct {
	Roots []*OrgNode
}

// GetOrgChartHandler builds the reporting tree for non-terminated employees in a tenant.
type GetOrgChartHandler struct {
	employeeRepo domain.EmployeeRepository
}

// NewGetOrgChartHandler creates a new org chart query handler.
func NewGetOrgChartHandler(employeeRepo domain.EmployeeRepository) *GetOrgChartHandler {
	return &GetOrgChartHandler{employeeRepo: employeeRepo}
}

// Handle fetches up to 1000 tenant employees and links direct reports under their managers.
func (h *GetOrgChartHandler) Handle(ctx context.Context, query GetOrgChartQuery) (*GetOrgChartResult, error) {
	tenantID, err := domain.NewTenantID(query.TenantID)
	if err != nil {
		return nil, fmt.Errorf("%w: tenant_id: %w", domain.ErrInvalid, err)
	}
	var rootID domain.EmployeeID
	if query.RootID != "" {
		rootID, err = domain.NewEmployeeID(query.RootID)
		if err != nil {
			return nil, fmt.Errorf("%w: root_id: %w", domain.ErrInvalid, err)
		}
	}

	// ponytail: single-page scan up to 1000 employees; paginate or use recursive CTE if tenants exceed 1000 active staff.
	employees, err := h.employeeRepo.ListByTenant(ctx, tenantID, domain.EmployeeFilters{
		Limit:  orgChartLimit,
		Offset: 0,
	})
	if err != nil {
		return nil, fmt.Errorf("list employees: %w", err)
	}

	nodes := make(map[string]*OrgNode, len(employees))
	ordered := make([]*OrgNode, 0, len(employees))
	for _, emp := range employees {
		if emp.IsTerminated() {
			continue
		}
		var mid *string
		if emp.ManagerID() != nil {
			s := emp.ManagerID().String()
			mid = &s
		}
		n := &OrgNode{
			ID:           emp.ID().String(),
			FullName:     emp.FullName(),
			Email:        emp.Email(),
			DepartmentID: emp.DepartmentID().String(),
			PositionID:   emp.PositionID().String(),
			ManagerID:    mid,
			Status:       string(emp.Status()),
			Reports:      []*OrgNode{},
		}
		nodes[n.ID] = n
		ordered = append(ordered, n)
	}

	roots := make([]*OrgNode, 0)
	for _, n := range ordered {
		if n.ManagerID != nil {
			if parent, ok := nodes[*n.ManagerID]; ok && parent.ID != n.ID {
				parent.Reports = append(parent.Reports, n)
				continue
			}
		}
		roots = append(roots, n)
	}

	if query.RootID != "" {
		root, ok := nodes[rootID.String()]
		if !ok {
			return nil, fmt.Errorf("root employee not found: %w", domain.ErrNotFound)
		}
		return &GetOrgChartResult{Roots: []*OrgNode{root}}, nil
	}

	return &GetOrgChartResult{Roots: roots}, nil
}
