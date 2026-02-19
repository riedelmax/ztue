# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**ztue** is a minimal todo app — lists, todos, due dates. Android-first mobile client (Flutter) backed by a Go gRPC service with SQLite. Single-user v1; `user_id` is on every model so multi-user is a migration, not a rewrite.

## Tech Stack

| Layer | Technology |
|---|---|
| Mobile | Flutter (Dart), Android target |
| Backend | Go 1.23, module `github.com/riedel/ztue` |
| API | gRPC, proto3 — contract in `backend/proto/ztue/v1/todo.proto` |
| Database | SQLite via `modernc.org/sqlite` (no CGO) |
| Proto tooling | buf (lint + generation) |
| Dev environment | devbox (go, flutter, buf, protobuf, jdk21, docker-compose) |

## Key Directories

| Path | Purpose |
|---|---|
| `backend/cmd/server/` | Entry point — wires DI graph, starts gRPC server |
| `backend/internal/domain/todo/` | Aggregate roots (`List`, `Todo`) and repository interfaces |
| `backend/internal/domain/identity/` | `User` aggregate stub (auth added later) |
| `backend/internal/application/todo/` | Use-case orchestration — no transport or SQL knowledge |
| `backend/internal/infrastructure/persistence/` | SQLite implementations of repository interfaces |
| `backend/internal/infrastructure/grpc/` | Anti-corruption layer: proto ↔ domain translation |
| `backend/internal/infrastructure/grpc/pb/` | Generated proto stubs (hand-written until `buf generate` runs) |
| `backend/internal/db/` | `schema.sql` (embedded) + `Migrate()` |
| `mobile/lib/` | Flutter app — `main.dart`, `screens/`, `services/`, `generated/` |
| `backend/docs/` | DDD architecture docs and ADRs |

## Commands

All commands requiring `go`, `flutter`, or `buf` must run inside `devbox shell`.

**Backend**
```bash
cd backend && go build ./...          # compile
cd backend && go vet ./...            # vet
cd backend && go test ./...           # all tests
cd backend && go test ./internal/...  # single package subtree
```

**Proto**
```bash
buf lint                              # from repo root
cd backend && buf generate            # regenerates pb/ — run after editing .proto
```

**Docker**
```bash
docker-compose up --build             # build image + start backend on :50051
docker logs ztue-backend              # check server output
```

**Mobile**
```bash
cd mobile && flutter build apk --debug
cd mobile && flutter test
cd mobile && flutter analyze
```

**devbox scripts** (shortcuts from repo root inside devbox shell)
```bash
devbox run up             # docker-compose up
devbox run proto          # buf generate
devbox run test:backend   # go test ./...
devbox run test:mobile    # flutter test
```

## Proto → Go Workflow

After editing `backend/proto/ztue/v1/todo.proto`:
1. `buf lint` — must pass (STANDARD ruleset)
2. `cd backend && buf generate` — overwrites `internal/infrastructure/grpc/pb/`
3. Update `handler.go` if response/request types changed
4. `go build ./...` — verify

The `pb/` files are currently hand-written stubs. After `buf generate` runs once, they become real generated code. Do not edit `pb/` by hand after that.

## Environment Variables (backend)

| Variable | Default | Purpose |
|---|---|---|
| `ZTUE_DB_PATH` | `/data/ztue.db` | SQLite file path |
| `ZTUE_ADDR` | `:50051` | gRPC listen address |

## Additional Documentation

- `.claude/docs/architectural_patterns.md` — DDD layers, aggregate design, anti-corruption layer, repository pattern, value objects
- `backend/docs/architecture.md` — dependency rule, request flow diagram
- `backend/docs/bounded-contexts.md` — why `todo` and `identity` are separate
- `backend/docs/aggregates.md` — why `Todo` is not a child of `List`
- `backend/docs/transactions.md` — one aggregate per transaction, cascade delete rationale
- `backend/docs/adr/` — ADRs for SQLite, gRPC, and DDD layering

## Adding New Features or Fixing Bugs

**IMPORTANT** When you work on a new feature or bug, create a git branch first. Then work on changes in that branch for the remainder of the session.