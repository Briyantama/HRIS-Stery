# API Standards

Sources: CLAUDE.md, [FSD 6](../FSD_HRIS.en.md), `apps/api/cmd/api/routes.go`. REST over stdlib `net/http` ServeMux; no gRPC, no gateway tier (ADR-0005).

## 1. Routes

| Rule | Detail |
| --- | --- |
| Pattern | `"VERB /api/v1/..."` registered by `services/<name>/http.go` `HTTPHandler.Register(mux)`; mounted in `cmd/api/routes.go` `newMux` |
| Public | only `POST /api/v1/auth/login\|refresh\|register`, `GET /healthz` |
| Protected | wrapped by `authn.Authenticate`; roles via `authn.WithRole` (`hr_admin`, `manager`, `employee`) |
| Static before `{id}` | ServeMux precedence, e.g. `/api/v1/employees/org-chart` before `/api/v1/employees/{id}` (FSD 6.1) |
| Deferred modules (payroll, tax, recruitment, performance) | 501 if a route exists (ADR-0004) |

## 2. Envelope and errors

```json
{ "success": true, "data": {}, "error": null }
```

| Rule | Detail |
| --- | --- |
| Write only via `httpx.WriteSuccess` / `httpx.WriteError`; decode via `httpx.DecodeJSON` | golang.md |
| Error text is a short fixed sentence; unexpected = 500 `internal error`, never `err.Error()` | CLAUDE.md |

| Status | Use |
| --- | --- |
| 200 | read, update, action |
| 201 | create, with `Location` |
| 400 | bad JSON |
| 422 | validation |
| 409 | conflict |
| 404 | missing or cross-tenant |
| 401 / 403 | unauthenticated / forbidden |

## 3. Shape

- JSON fields `snake_case`.
- Lists: `?page=&per_page=` (default 20, max 100), response `{items,page,per_page,total}`. Pagination mandatory on lists (NFR-HRS-07).
- Tenant, actor, employee-self ids never in the body: from `authn.FromContext`.
- IDs are UUIDs (`uuidv7()` defaults, migration 0074).

## 4. Versioning and change

- Additive changes within `/api/v1`; breaking change needs a new version path and an ADR.
- Route table in [FSD 6.2](../FSD_HRIS.en.md) is the contract; update it with the code. Web client types follow in `apps/web/src/lib/schemas/`.
- Every new route: handler test (`http_test.go` pattern), role check, cross-tenant test.

## 5. Events (internal API)

Stream `hris:events` (ADR-0006). Envelope: `event_id` (UUIDv7), `event_type`, `tenant_id`, `actor_id`, `occurred_at`, `schema_version`, `payload`. Type `hris.{domain}.{entity}.{verb}`. Publish after DB commit. Payload changes bump `schema_version`.

## 6. Proposed

- Idempotency-key header for non-idempotent POSTs: not in repo; add when a client needs retries.
- OpenAPI document: none exists; FSD 6.2 is the contract until a consumer needs it.

## Definition of Done

- [ ] Route in `http.go`, mounted in `newMux`, auth and role explicit
- [ ] Envelope, status codes, pagination as above
- [ ] FSD 6.2 row updated
- [ ] Handler + cross-tenant tests

Related: [security-standards.md](security-standards.md), [design-patterns.md](design-patterns.md).
