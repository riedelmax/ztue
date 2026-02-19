# Architecture Overview

## Dependency Rule

Code dependencies flow strictly inward:

```
Infrastructure → Application → Domain
     ↑                              ↑
  (gRPC, SQLite)               (pure Go, no imports)
```

- **Domain** (`internal/domain/`) — pure Go structs, value objects, aggregate roots, and repository interfaces. Zero external dependencies. This is the heart of the application.
- **Application** (`internal/application/`) — use cases / application services. Orchestrates domain objects; depends on domain interfaces only. No knowledge of SQL, gRPC, or HTTP.
- **Infrastructure** (`internal/infrastructure/`) — concrete adapters:
  - `persistence/` — SQLite implementations of repository interfaces.
  - `grpc/` — anti-corruption layer; translates proto ↔ domain; the *only* package that imports generated proto types.
- **Entry point** (`cmd/server/`) — wires everything together with dependency injection; starts the gRPC server.

## Package Map

```
backend/
├── cmd/server/main.go            Wire + boot
├── internal/
│   ├── domain/
│   │   ├── todo/                 Core domain: List, Todo aggregates
│   │   └── identity/             Stub: User aggregate
│   ├── application/todo/         Use cases: CreateList, CreateTodo, etc.
│   ├── infrastructure/
│   │   ├── persistence/          SQLite repositories
│   │   └── grpc/                 gRPC handler (anti-corruption layer)
│   └── db/                       Schema SQL + migration runner
└── proto/ztue/v1/todo.proto      Service contract
```

## Anti-Corruption Layer

The gRPC handler in `infrastructure/grpc` is the *sole* entry point for external requests. It is responsible for:

1. Deserialising proto request messages into domain value objects / primitives.
2. Calling the appropriate application service method.
3. Translating domain aggregates back to proto response messages.

The domain and application layers never see a protobuf type. This means the transport layer can be swapped (e.g. add REST) without touching business logic.

## How a Request Flows

```
gRPC client
    │  proto message
    ▼
infrastructure/grpc/handler.go   ← translate to domain types
    │  domain types / primitives
    ▼
application/todo/service.go      ← orchestrate use-case
    │  domain interfaces
    ▼
domain/todo/                     ← enforce invariants
    │  domain interfaces (implemented by ↓)
    ▼
infrastructure/persistence/      ← SQLite I/O
```
