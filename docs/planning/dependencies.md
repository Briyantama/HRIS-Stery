# Dependencies

Dependencies are "blocked by" links on GitHub; this page is the map. Source: [PRD 13](../PRD_HRIS.en.md), [BRD 10](../BRD_HRIS.en.md), [FSD 2](../FSD_HRIS.en.md).

## 1. Stage graph

An arrow `A --> B` means B depends on A.

```mermaid
flowchart TD
  S1["S1 stery-kit extraction + platform IAM/ENT"] --> S3["[S3] HRIS alignment"]
  S2["S2 POS alignment"] --> S3
  S3 --> S4["[S4] suite-mode adapters"]
  S1 --> S4
  S4 --> S5["S5 cross-product integrations"]
```

## 2. Task graph (inside `[S3]`)

```mermaid
flowchart LR
  S3_8["S3.8 one Go module"] --> S3_9["S3.9 remove Laravel"]
  S3_10["S3.10 goose migrations"] --> S3_1["S3.1 up-down-up gate"]
  S3_8 --> S3_2["S3.2 real login"]
  S3_11["S3.11 session, pgx, objstore"] --> S3_4["S3.4 document presign"]
  S3_5["S3.5 piicrypt"] --> S3_3["S3.3 employee update"]
  S3_6["S3.6 rate limits"] -. needs .-> DF["Dragonfly"]
  S3_8 --> S4_3["S4.3 suite adapters"]
```

Edges are Proposed (derived from FSD 2.7 delta and gate wording, not from the archive, which carries no dependency field). Confirm each when creating the blocked-by link.

## 3. External dependencies

| Dependency | Needed by | Source | Risk |
| --- | --- | --- | --- |
| `stery-kit` sibling checkout (Go module + `@stery/kit`) | Every build, test, CI job (`ci.yml` checks it out) | CLAUDE.md | RISK-HRS-05, 06 |
| Platform (IAM, ENT, BIL) in `stery-suite` | Suite mode, `[S4]` | PRD 13 | RISK-HRS-10 |
| PostgreSQL 18 on host (outside compose) | `make up`, tests (`TEST_DATABASE_URL`) | `docs/deployment/local.md` | |
| Dragonfly, RustFS via `deploy/docker-compose.yml` | tokens, events, documents, rate limits | compose | |
| SMTP provider | Email delivery (S3.15) | PRD 13 | RISK-HRS-14 |
| Legal review (UU PDP, PPh21/BPJS/THR) | PII module, payroll phase | PRD 13 | RISK-HRS-04, 07 |
| Owner decisions: price, segment, hosting, SMTP, LLM | Sales, modules 05, 08 | PRD 13 | RISK-HRS-11, 08, 12 |
| Kubernetes staging + GitHub secrets | `cd-staging.yml` | workflow | RISK-HRS-08 |

## 4. Module coupling (runtime)

| Producer | Event | Consumer |
| --- | --- | --- |
| auth | `hris.identity.user.registered` | employee (creates shell) |
| employee | `hris.workforce.employee.created` | leave (seeds balances) |
| several | domain events | notification, audit |

No module reads another's schema; coupling is exported application handlers and events only.

## Definition of Done

- [ ] New cross-issue dependency expressed as a blocked-by link
- [ ] New external dependency listed here with source and owner
