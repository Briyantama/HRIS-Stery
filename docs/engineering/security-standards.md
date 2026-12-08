# Security Standards

Sources: CLAUDE.md invariants, [FSD 4.SEC and 8](../FSD_HRIS.en.md), ADR-0002, `.env.example`. Target requirement ids are FR-HRS-SEC.*; whether each is built is tracked in the FSD status matrix and GitHub, not here.

## 1. Tenant isolation (ADR-0002, FR-HRS-SEC.1/2)

| Rule | Source |
| --- | --- |
| RLS on every `tenant_id` table; app role `hris_app` has no BYPASSRLS, `hris_admin` does | CLAUDE.md |
| Every tenant repository call wraps in `pgtenant.WithTenantTx` (`set_config('app.tenant_id', ..., true)` in the tx) | CLAUDE.md |
| Non-tenant tables (`auth.permissions`, `auth.tenants`) skip it | CLAUDE.md |
| Target: RLS `ENABLE`+`FORCE`, policy with `USING` and `WITH CHECK` | FSD FR-HRS-SEC.1 |
| Cross-tenant 404, not 403 | CLAUDE.md status codes |

## 2. AuthN / AuthZ

| Rule | Source |
| --- | --- |
| JWT RS256, claims `sub`, `tid`, `roles[]`, `exp`, `iat`, verified locally with the public key | CLAUDE.md |
| Every route public on purpose (`POST /api/v1/auth/login\|refresh\|register`, `GET /healthz`) or wrapped by `authn.Authenticate`; roles `hr_admin`, `manager`, `employee` via `authn.WithRole` | CLAUDE.md |
| Tenant, actor, employee-self ids only from `authn.FromContext` | CLAUDE.md |
| Refresh tokens and revocation list in Dragonfly; web keeps access token in HttpOnly cookie `hris_session` behind the SvelteKit `/api` proxy, never in browser storage | FSD 2.1 as-built |
| Target (not built unless FSD says so): opaque session, deny-by-default per-route permission (FR-HRS-SEC.4/5) | FSD |
| `GetPermissions` stays one query | CLAUDE.md |

## 3. Data

| Rule | Source |
| --- | --- |
| NIK, NPWP, birth date encrypted with `kit/piicrypt` (AES-256-GCM, blind index) | FR-HRS-SEC.3 |
| `audit` insert-only (no UPDATE, DELETE, TRUNCATE) | CLAUDE.md |
| Documents: presigned URLs only via `objstore.Store` | FSD 2.1 row 8 |
| Never log tokens, passwords, PII | CLAUDE.md, FR-HRS-SEC.10 |
| Errors: fixed sentences; 500 `internal error`, never `err.Error()` | CLAUDE.md |

## 4. Secrets and config

- Secrets only in `.env` (gitignored); `.env.example` lists keys without values; config fails fast (`internal/config.Load(getenv)`, secrets redacted in `String()`). No secret defaults in code or tracked files (FR-HRS-SEC.7).
- CI uses throwaway credentials written to `.env` inside the job (`ci.yml`). Staging uses GitHub secrets (`cd-staging.yml`).
- Rotate anything ever committed.

## 5. Dependencies

New dependency: justify in the PR. Prefer stdlib and `stery-kit`. Do not add zap, OTel, gRPC, NATS (superseded). Legacy PHP/Laravel: removed; do not reintroduce.

## 6. Privacy (UU PDP)

Classification, retention (`tbd`, Q-HRS-04) and data-subject rights: [FSD 8](../FSD_HRIS.en.md), FR-HRS-SEC.8/11.

## 7. Proposed

- Secret scanner in CI (NFR-HRS-13 says "secret scanner in CI"; `ci.yml` has none; suite uses ggshield per root commit history).
- Rate limits: thresholds `tbd` (FR-HRS-SEC.6); `ratelimit` kit package exists.
- Web headers (CSP, HSTS, `X-Content-Type-Options`, `Referrer-Policy`) per FR-HRS-SEC.9.

## Definition of Done

- [ ] Route authenticated (or public on purpose) with role check
- [ ] Tenant from context; repo inside `WithTenantTx`; cross-tenant test
- [ ] No secret/PII in diff, logs, fixtures
- [ ] Error responses leak nothing

Related: [api-standards.md](api-standards.md), [database-standards.md](database-standards.md).
