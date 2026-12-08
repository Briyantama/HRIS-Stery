# Scalability and Maintainability

Numeric targets (availability, p95 latency, RPO/RTO) are `tbd` in the PRD/FSD (Q-HRS-07, Q-HRS-15); none is invented here. Sources: [FSD 9](../FSD_HRIS.en.md), ADR-0005/0006, `.github/workflows/cd-staging.yml`, `docker-compose.production.yml`.

## 1. Scaling model

| Dimension | Current | Ceiling / next step |
| --- | --- | --- |
| API | One stateless Go binary (`cmd/api`); state in Postgres and Dragonfly | Horizontal replicas behind a proxy; staging runs `deployment/hris-api` on Kubernetes (`cd-staging.yml`) |
| Event consumers | Goroutines in the API process, Dragonfly consumer groups | Groups already allow multiple replicas to share work; split to a worker binary only if consumer load hurts API latency (needs ADR) |
| Postgres | One instance, one schema per module, RLS | Read replica or per-module DB is a later split; the schema-per-module rule keeps that open |
| Tenancy | Shared tables, `tenant_id` + RLS | Indexes must lead with `tenant_id` where queries filter by it |
| Files | S3-compatible store, presigned URLs | Bytes never pass through the API |
| Module split | In-process calls between packages | Boundaries (exported application handlers, events) are the future split seams; no gRPC now (ADR-0005) |

## 2. Performance rules

- Pagination on every list (default 20, max 100).
- No N+1: `GetPermissions` stays one query; batch lookups in handlers.
- Index every query pattern in the migration that adds it (see 0032, 0042, 0075 precedent).
- Rate limits on login and sensitive routes via `ratelimit` kit package (thresholds `tbd`, FR-HRS-SEC.6).
- Load test on the real stack before claiming a latency number (NFR-HRS-07).

## 3. Reliability

| Item | Rule |
| --- | --- |
| Health | `GET /healthz`; `make status`; smoke test in CD |
| Events | Un-acked on failure, retried; idempotent consumers make replays safe |
| Migrations | Reversible; run before roll-out as a one-shot pod (`cd-staging.yml`) |
| Backups | Scheduled backup + restore drill (NFR-HRS-14), targets `tbd` |

## 2b. Maintainability

| Rule | Why |
| --- | --- |
| Module skeleton identical across `services/*` | A new module is copy-shaped, reviewable by diff |
| Business rules only in `domain/`, `application/` | Tests need no HTTP or DB for rules |
| Shared code lives in `stery-kit`, changed there | One fix for the suite, no drift |
| Docs change with code (FSD, ADR, route table) | FSD 11.3 records what happens when status docs rot |
| One ADR per architectural change; superseded ADRs kept | See [adr/README.md](../architecture/adr/README.md) |
| Prefer deleting over adding; `ponytail:` marks ceilings | Keeps the single binary small |

## 3b. Proposed

- Revisit the consumers-in-API choice when a second replica shows duplicate side effects in logs.
- Add p95 budgets per route class once Q-HRS-15 is decided.

## Definition of Done

- [ ] New query has an index matching its filter
- [ ] New list is paginated
- [ ] No state held in process memory that a second replica would not share (`ttlcache` is per-process: only for derived data)
- [ ] Docs and ADR updated with the change

Related: [system-architecture.md](../architecture/system-architecture.md), [risk-register.md](../planning/risk-register.md).
