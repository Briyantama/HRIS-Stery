## Summary

<!-- What and why, 1-2 sentences. -->

## What changed

-

## How verified

<!-- Exact commands and results, CI run link. Screenshots for UI changes. -->

## Required checks

Defined in `.github/workflows/ci.yml` (runs on every push and PR). Must be green before merge ([workflow](../docs/engineering/github-workflow.md)):

- [ ] `image` (docker build of `apps/api/Dockerfile`)
- [ ] `go` (`scripts/check.sh` stage `go`: gofmt, go vet, golangci-lint, `go test -race ./... -cover`)
- [ ] `web` (`scripts/check.sh` stage `web`: `npm run check`, `npm run test:unit`)

`.github/workflows/cd-staging.yml` (build, push, migrate, roll out, smoke test) is not a PR check.

## Definition of Done

- [ ] Reviewed PR referencing the issue
- [ ] Tests added or updated; CI green
- [ ] FR ids in the commit body; acceptance criteria met with the named proof
- [ ] No secrets, tokens or PII in code, logs, fixtures
- [ ] Migration has Up and Down; no applied migration edited
- [ ] Tenant and actor come from `authn.FromContext`; tenant tables keep RLS
- [ ] `ponytail:` comment on deliberate ceilings
- [ ] FSD/ADR updated if behavior, contract or schema changed

Closes #
