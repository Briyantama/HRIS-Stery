# Architecture Decision Records

Existing files live in [`../../adr/`](../../adr/); they are not moved, renumbered or rewritten. This is the index. No architectural change without an ADR; a superseded ADR is kept with its status line.

## Index

| # | Title | Status | Relation |
| --- | --- | --- | --- |
| [0001](../../adr/0001-grpc-gateway-over-grpc-php.md) | grpc-gateway instead of gRPC-PHP for Laravel-to-service | Superseded by 0005 (2026-11-08) | |
| [0002](../../adr/0002-postgres-rls-for-tenant-isolation.md) | PostgreSQL RLS for tenant isolation | Accepted | Amended 2026-11-08 (CLAUDE.md `system.md`) |
| [0003](../../adr/0003-nats-jetstream-event-backbone.md) | NATS JetStream as event backbone | Superseded by 0006 (2026-11-08) | Envelope and naming carried over |
| [0004](../../adr/0004-defer-payroll-to-phase2.md) | Defer payroll, tax, recruitment, performance to Phase 2 | Accepted | |
| [0005](../../adr/0005-single-module-go-api-on-sela-stack.md) | Single-module Go API on the SELA stack | Accepted | Supersedes 0001 |
| [0006](../../adr/0006-dragonfly-streams-replace-nats-jetstream.md) | Dragonfly Streams replace NATS JetStream | Accepted | Supersedes 0003 |

```mermaid
flowchart LR
  A1["0001 grpc-gateway"] -. superseded by .-> A5["0005 single-module Go API"]
  A3["0003 NATS JetStream"] -. superseded by .-> A6["0006 Dragonfly streams"]
  A2["0002 RLS"] --- A5
  A4["0004 defer Phase 2"] --- A5
```

## Rules

- Next number is 0007; never reuse or renumber.
- Format of existing ADRs: Status, Date, Deciders, Supersedes, Context, Decision, Consequences, Alternatives.
- To change a decision: new ADR with `Supersedes`, add a `Superseded by` line to the old one, update this table, update [CLAUDE.md](../../../CLAUDE.md) ADR list.
- Decision ids from the suite (D1-D15, D-HRS-*) are referenced from ADRs and the [FSD](../../FSD_HRIS.en.md); they are not ADR numbers.
- AI-DLC decisions for the stack alignment: [aidlc/intents/261108-stack-align-sela/02-decisions.md](../../aidlc/intents/261108-stack-align-sela/02-decisions.md).

## Proposed

- A decision needed but not yet written as an ADR: outbox vs stream-after-commit for suite mode (FSD STACK-SPEC row 10 vs ADR-0006).
