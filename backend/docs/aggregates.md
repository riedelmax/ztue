# Aggregates

## Aggregate Roots

| Aggregate Root | Value Objects | Invariants |
|----------------|---------------|------------|
| `List` | `ListName` | Name is non-empty and trimmed |
| `Todo` | `TodoTitle`, `DueDate` | Title is non-empty; DueDate is optional |
| `User` | — | ID is set (stub; invariants added with auth) |

## Why `Todo` Is Not a Child Entity of `List`

A common first instinct is to model `Todo` as a collection inside `List`:

```go
// ❌ What we deliberately avoided
type List struct {
    Todos []Todo
}
```

This is wrong for several reasons:

1. **Independent lifecycle.** A Todo can be completed, rescheduled, or deleted without any List invariant being checked. Loading the entire list just to mark one todo complete is wasteful and unnecessary.

2. **Scale.** A list could contain hundreds of todos. Loading them all as part of the aggregate would be expensive and would fail the "small aggregate" rule.

3. **Future features.** Calendar view, notifications, and "all todos due today" queries all need to work across lists. If Todo is a child of List, these features require awkward cross-aggregate traversal.

4. **Repository simplicity.** Separate aggregate roots have separate repositories. `TodoRepository` operates on individual todos without ever loading a `List`.

The link between `Todo` and `List` is expressed solely via `Todo.ListID string` — a reference by identity, not by object pointer.

## Value Objects

Value objects are **immutable** and carry domain validation:

### `ListName`
- Constructed via `NewListName(s string) (ListName, error)`
- Rejects empty / whitespace-only strings
- Exposes only `String() string` — cannot be mutated after construction

### `TodoTitle`
- Same pattern as `ListName`

### `DueDate`
- Wraps `time.Time` with an explicit `valid bool` flag
- `NoDueDate()` expresses the absence of a deadline without using a nil pointer
- `NewDueDate(t time.Time)` sets the deadline

## Transaction Boundaries

Each aggregate root is its own transaction boundary. The application service does not span a transaction across `List` and `Todo` in a single database call. If a future feature requires coordinated changes across both aggregates, an application service orchestrates the sequence and accepts that the two operations are individually committed.
