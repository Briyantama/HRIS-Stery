# Tech Stack

Versions read from manifests; do not use an API newer than the pin without proposing an upgrade. Target stack rationale: [FSD 2.1](../FSD_HRIS.en.md) (STACK-SPEC, source SELA).

## 1. Pinned

| Layer | Choice | Pin | Source |
| --- | --- | --- | --- |
| Language | Go | 1.27.3 | `apps/api/go.mod`, `Dockerfile` (`golang:1.27.3-alpine`) |
| HTTP | stdlib `net/http` ServeMux | with Go | `cmd/api/routes.go` |
| DB driver | pgx/v5 | v5.11.0 | `apps/api/go.mod` |
| Migrations | goose | v3.26.0 | `stery-kit/go/go.mod` |
| Database | PostgreSQL | 18.6 (CI image) | `ci.yml` |
| State store / events | Dragonfly via go-redis/v9 | v9.22.0 | `go.mod`, `deploy/docker-compose.yml` (image tag `latest`: see Proposed) |
| Object storage | RustFS (S3), aws-sdk-go-v2 | s3 v1.113.2 | `go.mod`, compose |
| Auth | golang-jwt/v5 RS256, bcrypt via `x/crypto` | v5.3.1, v0.40.0 | `go.mod` |
| Logging | `log/slog` | stdlib | CLAUDE.md |
| Go tests | testify, miniredis | v1.11.1, v2.39.0 | `go.mod` |
| Lint | golangci-lint | v2.15.0 | `ci.yml` |
| Web | SvelteKit / Svelte | ^2.63.0 / ^5.56.1 | `apps/web/package.json` |
| Build | Vite, TypeScript | ^8.0.16, ^6.0.3 | same |
| Styling / data | Tailwind ^4, TanStack Svelte Query ^5.62.8, Zod ^3.24.1 | | same |
| Web tests | Vitest ^4.1.11, Playwright ^1.63.0 | | same |
| Runtime | Node | >= 20.19 (CI uses 22) | `package.json`, `ci.yml` |
| Shared | `stery-kit` Go module, `@stery/kit` | sibling checkout | CLAUDE.md |
| CI | GitHub Actions: `image`, `go`, `web`; CD staging | | `.github/workflows` |

## 2. Superseded, do not reintroduce

| Was | Now | ADR |
| --- | --- | --- |
| Laravel 11 gateway (Sanctum, PHP) | Go REST in `apps/api` | 0005 |
| gRPC + grpc-gateway + buf/proto | REST only | 0001 superseded by 0005 |
| NATS JetStream | Dragonfly stream `hris:events` | 0003 superseded by 0006 |
| golang-migrate, zap, OTel, per-service modules, `go.work`, MinIO, PgBouncer | goose, slog, one module, RustFS | 0005 |

## 3. Target gaps (from STACK-SPEC, not yet as-built)

Opaque session (FR-HRS-SEC.4), `ssr=false` + `adapter-static` (blocked by the BFF cookie proxy), outbox, gRPC for machine clients, `kit/piicrypt`, i18n `{id,en}`. See the as-built table in FSD 2.1.

## 4. Proposed

- Pin the Dragonfly and RustFS compose image tags instead of `latest`.
- Align CI Node (22) with the stated minimum or document why they differ.

## Upgrade rule

Bump a pin in its manifest in a PR of its own; check the vault stack note and official docs before using post-2025 APIs.
