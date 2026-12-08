# System Architecture

Technical reference stays in [FSD_HRIS.en.md](../FSD_HRIS.en.md) section 2; this page is the map. Decisions: [adr/README.md](adr/README.md). Stack versions: [tech-stack.md](tech-stack.md).

## 1. Context

```mermaid
flowchart LR
  U["Browser"] --> W["apps/web SvelteKit (BFF proxy /api)"]
  W -->|"REST /api/v1, bearer from hris_session"| A["apps/api Go binary :8000"]
  A --> PG[("PostgreSQL 18, schema per module, RLS")]
  A --> DF[("Dragonfly: refresh tokens, revocation, stream hris:events")]
  A --> S3[("S3-compatible store: RustFS locally")]
  A --> SMTP["SMTP"]
  K["stery-kit (Go module + @stery/kit)"] -.-> A
  K -.-> W
```

Operating modes (PRD 10): `standalone` (default, own users/sessions/tenants) and `suite` (platform identity, entitlement, notification, audit, events via six ports). Suite adapters are target work (tracker S4.3).

## 2. API modules

| Module | Package | Schema | FSD |
| --- | --- | --- | --- |
| auth | `services/auth` | `auth` | 4.01 |
| employee | `services/employee` | `employee` | 4.02 |
| attendance | `services/attendance` | `attendance` | 4.03 |
| leave | `services/leave` | `leave` | 4.04 |
| notification | `services/notification` | `notification` | 4.05 |
| audit | `services/audit` | `audit` | 4.06 |
| document | `services/document` | `document` | 4.07 |
| ai | none | none | 4.08, not started |
| payroll, tax, recruitment, performance | none | none | 4.09-4.12 deferred (ADR-0004) |

Module skeleton: `domain/`, `application/{commands,queries}/`, `infrastructure/`, `deps.go`, `http.go`. Calls between modules are in-process to exported application handlers; no cross-schema SQL.

## 3. Runtime flows

```mermaid
sequenceDiagram
  participant H as http.go
  participant A as application
  participant R as repository (WithTenantTx)
  participant S as hris:events
  H->>A: command (tenant, actor from authn.FromContext)
  A->>R: persist
  R-->>A: commit
  A->>S: publish after commit
  S-->>A: consumer group (idempotent, processed_events)
```

Event chain (FSD 7.2): `hris.identity.user.registered` creates the employee shell; `hris.workforce.employee.created` seeds leave balances; notification and audit consume events from several domains.

## 4. Deployment

| Env | Source |
| --- | --- |
| Local | `make up` ([MAKEFILE.md](../MAKEFILE.md)), [deployment/local.md](../deployment/local.md): compose runs Dragonfly + RustFS; Postgres on the host |
| Production | [deployment/production.md](../deployment/production.md), `docker-compose.production.yml` |
| Staging | `.github/workflows/cd-staging.yml`: GHCR image, one-shot `migrate up` pod, `kubectl set image`, smoke `/healthz` |

The API image builds from the suite parent directory so `stery-kit/go` is in the context.

## 5. Invariants

Tenant isolation, JWT verification, insert-only audit, publish-after-commit: listed once in [CLAUDE.md](../../CLAUDE.md) and enforced in [security-standards.md](../engineering/security-standards.md).

## 6. Legacy

The June 2026 Laravel gateway, per-service Go modules, gRPC, NATS and `go.work` were removed by ADR-0005/0006. Any remnant: fix in place, do not extend. `PHASE5_*.md` describe that layout and are marked superseded.

## Definition of Done (architecture change)

- [ ] ADR added or superseded; [adr/README.md](adr/README.md) updated
- [ ] FSD section 2 and this page updated
- [ ] CLAUDE.md invariants updated if they change
