# Bounded Contexts

## Contexts in v1

| Context | Package | Status | Responsibility |
|---------|---------|--------|----------------|
| `todo` | `internal/domain/todo` | Full | Lists and todos — the core domain |
| `identity` | `internal/domain/identity` | Stub | Users and authentication |

## Why Two Contexts?

### todo

Lists and Todos share a tight cohesion: a Todo *must* belong to a List, and both belong to a User. The invariants enforced within this context (e.g. a todo title is non-empty, a list name is non-empty) are self-contained.

### identity

A User's lifecycle (registration, authentication, password reset, OAuth integration, session management) is a fundamentally different concern from task management. Its complexity will grow independently. Mixing it into the `todo` context would:

- Force the `todo` domain to understand auth tokens, password hashing, or OAuth codes.
- Make the two concerns impossible to evolve independently.
- Prevent a clean future extraction to a separate auth service.

In v1, the `identity` context is a **stub**: `User` exists so that `user_id` foreign keys in the database are valid, but no auth logic is implemented. When full auth arrives, it will be contained entirely within `identity`.

## Cross-Context Communication

Contexts communicate via **IDs only**. The `todo` context stores `user_id TEXT` — it never imports or references the `identity.User` struct. This is the DDD rule: cross-aggregate (and cross-context) references use only identifiers.

## Future Context Map

When multi-user auth lands, the relationship will be:

```
identity  ──(user_id)──▶  todo
```

The `identity` context is the **upstream** (it defines what a valid user is). The `todo` context is the **downstream** consumer (it trusts that `user_id` is valid because auth middleware in the infrastructure layer enforces it before the handler is called).
