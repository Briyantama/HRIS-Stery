package commands

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Briyantama/HRIS-Stery/services/employee/domain"
)

// UpdateEmployeeCommand is the input DTO for partially updating an employee.
// Nil pointer fields keep their existing value; empty strings on BirthDate or ManagerID clear them.
type UpdateEmployeeCommand struct {
	TenantID     string
	EmployeeID   string
	FullName     *string
	Phone        *string
	Gender       *string
	BirthDate    *string
	NationalID   *string
	TaxID        *string
	DepartmentID *string
	PositionID   *string
	ManagerID    *string
	Status       *string
	ContractType *string
	ActorID      string
}

// UpdateEmployeeResult is the updated employee snapshot.
type UpdateEmployeeResult struct {
	ID              string
	Email           string
	FullName        string
	Phone           string
	Gender          string
	BirthDate       *string
	NationalID      string
	TaxID           string
	DepartmentID    string
	PositionID      string
	ManagerID       *string
	Status          string
	ContractType    string
	JoinDate        int64
	TerminationDate *int64
	CreatedAt       int64
	UpdatedAt       int64
}

// UpdateEmployeeHandler implements the partial employee update use case.
type UpdateEmployeeHandler struct {
	employeeRepo   domain.EmployeeRepository
	departmentRepo domain.DepartmentRepository
	positionRepo   domain.PositionRepository
}

// NewUpdateEmployeeHandler creates a new update employee handler.
func NewUpdateEmployeeHandler(
	employeeRepo domain.EmployeeRepository,
	departmentRepo domain.DepartmentRepository,
	positionRepo domain.PositionRepository,
) *UpdateEmployeeHandler {
	return &UpdateEmployeeHandler{
		employeeRepo:   employeeRepo,
		departmentRepo: departmentRepo,
		positionRepo:   positionRepo,
	}
}

// Handle validates references, applies partial updates, and persists the employee.
func (h *UpdateEmployeeHandler) Handle(ctx context.Context, cmd UpdateEmployeeCommand) (*UpdateEmployeeResult, error) {
	tenantID, err := domain.NewTenantID(cmd.TenantID)
	if err != nil {
		return nil, fmt.Errorf("%w: tenant_id: %w", domain.ErrInvalid, err)
	}
	empID, err := domain.NewEmployeeID(cmd.EmployeeID)
	if err != nil {
		return nil, fmt.Errorf("%w: employee_id: %w", domain.ErrInvalid, err)
	}

	emp, err := h.employeeRepo.GetByID(ctx, tenantID, empID)
	if err != nil {
		return nil, fmt.Errorf("load employee: %w", err)
	}

	fullName := emp.FullName()
	if cmd.FullName != nil {
		fullName = *cmd.FullName
	}
	phone := emp.Phone()
	if cmd.Phone != nil {
		phone = *cmd.Phone
	}
	gender := emp.Gender()
	if cmd.Gender != nil {
		gender = domain.Gender(*cmd.Gender)
	}
	contractType := emp.ContractType()
	if cmd.ContractType != nil {
		contractType = domain.ContractType(*cmd.ContractType)
	}

	deptID := emp.DepartmentID()
	if cmd.DepartmentID != nil {
		deptID, err = domain.NewDepartmentID(*cmd.DepartmentID)
		if err != nil {
			return nil, fmt.Errorf("%w: department_id: %w", domain.ErrInvalid, err)
		}
		if _, err = h.departmentRepo.GetByID(ctx, tenantID, deptID); err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return nil, fmt.Errorf("%w: department not found", domain.ErrInvalid)
			}
			return nil, fmt.Errorf("load department: %w", err)
		}
	}

	posID := emp.PositionID()
	if cmd.PositionID != nil {
		posID, err = domain.NewPositionID(*cmd.PositionID)
		if err != nil {
			return nil, fmt.Errorf("%w: position_id: %w", domain.ErrInvalid, err)
		}
		if _, err = h.positionRepo.GetByID(ctx, tenantID, posID); err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return nil, fmt.Errorf("%w: position not found", domain.ErrInvalid)
			}
			return nil, fmt.Errorf("load position: %w", err)
		}
	}

	managerID := emp.ManagerID()
	if cmd.ManagerID != nil {
		if *cmd.ManagerID == "" {
			managerID = nil
		} else {
			mid, err := domain.NewEmployeeID(*cmd.ManagerID)
			if err != nil {
				return nil, fmt.Errorf("%w: manager_id: %w", domain.ErrInvalid, err)
			}
			if !mid.Equals(emp.ID()) {
				if _, err = h.employeeRepo.GetByID(ctx, tenantID, mid); err != nil {
					if errors.Is(err, domain.ErrNotFound) {
						return nil, fmt.Errorf("%w: manager not found", domain.ErrInvalid)
					}
					return nil, fmt.Errorf("load manager: %w", err)
				}
			}
			managerID = &mid
		}
	}

	if err := emp.UpdateProfile(fullName, phone, gender, deptID, posID, managerID, contractType); err != nil {
		return nil, err
	}

	if cmd.BirthDate != nil || cmd.NationalID != nil || cmd.TaxID != nil {
		birthDate := emp.BirthDate()
		if cmd.BirthDate != nil {
			if *cmd.BirthDate == "" {
				birthDate = nil
			} else {
				t, err := time.Parse(time.DateOnly, *cmd.BirthDate)
				if err != nil {
					return nil, fmt.Errorf("%w: birth_date must be YYYY-MM-DD", domain.ErrInvalid)
				}
				birthDate = &t
			}
		}
		nationalID := emp.NationalID()
		if cmd.NationalID != nil {
			nationalID = *cmd.NationalID
		}
		taxID := emp.TaxID()
		if cmd.TaxID != nil {
			taxID = *cmd.TaxID
		}
		if err := emp.SetPII(birthDate, nationalID, taxID); err != nil {
			return nil, err
		}
	}

	if cmd.Status != nil {
		if err := emp.UpdateStatus(domain.EmploymentStatus(*cmd.Status)); err != nil {
			return nil, fmt.Errorf("%w: %w", domain.ErrInvalid, err)
		}
	}

	if err := h.employeeRepo.Update(ctx, emp); err != nil {
		return nil, fmt.Errorf("persist employee: %w", err)
	}

	res := &UpdateEmployeeResult{
		ID:           emp.ID().String(),
		Email:        emp.Email(),
		FullName:     emp.FullName(),
		Phone:        emp.Phone(),
		Gender:       string(emp.Gender()),
		NationalID:   emp.NationalID(),
		TaxID:        emp.TaxID(),
		DepartmentID: emp.DepartmentID().String(),
		PositionID:   emp.PositionID().String(),
		Status:       string(emp.Status()),
		ContractType: string(emp.ContractType()),
		JoinDate:     emp.JoinDate().Unix(),
		CreatedAt:    emp.CreatedAt().Unix(),
		UpdatedAt:    emp.UpdatedAt().Unix(),
	}
	if emp.BirthDate() != nil {
		bd := emp.BirthDate().UTC().Format(time.DateOnly)
		res.BirthDate = &bd
	}
	if emp.ManagerID() != nil {
		mid := emp.ManagerID().String()
		res.ManagerID = &mid
	}
	if emp.TerminationDate() != nil {
		td := emp.TerminationDate().Unix()
		res.TerminationDate = &td
	}
	return res, nil
}
