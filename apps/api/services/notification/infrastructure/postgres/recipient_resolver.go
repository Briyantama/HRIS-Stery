package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/Briyantama/HRIS-Stery/services/notification/domain"
	"github.com/Briyantama/stery-kit/go/pgtenant"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RecipientResolver struct {
	pool *pgxpool.Pool
}

func NewRecipientResolver(pool *pgxpool.Pool) domain.RecipientResolver {
	return &RecipientResolver{pool: pool}
}

func (r *RecipientResolver) ResolveEmail(ctx context.Context, tenantID domain.TenantID, recipientID domain.RecipientID) (string, error) {
	var email string
	err := pgtenant.WithTenantTx(ctx, r.pool, tenantID.String(), "", func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT email FROM (
				SELECT email FROM employee.employees WHERE tenant_id = $1 AND id = $2
				UNION ALL
				SELECT email FROM auth.users WHERE tenant_id = $1 AND id = $2
			) t LIMIT 1`,
			tenantID.String(),
			recipientID.String(),
		).Scan(&email)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("resolve recipient email: %w", err)
	}
	return email, nil
}
