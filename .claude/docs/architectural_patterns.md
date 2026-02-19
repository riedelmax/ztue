# Architectural Patterns

## Dependency Rule

Dependencies flow strictly inward. Inner layers define interfaces; outer layers implement them.

```
infrastructure/grpc  →  application/todo  →  domain/todo
infrastructure/persistence  ───────────────────────▲
cmd/server (wires all)
```

No layer may import from a layer further out. The domain has zero external imports.

## Dependency Injection at the Entry Point

All wiring happens in `cmd/server/main.go:35-38`. Concrete types are constructed once and injected downward as interfaces. There is no service locator or global state.

Pattern: `NewSQLiteXxxRepository(db)` → `NewService(listRepo, todoRepo)` → `NewHandler(svc)`.

## Repository Pattern

Interfaces are defined in the domain (`domain/todo/repository.go:6-20`), implemented in infrastructure (`infrastructure/persistence/`). The application service holds only the interface type — it has no knowledge of SQL.

Every repo method takes `(ctx context.Context, ...)` as its first argument and always includes `userID` in queries, enforcing data isolation at the persistence layer.

## Aggregate Behaviour via Value Returns

Domain methods return a modified copy rather than mutating in place. Example: `todo.Complete()` (`domain/todo/todo.go:60-67`) and `todo.Reschedule()` return `Todo`, not `error`. This makes domain logic pure and trivially testable without mocks.

Constructor functions (`NewList`, `NewTodo`) take pre-generated UUIDs from the application layer (`application/todo/service.go:38,68`) — the domain never generates IDs itself.

## Value Objects

Value objects (`ListName`, `TodoTitle`, `DueDate`) are unexported-field structs constructed via `NewXxx(...)` functions that validate on creation. They are used as field types inside aggregates. This means invalid state cannot be persisted — validation happens before the aggregate exists.

`DueDate` (`domain/todo/todo.go:25-33`) uses an explicit `valid bool` field rather than a pointer, avoiding nil-dereference in domain logic.

## Anti-Corruption Layer (gRPC Handler)

`infrastructure/grpc/handler.go` is the sole file that imports `pb` types. It translates:
- Incoming proto request → domain primitives/value objects → application service call
- Domain aggregate return → proto response message

No proto type ever crosses into the application or domain layer. Swapping the transport (e.g. adding REST) requires only a new file in `infrastructure/`, not touching any domain or application code.

## Error Wrapping Convention

All errors are wrapped with context at each layer boundary using `fmt.Errorf("operation description: %w", err)`. The application service wraps repo errors; the handler translates domain errors to gRPC status codes. Error messages read as a chain: `"create list: save list: insert list: <sql error>"`.

## Schema Migration

`internal/db/schema.sql` is embedded into the binary via `//go:embed` (`db/migrate.go:9-10`). `Migrate()` is called at startup and is idempotent (`CREATE TABLE IF NOT EXISTS`). There is no migration versioning in v1 — schema changes require manual intervention or a migration tool to be added later.

## Cross-Aggregate References

Aggregates reference each other by `string` ID only. `Todo.ListID` is a plain string (`domain/todo/todo.go:41`), never a `*List`. The database enforces the FK constraint; the domain does not load related aggregates.

## Proto Naming Convention

All RPC request types are `<Method>Request`, all response types are `<Method>Response` (enforced by `buf lint` STANDARD rules). Create/Update operations return a response message wrapping the entity (e.g. `CreateListResponse { List list = 1; }`). Delete operations return an empty response message (e.g. `DeleteListResponse {}`), not `google.protobuf.Empty`, to allow future fields without a breaking change.
