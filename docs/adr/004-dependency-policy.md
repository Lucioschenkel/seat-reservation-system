# ADR-004: Dependency policy

- Status: accepted
- Date: 2026-12-26

> [!NOTE]
> The following setup was implemented on 2026-12-25 and documented after the fact.

## Context

The `seat-reservation-system` will need to install dependencies, such as a database driver to interact with `PostgreSQL` on both the TypeScript and Go projects in the monorepo. A decision must be made on how to declare their versions in each tool's manifest, i.e. `go.mod` and `package.json`, and the consequences documented for future reference.

## Options

1. Fuzzy pins (e.g. `^` and `~` prefixes): Default for many package managers. Enables the package manager to download the latest available patch (and minor, in the case of the `^` range specifier) that satisfies the version range in the manifest.
2. Exact pins: With no version range specifier, the package manager always downloads that exact version of a dependency. Great for reproducibility and as a protection for supply chain attacks (particularly common in the JavaScript ecosystem). The con is that security patches and bug fixes won't land automatically when you allow the package manager to regenerate its lock file.

## Decision

My choice for this project is to use exact pins. This will make sure the set up is reproducible (in terms of direct dependencies) and less vulnerable to supply-chain attacks shipping malicious code in a patch version of a compromised package. Combined with frozen lock file installs (e.g. `pnpm install --frozen-lockfile` for `pnpm`), even sub-dependencies will be locked to a particular tested version across installs.

This is enforced via the `savePrefix` in `pnpm-workspace.yaml` for `npm` packages and by exact-pins used by Go to manage dependencies (Go has no version ranges).

### Cool down period for packages

I've used the `minimumReleaseAge` in `pnpm-workspace.yaml` to prevent any packages that are too new (published less than 30 days ago). Compromised packages are usually discovered within a few days, so 30 days seems like a good enough buffer to catch any issues, and is also a reasonable time frame for me to review and test Renovate's PRs (which I elaborate on a little more below).

To mitigate the risks introduced by not automatically pulling security patches across installs, Renovate will be set up later to: 1) enable lock file maintenance, and 2) automatically raise PRs for upgrades (respecting the `minimumReleaseAge` chosen for this project).

Renovate also has a `minimumReleaseAge` setting and that will be respected for both `npm` and Go packages (#37).

### Build scripts from dependencies

My default position on build scripts is that they shouldn't be enabled unless there's a strong reason for it. The `pnpm` team seems to agree with that, and will throw an error when trying to install a package whose build scripts are neither explicitly blocked nor allowed. This came up during the `nx` installation, and it awarded itself an entry in `allowBuilds` (currently set to `false`).

## Consequences

- Security patches don't land on every re-install and must be automated via Renovate.
- The `minimumReleaseAge` setting might prevent important security patches from landing; this can be overridden by `minimumReleaseAgeExclude`.

## Results and Lessons Learned

- When running `pnpm add ...` to bring in a new dependency (e.g. Nx), `pnpm` will automatically pick the latest version that satisfies your `minimumReleaseAge` setting. Manually specifying a version does not override the `minimumReleaseAge` setting though, and the install will fail if the requirement isn't met.
- Go has no equivalent setting, and a "cool down" period must be enforced in some other way (Renovate, see above).
