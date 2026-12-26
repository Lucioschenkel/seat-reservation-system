# ADR-001: Nx as the task runner

- Status: accepted
- Date: 2026-12-25

## Context

The `seat-reservation-system` project will leverage Go and TypeScript in a single monorepo. Running tasks consistently and conveniently requires, at the very least, a task runner with multi-project support.

Moreover, a project graph with clear dependencies and caching makes local and CI setups more aligned (the same commands run everywhere), and tasks whose inputs haven't changed are replayed from the cache.

## Options

1. Nx: Task runner with builtin caching, filtering, and superb TypeScript support. It's what I know best from working with it daily for the past few years. Lacks official Go support, though a community plugin is available for it. Choosing to use Nx with bare `go` commands means carefully crafting the `dependsOn`, `implicitDependencies` and `inputs` for each Go project in the monorepo.
2. Bazel: Backed by Google, with explicit multi-language support (not TypeScript-focused). Caching (including remote caching) is supported. The learning curve would pull my attention away from the goal of this project.
3. moon: Probably the strongest contender given how good its Go support is. Still, would mean learning a new task runner which could distract me from the main goal of this project.
4. Make/Task: Solid, battle-tested task runners, unopinionated and extensible. No project graph and `affected` resolution.

## Decision

Given the requirements for a monorepo task runner in this project, I chose Nx. Not having to learn another tool will help keep the focus on business logic and correctness of the project in a timely manner. moon would be the runner-up here, but I chose not to pursue it now to avoid wasting too much time learning build tooling. It would be a great candidate for a separate learning project where the goal is to explore monorepo management solutions in depth, especially if the focus were Go.

## Consequences

Nx gives me a project graph, and `affected` resolution as well as a monorepo-wide interface for running targets across multiple projects. The same interface can then be used for running targets in CI and locally, keeping the setup consistent. Choosing Nx over something like moon or Bazel does require me to carefully connect the dots in terms of task inputs:

- `mise.toml`
- `go.work`
- `{projectRoot}/go.mod`
- `{projectRoot}/go.sum`
- `{projectRoot}/**/*.go`

A missing input can replay a cached passing test incorrectly. If that happens (even once), revisit this decision.

## Results and Lessons Learned

After setting up the Nx workspace, cache hits/misses behaved as expected for every target (e.g. test-only change does not invalidate the `build` target). Additionally, Nx catches changes in the Go runtime invalidating the cache (global vs mise pinned). `mise.toml` sets the Go version, `GOTOOLCHAIN=local` makes Go fail when go.work asks for a newer one, and the runtime input catches anything that slips through.

Early on during the setup phase the `cwd` and `command` options in the target configuration in `apps/inventory/project.json` were conflicting: by default Nx runs from the workspace root, and I was trying to interpolate `{workspaceRoot}` in the `command` property. Nx errors out saying it can only be used at the beginning of an option. I solved this by running the build target from workspace root (which `go.work` makes possible) and setting the `cwd` option in `test` and `lint` so that both run from the `{projectRoot}`.

One final hiccup was the fact that `gofmt -l` exits with a `0` status code even when it finds unformatted files, so the target needs `test -z "$(gofmt -l .)"` to exit with a non-zero status code and fail the Nx target.

Not yet tested: dependencies between modules; revisit when `libs/contracts` or `tests/invariants` exists.

> [!NOTE]
> Nx is pinned to `24.0.7` to satisfy the `minimumReleaseAge` setting in `pnpm-workspace.yaml`.
