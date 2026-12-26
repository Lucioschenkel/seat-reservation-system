# ADR-003: Go multi-module workspace

- Status: accepted
- Date: 2026-12-26

> [!NOTE]
> The following setup was implemented on 2026-12-25 and documented after the fact.

## Context

The `seat-reservation-system` project will leverage multiple Go projects, namely `apps/inventory`, `tests/invariants` and `libs/contracts`, from a single Nx monorepo. Deciding how these modules and their dependencies are laid out affects how many `go.mod` files exist and how tasks and dependencies are configured across them.

## Options

1. One module at the monorepo root: Simpler setup, every Go project would essentially be a package in the repo. Imports between projects just work, and `go mod tidy` behaves normally. The main con is that dependencies belong to the same `go.mod` and would "mark" every project as affected on every change to the shared `go.mod` and `go.sum`.
2. One module per project, connected by `go.work`: Individual `go.mod` files for each project in the monorepo. A little more complex (see [Consequences](#consequences)), but every project can name only what it depends on, which makes affected resolution easier.

## Decision

Because of the following, I decided to go with option 2:

- Dependency isolation: each project's `go.mod` lists only what that project uses.
- Accurate Nx inputs: per-project `{projectRoot}/go.mod` and `go.sum`, so a dependency bump in one project doesn't invalidate the others.

### Committing vs not committing `go.work`

Go's docs advise against committing it, but that advice applies to libraries pulled into other people's builds. Here, every module lives in the repo. Additionally, since I'm relying on it to have an interface that allows me to run `go` commands from the repo root, keeping it off the repo's history would mean re-creating it manually across every workstation and CI runner.

## Consequences

- Nx won't infer dependencies between Go modules, so they must be declared explicitly (see [ADR-001](001-nx-task-runner.md)).
- Commit `go.work.sum` once it exists.
- Every new Go module needs `go work use ./path`, or Go can't find it from the root
- `go mod tidy` ignores `go.work`. Once one module imports another, tidy and `GOWORK=off` builds need `require` and `replace` lines in `go.mod`.

## Results and Lessons Learned

- From the repo root, without `go.work`, `go run ./apps/inventory` fails.
- `go list -m` gives the same output with and without `GOWORK=off` inside a single module, because a workspace with one module has nothing else to list. The difference only shows at the root.

**Not yet tested**: `go mod tidy`, CI and Docker builds once one module imports another. Revisit when a module imports `libs/contracts`.
