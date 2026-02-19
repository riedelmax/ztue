# ADR 001 — SQLite for v1 Persistence

**Date:** 2026-02-19
**Status:** Accepted

## Context

We need a persistence layer for a single-user todo app. The initial deployment target is a single container running on a VPS or developer machine.

## Decision

Use **SQLite** via `modernc.org/sqlite` (a pure-Go, CGO-free port).

## Rationale

| Concern | SQLite |
|---------|--------|
| Operational complexity | Zero — no separate database process |
| Deployment | A single file; trivially backed up, copied, or mounted as a Docker volume |
| Performance | Sufficient for a single-user app with thousands of todos |
| CGO | Avoided via `modernc.org/sqlite`; cross-compilation to Linux/ARM is frictionless |
| Go ecosystem | `database/sql` interface; same repository code works if we migrate to Postgres later |

## Trade-offs

- **Concurrency**: SQLite serialises all writes. Acceptable for single-user v1; would need migration to Postgres for multi-user at scale.
- **Features**: No built-in full-text search extensions available on all platforms without CGO. Full-text search would need a separate solution if added later.
- **Migration**: Moving to Postgres requires only changing the driver and connection string — the `database/sql`-based repository code is unchanged.

## Alternatives Considered

- **Postgres**: Better concurrency, richer feature set. Rejected for v1 because it requires running a separate process, complicating local dev and deployment.
- **MySQL/MariaDB**: Same trade-off as Postgres.
- **bbolt / BadgerDB**: KV stores require reimplementing query logic in Go. More work for no benefit at this scale.
