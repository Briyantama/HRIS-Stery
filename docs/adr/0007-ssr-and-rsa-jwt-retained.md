# ADR-0007: SSR Web and RSA JWT Retained; Opaque Session and Static SPA Dropped

**Status:** Accepted
**Date:** 2026-12-09
**Deciders:** Owner (decision of 2026-12-09, Stery Suite S3 plan, wave 2)
**Supersedes:** the opaque-session and static-SPA targets of intent `261108-stack-align-sela` (D3, D9 for HRIS); amends ADR-0005

---

## Context

The suite plan (S3.11) set two targets for HRIS: an opaque server-side session (HttpOnly cookie, hash in Dragonfly, no JWT) and a static SPA (`ssr=false`, `adapter-static`). ADR-0005 built the single Go module on the SELA stack but kept RS256 JWT and the SvelteKit server proxy, and listed both targets as "still to do".

The implementation that exists works and is tested: `authn.Authenticate` verifies RS256 access tokens locally with the public key (no round trip), refresh tokens and the revocation list live in Dragonfly with rotation, and the SvelteKit app (`adapter-auto`) holds the access token in an HttpOnly cookie (`hris_session`) behind the `api/[...path]` proxy, so no token reaches browser storage. A static SPA cannot host that proxy or the server-side login action.

## Decision

**Keep SvelteKit SSR (`adapter-auto`, server routes, `api/[...path]` proxy) and keep RS256 JWT with Redis-backed refresh tokens. Drop the opaque session and the static SPA for HRIS.**

- Access token: RS256 JWT, verified in the API; claims `sub`, `tid`, `roles[]`, `exp`, `iat`.
- Refresh token and revocation list: Dragonfly.
- Browser: HttpOnly Secure cookie set by the SvelteKit server; no token in browser storage.
- No rewrite of auth. FR-HRS-SEC.4 is met by the properties above, not by an opaque session.

## Consequences

### Positive
- No auth rewrite and no new session store; the tested login, refresh and revoke paths stay.
- Local token verification keeps the API independent of Dragonfly for ordinary requests.

### Negative
- HRIS differs from the other Stery products on sessions (suite decisions D3, D10); cross-product single sign-on is out of scope for HRIS.
- A stolen access token stays valid until it expires (`JWT_EXPIRATION_HOURS`); instant revocation covers refresh tokens only.
- The web needs a Node server in production, not static hosting.

### Neutral
- Moving to opaque sessions later stays possible: it is confined to `authn`, the auth service and the SvelteKit proxy; a new ADR would supersede this one.

---

## Compliance

- No `adapter-static` or `ssr=false` at the root layout of `apps/web`.
- No access or refresh token in `localStorage`, `sessionStorage` or a cookie readable by scripts.
