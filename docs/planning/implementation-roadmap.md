# Implementation Roadmap

Order and gates only; no dates (PRD 11: dates `tbd`) and no status (see GitHub Project #1). Source: [PRD 11](../PRD_HRIS.en.md), [FSD](../FSD_HRIS.en.md), [epic-breakdown.md](epic-breakdown.md).

## 1. Stages

```mermaid
flowchart LR
  R0["R0 Documents (S0)"] --> R1["R1 Stabilisation gate (S3)"] --> R2["R2 Stack alignment (S3)"] --> R3["R3 Suite mode (S4)"] --> R4["R4 Suite integration (S5)"] --> R5["R5 Phase 2 (outside plan)"]
```

| Release | Stage epic | Focus | Exit criteria | Tasks |
| --- | --- | --- | --- | --- |
| R0 | S0 | HRIS BRD/PRD/FSD approved | Docs approved | n/a |
| R1 | `[S3]` | Stabilisation: 7 gates | Gate 1 migrations up-down-up in CI; 2 real login; 3 `UpdateEmployee` + org chart; 4 document presign + rollback with tests; 5 NIK/NPWP/birth date encrypted (`kit/piicrypt`); 6 rate limits enforced; 7 secrets and binaries removed | S3.1-S3.7 |
| R2 | `[S3]` | Alignment to SELA stack | One Go module, REST `/api/v1`, Laravel gateway removed, goose, pgx, slog, RustFS, Dragonfly; opaque session and outbox are target | S3.8-S3.11 |
| R2 | `[S3]` | Defects found in review | Refresh race, document authz, SMTP, channel wipe, leave lost update, audit RLS, hardcoded password | S3.13-S3.19 |
| R2 | `[S3]` | Scope guard | Deferred modules stay deferred (ADR-0004) | S3.12 |
| R3 | `[S4]` | Suite adapters | Six-port suite adapters (`Identity`, `Tenant`, `Entitlement`, `Notification`, `Audit`, `Events`), `hrs.employees.max`, SSO, entitlement degradation | S4.3 |
| R4 | S5 | Cross-product integration | INT-1, INT-2 if demand validated | not in this repo's archive |
| R5 | n/a | Payroll, tax, recruitment, performance | After ADR-0004 prerequisites and legal review | none |

The FSD records what was already built before this repo had issues (as-built vs target); task scope is the gap, per FSD status matrix.

## 2. Ordering rules

- One alignment at a time; HRIS after POS (BRD RISK-HRS-06, decision D12).
- Alignment cannot start before the `stery-kit` extraction (S1) is done; suite mode needs the platform (IAM, ENT, BIL) available.
- Gates in R1 land before new feature work; each gate has a named proof (test, CI job, migration run).
- Module deferrals do not move without an ADR superseding 0004.

## 3. Release checklist (per stage)

- [ ] Every task of the stage Done or explicitly moved by a new issue
- [ ] Stage gate proven (CI job or e2e spec linked in the epic)
- [ ] FSD status/evidence and ADRs updated
- [ ] Staging deploy path works (`cd-staging.yml`: migrate, roll out, `/healthz` smoke)

## 4. Proposed

- Add the Playwright e2e job to CI before R2 is declared done (FSD STACK-SPEC row 17).
- Fix `cd-staging.yml` trigger branch (`main` vs `master`) before R2 staging verification.

Related: [dependencies.md](dependencies.md), [risk-register.md](risk-register.md).
