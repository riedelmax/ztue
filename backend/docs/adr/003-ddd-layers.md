# ADR 003 — DDD Layered Architecture

**Date:** 2026-02-19
**Status:** Accepted

## Context

We are designing the Go backend for ztue. We need to decide how to structure the codebase to support iterative feature development and future complexity (multi-user, calendar, notifications, watches).

## Decision

Use **Domain-Driven Design (DDD)** with explicit layers: Domain, Application, Infrastructure.

## Rationale

| Concern | DDD Layers |
|---------|------------|
| Testability | Domain and application layers have no external dependencies — unit-testable with zero mocks for infra |
| Changeability | Transport layer (gRPC today, REST tomorrow) can be swapped without touching business logic |
| Onboarding | Clear naming conventions and layer responsibilities make the codebase navigable |
| Future contexts | Adding `calendar` or `notification` bounded contexts follows the established pattern |
| Anti-corruption | The gRPC handler is the sole entry point; proto types never leak into the domain |

## Layers

```
Domain      — pure business logic, no external imports
    ↑
Application — use cases, orchestrates domain, no transport knowledge
    ↑
Infrastructure — concrete adapters (SQLite, gRPC)
    ↑
Entry point — wires DI graph, starts server
```

Dependency arrows point inward only. Inner layers define interfaces; outer layers implement them.

## Trade-offs

- **Boilerplate**: More files and interfaces than a flat "service + handler" structure. Justified because the app will grow significantly.
- **Learning curve**: Developers unfamiliar with DDD need to understand aggregate roots and repository interfaces. Mitigated by documentation in `backend/docs/`.
- **Over-engineering risk for v1**: Acknowledged. The layer boundaries are lightweight in v1 (no cross-context events, no sagas). They add minimal code but provide a solid foundation for growth.

## Alternatives Considered

- **Flat handlers**: `handler.go` directly queries the DB. Simple to start, becomes a mess at scale. Rejected.
- **Hexagonal (ports & adapters)**: Equivalent principles, different naming. We use DDD naming because it maps well to future multi-context expansion.
- **CQRS + Event Sourcing**: Too complex for v1. Can be layered in later if the read/write load profile demands it.
