# HRIS-Stery documentation

Multi-tenant HRIS SaaS for the Indonesian market: one Go API (`apps/api`) plus a SvelteKit web app, on the shared `stery-kit`. Work status lives only in GitHub Issues + Project #1 "Stery Suite" (https://github.com/users/Briyantama/projects/1); docs carry none. See [github-workflow.md](engineering/github-workflow.md).

Root context: [PRODUCT.md](../PRODUCT.md), [DESIGN.md](../DESIGN.md), [CLAUDE.md](../CLAUDE.md).

## Reading order

1. [PRD](PRD_HRIS.en.md), then [BRD](BRD_HRIS.en.md): why, who, scope.
2. [FSD](FSD_HRIS.en.md): technical reference (the suite's `scripts/build_tracker.py` parses this file; do not rename or move).
3. [System architecture](architecture/system-architecture.md), [tech stack](architecture/tech-stack.md), [ADR index](architecture/adr/README.md).
4. [Coding standards](engineering/coding-standards.md), [GitHub workflow](engineering/github-workflow.md), rest of `engineering/`.
5. [Epic breakdown](planning/epic-breakdown.md), [roadmap](planning/implementation-roadmap.md), [dependencies](planning/dependencies.md), [risk register](planning/risk-register.md).

## Index

### Product and specification (existing, in place)

| Doc | Purpose |
| --- | --- |
| [BRD_HRIS.en.md](BRD_HRIS.en.md) / [id](BRD_HRIS.id.md) | Business requirements, risks `RISK-HRS-*` |
| [PRD_HRIS.en.md](PRD_HRIS.en.md) / [id](PRD_HRIS.id.md) | Product requirements, personas, modes, release roadmap |
| [FSD_HRIS.en.md](FSD_HRIS.en.md) / [id](FSD_HRIS.id.md) | Functional/technical spec, FRs, API map, status matrix |
| [design-audit-2026-11-11.md](design-audit-2026-11-11.md), [rerun](design-audit-2026-11-11-rerun.md) | Web design audit |
| [PHASE5_SUMMARY.md](PHASE5_SUMMARY.md), [ARCHITECTURE_REVIEW](PHASE5_ARCHITECTURE_REVIEW.md), [DEEP_CODE_REVIEW](PHASE5_DEEP_CODE_REVIEW.md) | June 2026 reviews, marked superseded; history only |

### Architecture

| Doc | Purpose |
| --- | --- |
| [architecture/system-architecture.md](architecture/system-architecture.md) | Context, modules, flows, deployment map |
| [architecture/tech-stack.md](architecture/tech-stack.md) | Pinned versions, superseded tech |
| [architecture/adr/README.md](architecture/adr/README.md) | Index of [adr/](adr/) 0001-0006 (0001 and 0003 superseded) |

### Engineering

| Doc | Purpose |
| --- | --- |
| [engineering/github-workflow.md](engineering/github-workflow.md) | Tracker model, IDs, labels, DoD, branches/commits/PRs |
| [engineering/coding-standards.md](engineering/coding-standards.md) | Go and web conventions, layers, review checklist |
| [engineering/testing-strategy.md](engineering/testing-strategy.md) | Test levels, gates, CI mapping |
| [engineering/security-standards.md](engineering/security-standards.md) | Tenant isolation, authN/Z, data, secrets |
| [engineering/api-standards.md](engineering/api-standards.md) | Routes, envelope, status codes, events |
| [engineering/database-standards.md](engineering/database-standards.md) | goose, ranges, RLS, access code |
| [engineering/design-patterns.md](engineering/design-patterns.md) | Patterns in use and to avoid |
| [engineering/scalability-and-maintainability.md](engineering/scalability-and-maintainability.md) | Scaling model, reliability, maintainability |

### Planning

| Doc | Purpose |
| --- | --- |
| [planning/epic-breakdown.md](planning/epic-breakdown.md) | Epics, FSD-module stories, task ids |
| [planning/implementation-roadmap.md](planning/implementation-roadmap.md) | Stages R0-R5 and gates |
| [planning/dependencies.md](planning/dependencies.md) | Stage/task graph, external dependencies |
| [planning/risk-register.md](planning/risk-register.md) | BRD risks mapped to tasks |

### Operations and process (existing, in place)

| Doc | Purpose |
| --- | --- |
| [MAKEFILE.md](MAKEFILE.md) | `make up/down/status/build/check` |
| [deployment/local.md](deployment/local.md), [deployment/production.md](deployment/production.md) | Local and production deploy |
| [aidlc/README.md](aidlc/README.md) | AI-DLC artifacts for intent `261108-stack-align-sela` |
| `../.github/` | [PR template](../.github/pull_request_template.md), [epic](../.github/ISSUE_TEMPLATE/epic.md), [story](../.github/ISSUE_TEMPLATE/story.md), [task](../.github/ISSUE_TEMPLATE/task.md), workflows `ci.yml`, `cd-staging.yml` |

## Not produced

| Doc | Reason |
| --- | --- |
| `planning/traceability.md` | Generated later |
| `design/` (design system, UI guidelines) | Repo already has [DESIGN.md](../DESIGN.md) and [PRODUCT.md](../PRODUCT.md) |
| `product/` | PRD/BRD/FSD already exist and are kept in place |
| `engineering/performance-*`, `observability-*` | No separate repo surface; covered in scalability and security docs |
