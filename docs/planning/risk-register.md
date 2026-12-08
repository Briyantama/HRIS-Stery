# Risk Register

Risks are the BRD HRIS risks (`RISK-HRS-*`, [BRD 10](../BRD_HRIS.en.md)); ids are kept verbatim. No status here: resolution is recorded in GitHub issues and ADRs ([adr/README.md](../architecture/adr/README.md)). Likelihood/impact ratings are not in the BRD and are omitted rather than invented. Several risks describe the pre-ADR-0005 layout; "Mitigation" states the plan from the BRD, and whether it is done is tracked in issues and FSD 11.

## Risks

| ID | Risk | Impact | Mitigation (BRD) | Tasks |
| --- | --- | --- | --- | --- |
| RISK-HRS-01 | Status docs claim 100% / production ready without proof | Wrong schedule and sales decisions | Report status only with code evidence; FSD 11.3 records contradictions | none (process) |
| RISK-HRS-02 | Migrations fail from an empty DB | Cannot install or onboard | Gate: all migrations up-down-up in CI on a fresh DB | S3.1, S3.10 |
| RISK-HRS-03 | No authN/authZ in services; tenant/actor trusted from body | Cross-tenant leak, forged approvals | Deny-by-default, tenant from session not body | S3.2, S3.8 |
| RISK-HRS-04 | NIK, NPWP, birth date plain text; no UU PDP policy | Legal sanctions, trust loss | `kit/piicrypt`, classification, retention, subject rights | S3.5 |
| RISK-HRS-05 | Large rewrite scope during alignment | Schedule slip, RLS regression | Keep domain/application, rewrite infrastructure only; cross-tenant tests | S3.8-S3.11 |
| RISK-HRS-06 | Small team, parallel streams exceed capacity | Queues, quality drops | One alignment at a time (D12), HRIS after POS | roadmap |
| RISK-HRS-07 | Payroll/tax logic released in haste | Regulatory violation for tenants | ADR-0004 merge prohibition, legal review, 501 routes | S3.12 |
| RISK-HRS-08 | No working deploy target | Cannot release | SELA pattern (Caddy + compose); hosting decision | cd-staging |
| RISK-HRS-09 | Events carried empty payloads, consumers mismatched | Onboarding/notification chain broken | Versioned payload contract + publisher/consumer contract tests | S3.17 (leave events), FSD 2.5 |
| RISK-HRS-10 | Suite mode makes the platform a single point of failure | All HRS logins disrupted | 30 s Introspect cache, 24 h entitlement snapshot, standalone unaffected | S4.3 |
| RISK-HRS-11 | Prices, tiers, billing undefined | Cannot be sold | Q-HRS-02 decided before S4 | none |
| RISK-HRS-12 | AI module sends PII to a third-party LLM without policy | Leak, UU PDP violation | Module 08 untouched before Q-HRS-09; per-tenant cost limits | none |
| RISK-HRS-13 | Dev credentials and default passwords in tracked files | Misuse if carried to real envs | Rotation, history cleanup, fail-fast config | S3.7, S3.19 |
| RISK-HRS-14 | Notifications never sent (email adapter unwired) | Approvals delayed | FR-HRS-05.2 implemented and tested; queue + retry | S3.15, S3.16 |

## Open questions (owner decisions, `tbd`)

| ID | Topic |
| --- | --- |
| Q-HRS-02 | Prices, tiers, `hrs.employees.max` |
| Q-HRS-04 | Retention per data class |
| Q-HRS-07, Q-HRS-15 | Availability, latency, RPO/RTO, KPI targets |
| Q-HRS-08 | OpenTelemetry/Prometheus |
| Q-HRS-09 | LLM PII policy |
| Q-HRS-11 | Entitlement snapshot tolerance |
| Q-HRS-12 | Hosting target |

## Proposed risks (not in BRD)

| Risk | Mitigation |
| --- | --- |
| CD workflow triggers on `main`, repo uses `master`/`development` | Align trigger before relying on staging |
| Build needs the sibling `stery-kit` checkout; kit change breaks this repo unseen | Keep CI checkout of kit; pin or tag kit when it stabilises |
| Compose images use `latest` (Dragonfly, RustFS) | Pin tags |

## Definition of Done (risk)

- [ ] Mitigation exists as a task or ADR; risk linked from it
- [ ] Mitigation proof named (test, CI job, document)
