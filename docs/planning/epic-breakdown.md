# Epic Breakdown

Work lives only in GitHub Issues + Project #1 "Stery Suite"; this file defines hierarchy and the map. No status. Rules, labels, DoD: [github-workflow.md](../engineering/github-workflow.md). Task list source: the frozen archive `docs/tracking/tracker.json` in the suite repo (`product == "HRS"`), migrated by suite scripts `scripts/tracker_to_issues.py` and `scripts/split_issues_per_repo.py`. Only tasks that exist there are listed. IDs are never reused or renumbered.

## Hierarchy

```mermaid
flowchart TD
  SE["Suite stage epic (stery-suite-saas) S3 / S4"] --> E["Epic [S3] HRIS alignment"]
  SE --> E4["Epic [S4] suite-mode adapters (HRIS part)"]
  E --> ST["Story [S3-HRS-01] AUTH ... [S3-HRS-SEC]"]
  ST --> T["Task [S3.8]"]
  E4 --> T4["Task [S4.3]"]
```

| Level | ID | Issue type | Labels |
| --- | --- | --- | --- |
| Epic | `S3`, `S4` | `Feature` | `type:epic`, `stage:S3`, `product:HRS` |
| Story | `S3-HRS-<module>` | `Feature` | `type:story`, `stage:S3`, `product:HRS` |
| Task | `S3.<n>`, `S4.<n>` | `Task` | `type:task`, `stage:<id>`, `product:HRS` |

## Epics

| ID | Title | Suite parent | FSD / PRD release |
| --- | --- | --- | --- |
| `[S3]` | HRIS alignment | S3 in `stery-suite-saas` | PRD 11 R1 stabilisation, R2 stack alignment |
| `[S4]` | Suite-mode adapters (HRIS part) | S4 in `stery-suite-saas` | PRD 11 R3 |

## Modules (stories under `[S3]`)

| Story | FSD | Module | Tasks (primary) | State |
| --- | --- | --- | --- | --- |
| `S3-HRS-01` | 4.01 | AUTH | S3.2, S3.8, S3.9, S3.13 | active |
| `S3-HRS-02` | 4.02 | EMP | S3.3, S3.5 | active |
| `S3-HRS-03` | 4.03 | ATT | none primary (FR-HRS-03.1 is secondary to S3.10) | active |
| `S3-HRS-04` | 4.04 | LEV | S3.17 | active |
| `S3-HRS-05` | 4.05 | NTF | S3.15, S3.16 | active |
| `S3-HRS-06` | 4.06 | AUD | S3.18 | active |
| `S3-HRS-07` | 4.07 | DOC | S3.4, S3.14 | active |
| `S3-HRS-08` | 4.08 | AI | S3.12 (FR-HRS-08.1) | active |
| `S3-HRS-09` | 4.09 | PAY | none | deferred (ADR-0004) |
| `S3-HRS-10` | 4.10 | TAX | none | deferred (ADR-0004) |
| `S3-HRS-11` | 4.11 | REC | none | deferred (ADR-0004) |
| `S3-HRS-12` | 4.12 | PRF | none | deferred (ADR-0004) |
| `S3-HRS-SEC` | 4.SEC | Cross-module security | S3.1, S3.6, S3.7, S3.10, S3.11, S3.19 | active |

"State" here is scope (active or deferred), not work status. Primary module is the first FR of the task in the archive.

## Task list

| Task | Title | FRs | Story |
| --- | --- | --- | --- |
| `[S3.1]` | Gate 1: migrations up->down->up on fresh DB in CI | FR-HRS-SEC.2 | SEC |
| `[S3.2]` | Gate 2: real login through the API | FR-HRS-01.2, 01.3 | 01 |
| `[S3.3]` | Gate 3: employee update and org chart | FR-HRS-02.3, 02.7 | 02 |
| `[S3.4]` | Gate 4: document presign and rollback with tests | FR-HRS-07.1, 07.3, 07.6 | 07 |
| `[S3.5]` | Gate 5: NIK/NPWP/birth_date encrypted with kit/piicrypt | FR-HRS-02.8, SEC.3 | 02 |
| `[S3.6]` | Gate 6: rate limits enforced | FR-HRS-SEC.6, 01.5 | SEC |
| `[S3.7]` | Gate 7: secrets and binaries removed | FR-HRS-SEC.7 | SEC |
| `[S3.8]` | One Go module, REST /api/v1 | FR-HRS-01.2, SEC.5 | 01 |
| `[S3.9]` | Remove Laravel gateway and legacy services | FR-HRS-01.2 | 01 |
| `[S3.10]` | Migrations fixed and moved to goose | FR-HRS-SEC.1, 03.1 | SEC |
| `[S3.11]` | pgx, RustFS-compatible objstore (opaque session and static SPA dropped, ADR-0007) | FR-HRS-SEC.4, 07.1 | SEC |
| `[S3.12]` | Defer payroll, tax, recruitment, performance (ADR-0004) | FR-HRS-08.1 | 08 |
| `[S3.13]` | Fix refresh-token rotation race | FR-HRS-01.4 | 01 |
| `[S3.14]` | Fix document authorization | FR-HRS-07.3, 07.4, 07.7 | 07 |
| `[S3.15]` | SMTP StartTLS and email delivery | FR-HRS-05.2, 05.5 | 05 |
| `[S3.16]` | Fix notification channel config wipe | FR-HRS-05.5 | 05 |
| `[S3.17]` | Fix leave lost update, self-approval, overlap | FR-HRS-04.3, 04.4, 04.5 | 04 |
| `[S3.18]` | Audit table RLS | FR-HRS-06.7 | 06 |
| `[S3.19]` | Remove hardcoded password from init-postgres | FR-HRS-SEC.7 | SEC |
| `[S4.3]` | HRIS suite-mode adapters and tenants.org_id link | FR-SUI-08.1, 08.3, 02.6, 02.9 | `[S4]` epic (no FSD module) |

## Adding work

Follow [github-workflow.md section 5](../engineering/github-workflow.md#5-adding-new-work): search all states, next free ID, labels, type, parent, blocked-by, body sections in order.

## Proposed

- Story ids `S3-HRS-<code>` are created lazily, when the first task under a module needs a parent; the archive carries no story level.
- Tasks S3.12 and S3.5 have FRs in two modules; keep one primary parent, link the other FR in Requirements.
