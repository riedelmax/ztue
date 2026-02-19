# Transactions

## Principle

Each **aggregate root** is its own transaction boundary. A single database transaction never spans two aggregate roots.

## In Practice (v1)

Every repository method in `infrastructure/persistence/` executes a single SQL statement. There is no explicit `BEGIN`/`COMMIT` in the application layer because each use-case touches exactly one aggregate at a time:

| Use-case | Aggregate touched | SQL |
|----------|-------------------|-----|
| `CreateList` | `List` | `INSERT INTO lists` |
| `DeleteList` | `List` | `DELETE FROM lists` |
| `CreateTodo` | `Todo` | `INSERT INTO todos` |
| `CompleteTodo` | `Todo` | `UPDATE todos SET completed_at` |
| `RescheduleTodo` | `Todo` | `UPDATE todos SET due_date` |
| `DeleteTodo` | `Todo` | `DELETE FROM todos` |

## Cascade Delete

Deleting a `List` removes all of its `Todo` records. This is implemented as a **database-level cascade** (`ON DELETE CASCADE` on the `todos.list_id` foreign key), not as application logic. This is intentional:

- It is an infrastructure concern (data integrity), not a domain invariant crossing aggregate boundaries.
- It does not require the application service to explicitly load and delete each `Todo` — that would violate the "one aggregate per transaction" rule unnecessarily.
- SQLite executes the cascade atomically within the single `DELETE FROM lists` statement.

## Cross-Aggregate Coordination (Future)

If a future feature requires coordinating two aggregates (e.g. moving a todo from one list to another), the application service will:

1. Load both aggregates separately.
2. Apply changes to each.
3. Persist each change in its own transaction.
4. Accept that the two commits are **not atomic** — if the second fails, a compensating action or retry is needed.

For v1, no such coordination exists.

## Optimistic Concurrency

Not implemented in v1. The app is single-user and always-online. When multi-user lands, an `updated_at` column and `WHERE id = ? AND updated_at = ?` check will provide optimistic concurrency without changing the aggregate design.
