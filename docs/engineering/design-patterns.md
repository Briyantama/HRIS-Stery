# Design Patterns

Patterns in use, taken from the code layout and CLAUDE.md. Rule of thumb: add a pattern when a second variant exists; no interface with one implementation unless it is a real boundary (DB, HTTP, queue, clock, object store, test seam). Mark deliberate ceilings with `ponytail:`.

## 1. In use

| Pattern | Where | Rule |
| --- | --- | --- |
| Layered modules | `services/<name>/{domain,application,infrastructure}` + `http.go` | Dependencies point inward; see [coding-standards.md](coding-standards.md) |
| CQRS-lite | `application/commands`, `application/queries` | Split by write/read handler, same DB; no separate read store |
| Repository (port in domain, adapter in infrastructure) | `domain/repositories.go`, `infrastructure/postgres` | Real boundary (DB); business logic never in the adapter |
| Value objects | `TenantID`, `LeaveRequestID`, `EmployeeID` in `domain/` | Never compare raw strings for identity |
| Composition root | `deps.go` (`Deps`, `Build(d)`) per module, `cmd/api/main.go` wires | Constructor injection; no globals, no `init()` |
| Tenant unit of work | `pgtenant.WithTenantTx` | Every tenant repo call inside it |
| Domain events + publish-after-commit | `domain/events.go`, `infrastructure/event_publisher.go` | Publish after commit, never inside the transaction |
| Idempotent consumer | `ConsumerGroup/Consumers` in `deps.go`, `consumers.go` | `processed_events` insert `ON CONFLICT DO NOTHING`; failed mark stays un-acked |
| Adapter (HTTP) | `http.go` `HTTPHandler.Register(mux)` | Decode, call handler, `httpx.Write*`; nothing else |
| BFF proxy | `apps/web` `/api/[...path]` + `hooks.server.ts` | Attaches bearer from HttpOnly cookie; browser never holds the token |

## 2. Planned, not built

| Pattern | Source | Gate to adopt |
| --- | --- | --- |
| Port/adapter pair `standalone` / `suite` (`Identity`, `Tenant`, `Entitlement`, `Notification`, `Audit`, `Events`) | [FSD 2.3](../FSD_HRIS.en.md), tracker S4.3 | Introduce when the second (suite) adapter is implemented, not before |
| Transactional outbox | FSD STACK-SPEC row 10; ADR-0006 chose stream-after-commit | Needs an ADR amending ADR-0006 |
| Strategy per notification channel | `PUT notification-channels/{channel}` | Already two channels (email, in-app); keep a map, no registry framework |

## 3. Avoid

- Factory for one product, generic base repository, service locator, event bus abstraction over the stream.
- Cross-service schema access: call the other package's application handler or consume its events.
- Distributed-system patterns (saga, circuit breaker, service mesh): one process, none needed ([scalability-and-maintainability.md](scalability-and-maintainability.md)).

## 4. Choosing

```mermaid
flowchart TD
  Q["Need a new abstraction?"] -->|second variant exists or requested| Y["Add it, small, caller-owned"]
  Q -->|speculative| N["Do not; leave a ponytail: note if a ceiling is known"]
```

## Definition of Done

- [ ] No new interface with a single implementation outside a real boundary
- [ ] New module follows the module skeleton in [system-architecture.md](../architecture/system-architecture.md)
- [ ] Pattern changes with architectural effect have an ADR
