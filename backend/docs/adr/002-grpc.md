# ADR 002 — gRPC over REST

**Date:** 2026-02-19
**Status:** Accepted

## Context

We need an API contract between the Flutter mobile app and the Go backend.

## Decision

Use **gRPC** with proto3 as the API contract.

## Rationale

| Concern | gRPC |
|---------|------|
| Type safety | Proto schema is the single source of truth; client and server stubs are generated |
| Mobile efficiency | Binary protobuf encoding is smaller and faster than JSON over a mobile data connection |
| Code generation | `buf generate` produces Dart client stubs and Go server stubs from a single `.proto` file — no hand-written API clients |
| Breaking changes | `buf breaking` detects backwards-incompatible proto changes in CI |
| Streaming | gRPC supports server-streaming RPCs for future real-time features (e.g. push notifications) |

## Trade-offs

- **Browser clients**: gRPC-Web is required for browser access. Acceptable — ztue is a mobile-first app.
- **Debugging**: Binary protocol is harder to inspect than JSON. Mitigated by enabling gRPC reflection in development (registered in `main.go`).
- **Tooling**: Requires `buf` and `protoc` in the dev environment. Managed via devbox.

## Alternatives Considered

- **REST + JSON**: Simpler tooling, universal browser support. Rejected because hand-written clients are error-prone and JSON is verbose for mobile.
- **GraphQL**: Flexible queries, good for data-heavy UIs. Rejected because todo data is simple and structured; GraphQL complexity is unjustified.
- **tRPC**: TypeScript-only. Not applicable given Go backend and Dart client.
