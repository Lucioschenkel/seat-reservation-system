# ADR-005: CI design

- Status: accepted
- Date: 2026-12-26

> [!NOTE]
> The following setup was implemented on 2026-12-26 and documented after the fact.

## Context

The `seat-reservation-system` project needs CI checks in place to ensure that every change passes tests, linting and builds successfully before merge. This is particularly important to catch race conditions (tested via `-race` in Go) which are difficult to debug and fix after they land. Additionally, CI must ensure that checks pass under the strict versions of the tooling and dependencies pinned by `mise` and the package managers (Go's and `pnpm`). Furthermore, since this is a public repository, protection against supply-chain attacks and the "least privilege principle" are of the utmost importance.

## Decisions and Alternatives

### How actions are pinned

In terms of selecting the versions of external actions, there were basically three possible solutions:

1. tags: Easiest to read, and it's usually how actions are pinned in examples across action repos. The con is that a loose tag (e.g. `@v7`) works like a version range in the `npm` world (usually pointed to the latest minor and patch version under that major by the developer) which can bring in compromised code, and even an exact pin (e.g. `@v7.0.1`) wouldn't prevent against that entirely: Git tags can be moved which would allow an attacker to tag a compromised commit with the previously known "good" tag.
2. commit shas: Harder to read (hence why authors often add a version tag as a comment next to them) but are guaranteed to be immutable. Still, if a very new commit is pulled you could be using a vulnerable or otherwise compromised version.
3. commit shas + 30-day rule: This combines the commit-pinning approach with the 30-day rule already enforced for `npm` packages through `pnpm`'s `minimumReleaseAge` setting.

Given the aforementioned options, I chose 3, for security and stability. Once Renovate is set up (#37), its minimum release age setting will also apply to external GitHub Actions thus preventing actions that are too new from landing on its PRs, while still enforcing the commit-pinning approach.

The same approach was used for the tools installed by `mise`, e.g.: `jactionlint` is pinned to its latest version that is at least a month old, with a follow-up issue created for its upgrade in early January of 2027, when it will be replaced by `arbitre` (same package, recently renamed). Additionally, `mise` itself is pinned to a specific version in CI via the `version` input for `jdx/mise-action`.

### Least privilege

The CI workflow was written with the least privilege principle in mind. The workflow sets the permissions on the default `GITHUB_TOKEN` via the `permissions` block in the `check` job, and only grants `actions: read` (needed for Nx to query the last successful workflow run for a `ref`) and `contents: read` (needed to clone the repo). Additionally, `actions/checkout` is invoked with `persist-credentials: false` (discarding the Git credentials after the clone). Combined, this ensures that any compromised code that could possibly get a hold of the token and credentials has a very limited blast radius (in this case, reading the repository's contents and action runs).

### Nx cache between runs

In terms of caching in CI, the options were:

1. save and restore `.nx/cache` using `actions/cache`: Can speed up tasks and avoid unnecessary work, but could cause a false green (a cached task is restored) which risks correctness and cache poisoning (a PR could store a cache that is later restored by `main` runs).
2. a remote cache (such as Nx Cloud): more robust, and caches could even be shared easily with local/development workstations. Nx Cloud also has mitigations for some of the downsides of option 1 like read-only tokens for PR runs so that they can't write to the cache. It adds a third-party service to the mix and requires more setup, which isn't necessary yet.
3. no cache: It has the potential for slow task execution, but since this is still a young project this is considered low-risk. It trades small performance gains (due to current project size) for correctness.

In this regard, I chose option 3, to ensure no false greens happen in CI (every affected task since the last run plays from scratch, always).

### What affected compares against

The `nrwl/nx-set-shas` action determines the `NX_BASE` and `NX_HEAD` environment variables, and Nx uses them to determine the list of affected projects (this is now task-based, since the release of Nx 24: [Task-based affected now the default](https://nx.dev/blog/nx-24-release#task-based-affected-now-the-default)).

On PRs, these are the latest commit on `main` and GitHub's test merge commit (the PR merged into main at run time), whereas when the workflow runs on `main` during the `push` event, these are set respectively to the commit of the last successful workflow run and the new `HEAD` commit on `main`.

Given these two facts, the workflow is configured so that only `pull_request` runs get superseded by new commits — we want `main` commits to always have a completed CI result.

### The PR gate

The `check` job in the CI workflow is enforced via a GitHub branch ruleset (require status checks to pass), which additionally enforces a "Squash and Merge" strategy. The "Require branches to be up to date" setting is off, which risks CI passing against an older `main` commit. This is mitigated by the `main` runs on the `push` event. Conflicts get handled by GitHub's UI natively: the merge button becomes inactive until conflicts are marked as fixed, and at which point CI would rerun anyway. The ruleset has no bypass actors, so even an admin can't override a failing check directly.

## Consequences

- Without a cache, CI gets slower as the repo grows. Revisit this if CI times go beyond the 5-minute mark.
- A docs-only PR passes without running any tasks. This is fine for now, but as the repo grows this decision can be revisited and tools like `prettier` and `markdownlint` set up to enforce syntax/formatting patterns.
- Go's version in CI is enforced because `mise` installs it, which closes the gap from [ADR-002](./002-toolchain-management.md).
- `jactionlint` is installed everywhere, but is only used locally at the moment. As the CI workflow evolves, it should be added to the CI gate as well (#42).

## Results and Lessons Learned

- `mise-action` applies the `[env]` block from `mise.toml`: the CI logs show `GOTOOLCHAIN=local`.
- Two failed runs showed that a syntax error triggers a pipeline failure for all three tasks. A formatting problem only fails `lint`.
- `go build` reads test files' imports, while the `goProduction` input leaves them out. This is a small false-green risk for local cache hits, which CI catches through `test` and `lint`.
- `mise-action` installs the latest `mise` version that is at least 24 hours old unless you give it a `version` input.

**Open items**: switching from `jactionlint` to `arbitre` (#41) (the package has been renamed in its latest versions) on or after 2027-01-16, adding a workflow-lint step (#42), and `mise lock`.
