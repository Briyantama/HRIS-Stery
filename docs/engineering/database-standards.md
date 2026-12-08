# Database Standards

Sources: CLAUDE.md, ADR-0002, `apps/api/internal/db/migrations`, `scripts/check.sh`. PostgreSQL 18 (CI image `postgres:18.6`), goose v3.26.0 (`stery-kit/go/go.mod`), pgx/v5 5.11.0 (`apps/api/go.mod`).

## 1. Migrations

| Rule | Detail |
| --- | --- |
| Tool | goose SQL files `NNNN_name.sql`, embedded in the binary; `go run ./cmd/migrate up\|down` reads `DATABASE_URL` (`MIGRATE_DATABASE_URL` in `make up`) |
| One change, one file, both `-- +goose Up` and `-- +goose Down` | CLAUDE.md |
| Never edit an applied migration; add a new one | CLAUDE.md |
| Number inside the module's range | below |
| Gate | up, down, up on a fresh DB must pass (FR-HRS-SEC.2) |

| Range | Module |
| --- | --- |
| 0001 | bootstrap |
| 0011-0014 | auth |
| 0021-0022, 0073 | employee |
| 0031-0032 | attendance |
| 0041-0042 | leave |
| 0051 | notification |
| 0061-0062 | audit |
| 0071 | document |
| 0072, 0074, 0075 | cross-cutting (grants, uuidv7 defaults, query indexes) |

New module: take the next free decade (e.g. 0081) and record it in CLAUDE.md.

## 2. Table shape

- Every table: `id UUID PRIMARY KEY` (default per 0074 `uuidv7()`; CLAUDE.md still says `gen_random_uuid()`, FSD target says `uuidv7()`: follow migration 0074), `tenant_id UUID NOT NULL`, `created_at`/`updated_at TIMESTAMPTZ`.
- One schema per service; a service never queries another's schema.
- Index every query pattern before merge; lists paginate. Use `IF NOT EXISTS` only when the name can legitimately pre-exist; duplicate index names across migrations broke fresh installs before.

## 3. RLS and roles (ADR-0002)

- RLS on every `tenant_id` table; `hris_app` NOBYPASSRLS, `hris_admin` BYPASSRLS (migrations only).
- App grants narrowed to SELECT/INSERT/UPDATE (0072); `audit.entries` insert-only.
- Repositories: `pgtenant.WithTenantTx` on every call.
- New tenant table checklist: RLS enabled, policy, grants to `hris_app`, cross-tenant test.

## 4. Access code

- pgx/v5 + pgxpool; sqlc output only where it already exists (`services/auth`, `sqlc.yaml`). Target stack is raw pgx SQL (FSD 2.1 row 5): do not add new sqlc.
- `:execresult` calls check `RowsAffected()==0` for not-found.
- No SQL in `domain/` or `application/`.
- Events: consumers insert a processed-events row `INSERT ... ON CONFLICT DO NOTHING`.

## 5. Data

PII columns (NIK, NPWP, birth date) move to `kit/piicrypt` with blind index (FR-HRS-SEC.3). Retention per class `tbd` (Q-HRS-04). Backups and restore drill: NFR-HRS-14, RPO/RTO `tbd`.

## 6. Proposed

- Online-safe migration rule for large tables: add column nullable, backfill in batches, then constrain. No large tables exist yet.

## Definition of Done

- [ ] Up and Down present; up-down-up passes on fresh DB
- [ ] RLS, grants, indexes in the same migration
- [ ] Number within range; no applied file edited
- [ ] Cross-tenant test

Related: [security-standards.md](security-standards.md), [testing-strategy.md](testing-strategy.md), [ADR-0002](../adr/0002-postgres-rls-for-tenant-isolation.md).
