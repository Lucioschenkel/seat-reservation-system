# ADR-002: Toolchain management

- Status: accepted
- Date: 2026-12-26

> [!NOTE]
> The following setup was implemented on 2026-12-25 and documented after the fact.

## Context

The `seat-reservation-system` project will leverage Go and TypeScript in a single monorepo. Keeping the tool versions consistent across multiple workstations and CI is important for the reproducibility of task results.

## Options

1. `mise`: mise can install a project's tools and set its environment variables from a single `mise.toml` file. No need to run multiple commands to get setup from a new workstation.
2. `asdf`: Similar to mise, installs a project's tools from a single project file, in this case `.tool-versions`. Lacks builtin environment variables support, though there's an `asdf-direnv` plugin available for just that.
3. Separate tools per language (e.g. `nvm`, `corepack`, `pnpm`, `goenv`): It makes the setup daunting, and requires installing multiple different tools before setting up the workspace. Ruled out.
4. Nix: Nix was ruled out because of its learning curve, and it was also overkill for this project.
5. devcontainers: often requires fine-tuning container resources to avoid lags and crashes in your dev environment, be that CLI based or through an IDE like VSCode and was ruled out because of it.

## Decision

For this project, I chose `mise`. It gives me a single-command setup (providing mise itself is already installed on the system). It does a couple of things and does them well. If this were a single-language workspace I would likely have picked a language-specific tool such as `pnpm` for `node` (via the `"onFail": "download"` setting in the `devEngines` entry for `node` in `package.json`). Simplicity is king and keeps my focus on the project rather than on the tooling.

## Consequences

`mise` only affects workstations where it is set up. Additionally, _enforcing_ the version of a particular tool, meaning refusing to run commands on an incorrect version, needs to be delegated to other places/tools, i.e.:

- `package.json#devEngines` for `pnpm` and `node`
- `package.json#packageManager` for `pnpm`
- `go.work` for Go: sets a minimum version. With `GOTOOLCHAIN=local` (from `mise.toml`) an older Go fails; a newer Go runs without warning, since Go has no maximum. The Nx runtime input (ADR-001) keeps the cache honest, and CI will enforce the exact version.

It's a one-time setup, and the upgrades can be automated via Renovate; low-risk once Renovate is set up.

### Fuzzy vs exact pins

Exact pins are helpful for reproducibility. What it costs me is automatic security patches, which again, will be automated in the near term via Renovate.

## Results and Lessons Learned

With the `mise` shell integration set up, it correctly puts the install folders for `pnpm`, `node`, and `go` in `PATH` before each prompt when running either of these tools from this workspace. Its environment variable support also enabled me to set `GOTOOLCHAIN=local` right from `mise.toml` to prevent quiet downloads that could be triggered by a different requested version in a `go.mod`. Obviously, this only affects machines where mise is installed, but will be enforced in CI later on.

**Not adopted yet**: `mise lock` (checksums for tool downloads)
