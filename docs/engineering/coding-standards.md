# Coding Standards

Sources: [CLAUDE.md](../../CLAUDE.md), `.claude/rules/golang.md`, `.claude/rules/svelte.md`. Repo conventions win over generic advice. Pinned versions: Go 1.27.3 (`apps/api/go.mod`), Node >= 20.19, Svelte 5, SvelteKit 2, TypeScript 6 (`apps/web/package.json`).

## 1. Scope

| Surface | Standard |
| --- | --- |
| `apps/api` (Go) | This doc; new work lands here (ADR-0005) |
| `apps/web` (SvelteKit) | Section 4 |
| Legacy Laravel/PHP gateway | Removed from the tree (ADR-0005). Do not reintroduce; if found in history or forks: fix in place, do not extend |

## 2. Layers (Go)

```mermaid
flowchart LR
  H["http.go"] --> A["application/{commands,queries}"] --> D["domain"]
  I["infrastructure"] --> A
```

| Rule | Source |
| --- | --- |
| Business rules only in `domain/` and `application/`; `http.go`, repositories hold none | CLAUDE.md |
| A service never queries another service's schema; call its exported application handler or consume its events | `.claude/rules/system.md` |
| Constructor injection (`deps.go`: `Deps`, `Build(d)`); no `init()`, no package-level DB/Redis/publisher | golang.md |
| `context.Context` first arg of every I/O function; errors wrapped with `%w` | golang.md |
| `TenantID` value object; no `any` / `interface{}` in domain types | CLAUDE.md |
| Interfaces only at real boundaries (repository ports, publisher, clock, object store); none with one impl for convenience | `oop-solid` rule; `ponytail:` marks deliberate ceilings |

## 3. Go style

- `log/slog` with `InfoContext`/`ErrorContext`, add `tenant_id` where known. Never log tokens, passwords, PII.
- Do not use zap, OpenTelemetry, Prometheus, gRPC, NATS, golang-migrate (superseded by ADR-0005/0006).
- Shared code (`httpx`, `health`, `objstore`, `migrate`, `testdb`, `pgtenant`, `events`, `authn`, `ratelimit`) comes from `stery-kit`; never copy it here, change it in the kit repo.
- Comments only for a non-obvious why.
- Gate: `gofmt -l .` empty, `go vet ./...`, `golangci-lint run --timeout 15m` (CI pins `v2.15.0`).

## 4. Web style

| Rule | Source |
| --- | --- |
| TanStack Query for all server state; no raw `fetch` in `+page.svelte` | svelte.md |
| `src/lib/api/client.ts` is the only API caller; unwraps `{success,data,error}` | svelte.md |
| Zod schemas in `src/lib/schemas/`; fields snake_case as the API sends | svelte.md |
| Auth guard in `hooks.server.ts`; route groups `(auth)` public, `(app)` protected | svelte.md |
| Stores hold UI-only state; no business calculations in components; no server-only imports in client files | svelte.md |
| Gate: `npm run check`; `npm run lint` and `npm run format` exist as scripts but are not in CI | package.json, check.sh |

Design language: [DESIGN.md](../../DESIGN.md), [PRODUCT.md](../../PRODUCT.md).

## 5. Review checklist

- [ ] Layer direction respected; no logic in `http.go`
- [ ] Tenant/actor from `authn.FromContext`, not the body
- [ ] Errors: fixed sentences out, `%w` in
- [ ] No Phase 2 code (ADR-0004); routes, if any, return 501
- [ ] Naming and file size match neighbours; no speculative abstraction

## Definition of Done

- [ ] gofmt, vet, golangci-lint, `npm run check` clean
- [ ] Layer and forbidden-list rules above hold
- [ ] Architectural change has an ADR ([adr/README.md](../architecture/adr/README.md))

Related: [design-patterns.md](design-patterns.md), [api-standards.md](api-standards.md), [testing-strategy.md](testing-strategy.md).
