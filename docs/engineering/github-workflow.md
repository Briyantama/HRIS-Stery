# GitHub Workflow

GitHub Issues in this repo plus user Project #1 "Stery Suite" (https://github.com/users/Briyantama/projects/1, shared by five suite repos) are the only work tracker. Docs carry no work status. Epic map: [epic-breakdown.md](../planning/epic-breakdown.md).

Cross-repo stage epics S0-S5 live in `Briyantama/stery-suite-saas`; this repo's epics are sub-issues of those (cross-repo rollup). `docs/tracking/tracker.json` in the suite repo is a frozen migration archive; provenance: suite scripts `scripts/tracker_to_issues.py` and `scripts/split_issues_per_repo.py`.

## 1. Hierarchy and IDs

```mermaid
flowchart TD
  SE["Suite stage epic (stery-suite-saas) S3"] --> E["Epic  [S3] HRIS alignment"] --> S["Story  [S3-HRS-01]"] --> T["Task  [S3.8]"]
```

| Level | ID | Meaning |
| --- | --- | --- |
| Epic | `S3`, `S4` | Suite stage; S4 here = suite-mode adapters part only |
| Story | `S3-HRS-01` | One FSD module, code from [FSD 4](../FSD_HRIS.en.md): 01 AUTH, 02 EMP, 03 ATT, 04 LEV, 05 NTF, 06 AUD, 07 DOC, 08 AI, 09 PAY / 10 TAX / 11 REC / 12 PRF (deferred, ADR-0004), `SEC` cross-module security |
| Task | `S3.8` | Keeps the tracker id; one PR |

- Hierarchy uses native sub-issues. IDs are never reused or renumbered.
- Dependencies are "blocked by" links, not prose.

## 2. Titles, types, labels

Title `[ID] Title`, e.g. `[S3.8] One Go module, REST /api/v1`.

| Level | Issue type | Labels |
| --- | --- | --- |
| Epic, Story | `Feature` | `type:epic` / `type:story`, `stage:<id>`, `product:HRS` |
| Task | `Task` | `type:task`, `stage:<id>`, `product:HRS` |
| Bug | `Bug` | `stage:<id>`, `product:HRS`, linked to the affected story |

Progress labels: `status:in-progress`, `status:pending-verification`.

## 3. Project `Status`

| Value | Meaning |
| --- | --- |
| Todo | Not started |
| In Progress | Branch or draft PR exists (`status:in-progress`) |
| Pending Verification | Implemented, a stated check is still open; issue stays open (`status:pending-verification`) |
| Done | Issue closed (via `Closes #N`); Definition of Done met |

A task is Completed only with its GREEN commit hash or `n/a (reason)` in the issue.

## Definition of Done

### Epic

- [ ] All child stories Done
- [ ] Every FR owned by the epic is covered by a merged story ([epic-breakdown.md](../planning/epic-breakdown.md))
- [ ] Stage gate from [implementation-roadmap.md](../planning/implementation-roadmap.md) demonstrated, evidence linked
- [ ] [FSD](../FSD_HRIS.en.md) status/evidence rows and ADRs updated for what changed

### Story

- [ ] All child tasks Done
- [ ] Each FR acceptance verified by the proof it names (test, migration run, e2e spec)
- [ ] Cross-tenant test exists for the module (FR-HRS-SEC.2)
- [ ] Follow-ups filed as new issues, not TODOs in code

### Task

- [ ] Merged via reviewed PR with `Closes #N`
- [ ] Tests added or updated ([testing-strategy.md](testing-strategy.md)); targeted checks green locally, all CI jobs in [ci.yml](../../.github/workflows/ci.yml) green
- [ ] `gofmt`, `go vet`, `golangci-lint`, `npm run check` clean ([coding-standards.md](coding-standards.md))
- [ ] No secrets, tokens or PII in code, logs, fixtures ([security-standards.md](security-standards.md))
- [ ] Migration has Up and Down; no applied migration edited ([database-standards.md](database-standards.md))
- [ ] Deliberate ceilings carry a `ponytail:` comment
- [ ] FSD/ADR updated if behavior, contract or schema changed; architectural change has an ADR

## 4. Branches, commits, PRs

- Branch `<type>/<issue>-<slug>`, e.g. `fix/13-refresh-race`. Types: `feat fix docs refactor test chore perf build ci`.
- [Conventional Commits](https://www.conventionalcommits.org/), imperative subject, FR ids in the body (`FR-HRS-01.4`). Breaking: `!` + `BREAKING CHANGE:`.
- One task = one PR, body `Closes #N` ([template](../../.github/pull_request_template.md)).
- Default branch `master`. `cd-staging.yml` deploys on push to `main` (see [Proposed](#proposed)).

## 5. Adding new work

1. Search all issue states: `is:issue "[S3" in:title` (or the topic).
2. Find the owning story in [epic-breakdown.md](../planning/epic-breakdown.md); add a task there.
3. Next free ID: highest `S<stage>.<n>` for that stage + 1 (check the suite repo too). Never reuse a closed ID.
4. Create with title `[ID] Title`, type, labels, parent sub-issue, blocked-by links, Project #1 `Status=Todo`.
5. Body sections in order: Summary, Scope, Expected outcome, Requirements, Acceptance criteria, Definition of Done, Dependencies ([task template](../../.github/ISSUE_TEMPLATE/task.md)).
6. Requirement changes: edit [FSD](../FSD_HRIS.en.md) / [PRD](../PRD_HRIS.en.md) first, then the issue.

## Proposed

- `cd-staging.yml` triggers on `main` but branches are `master`/`development`: align trigger or branch before relying on staging deploys.
