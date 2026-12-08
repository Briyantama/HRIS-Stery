# Testing Strategy

Sources: `scripts/check.sh`, `.github/workflows/ci.yml`, [MAKEFILE.md](../MAKEFILE.md), CLAUDE.md, `apps/web/package.json`.

## 1. Levels

| Level | Tooling | Where | Runs |
| --- | --- | --- | --- |
| Go unit | `go test`, testify, miniredis | `apps/api/**/*_test.go`, external `_test` packages | `go` CI job |
| Go DB / integration | `testdb.NewMigratedURL(t)` (template-clone DBs, wraps `stery-kit/testdb`); skips when `TEST_DATABASE_URL` unset | `services/*/*_test.go` (e.g. `rls_test.go`, `auth_integration_test.go`) | `go` CI job (Postgres 18.6 service) |
| Redis-protocol | Dragonfly via compose, `TEST_REDIS_ADDR`/`TEST_REDIS_PASSWORD` | consumers, auth | `go` CI job |
| Web unit | Vitest (`npm run test:unit`) | `apps/web/src/**/*.test.ts`, `tests/unit` | `web` CI job |
| Web type/lint | `npm run check` (svelte-kit sync + svelte-check) | `apps/web` | `web` CI job |
| Web e2e | Playwright (`npm run test:e2e`, `tests/e2e/*.spec.ts`) | needs running stack | Not in CI |
| Image build | `docker build -f apps/api/Dockerfile` | repo + `stery-kit` | `image` CI job |

## 2. Gates

```mermaid
flowchart LR
  L["local: targeted go test, npm run check, vitest"] --> CI["CI: image, go, web"] --> M["merge"]
```

| Gate | Command | Note |
| --- | --- | --- |
| Full gate | `make check` = `bash scripts/check.sh` | needs `TEST_DATABASE_URL`, `TEST_REDIS_ADDR` (or `REDIS_ADDR` in `.env`); stages via `CHECK_STAGES` (`go`, `web`) |
| Go | gofmt, `go vet ./...`, golangci-lint, `go test [-race] ./... -cover` | `RACE=1` adds `-race` (cgo); CI only |
| Web | `npm run check`, `npm run test:unit` (if script present) | |

Locally run targeted tests (`go test ./services/leave/...`), `npm run check`, Vitest (CLAUDE.md).

## 3. Rules

- Tests in external `_test` packages, table-driven or Arrange/Act/Assert.
- Every module has a cross-tenant test: tenant A cannot read or write tenant B (FR-HRS-SEC.2), against real Postgres with the NOBYPASSRLS app role.
- Every event consumer: idempotency test (second delivery is a no-op) and failed-mark stays un-acked.
- Migrations: up, down, up on a fresh DB (FR-HRS-SEC.2, tracker S3.1).
- Bug fix: RED test first, GREEN commit hash goes on the issue ([github-workflow.md](github-workflow.md)).
- No `t.Skip` as a way to pass; the only allowed skip is missing `TEST_DATABASE_URL`.

## 4. Proposed

- Coverage floor 80% (STACK-SPEC row 17 in [FSD 2.1](../FSD_HRIS.en.md)); `check.sh` enforces none today, `-cover` only reports.
- Playwright e2e job in CI (STACK-SPEC job `e2e`); not present in `ci.yml`.
- Catalogue parity test `{id,en}` (NFR-HRS-12) once i18n lands.

## Definition of Done

- [ ] New logic has a test at the lowest level that proves it
- [ ] Cross-tenant test present for new tenant tables/routes
- [ ] `go` and `web` CI jobs green; `-race` clean

Related: [security-standards.md](security-standards.md), [database-standards.md](database-standards.md).
