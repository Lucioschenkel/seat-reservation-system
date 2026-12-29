# ADR-008: Schema migrations

- Status: accepted
- Date: 2026-12-29

## Context

The `seat-reservation-system` will need a database migration tool for its `inventory` service. There are several options in the Go ecosystem, each with its features and trade-offs, from more powerful to leaner. The decision must carefully consider the following:

- Release age (see [ADR-004](./004-dependency-policy.md));
- How well maintained the project is;
- What happens when a migration fails;
- Whether or not down migrations are supported, where they live, and whether or not they meet the requirements for this project.

## Options

### Migration tool

1. `goose`: It's actively maintained, and something I already have experience with. Up and down migrations live under the same `.sql` file. Works as a command line tool and as a Go library. Migrations are just regular SQL. Simple, but imperative.
2. `golang-migrate`: Similar to `goose` in many aspects, but uses separate files for up and down migrations. A failed migration leaves the database flagged as dirty, and that must be fixed by hand.
3. Atlas: In contrast with options 1 and 2, Atlas is a declarative tool. Some of its features are paid-only, and packs a lot more than what's needed for this project. It also has a bigger learning curve.
4. `tern`: From the author of `pgx`, supports both SQL migrations and Go function migrations. It has a smaller community, and it's Postgres only.

### Migrations directory

1. New folder at the workspace root, e.g. `migrations` or `infra/migrations`: Shared folders are common in monorepos, but migrations from different services would need a separate folder so you end up with a duplicate of the existing project tree, and can get out of sync during project renames.
2. New folder under `apps/inventory`: The migrations can feel "buried" under nested directories, but states clearly that these belong to the inventory service and carry over alongside it if it's ever renamed.

### Nx targets

The migrations will need targets in `apps/inventory/project.json`, and these will need the connection string to access the database. In that regard, there are a few options as to how these credentials are shared:

1. Environment variables: Nx automatically loads environment variables from `.env` files (see: <https://nx.dev/docs/reference/environment-variables>), and these can be target and project specific, giving great flexibility.
2. Command line arguments: Some migration tools, such as goose, can also read settings such as the database connection string, from the command line arguments. This avoids the problem of running the migrations against the wrong database due to incorrect environment variables provisioned, but does mean either hard-coding db credentials in the target (which is a no-go) or typing them by hand (when running locally) and interpolating with an environment variable anyway (when running in CI/CD environments).

## Decision

### Migration tool

I'm choosing `goose`, because there's no learning curve (I've already worked with it in the past) in contrast with Atlas which has some cool features but is overkill for this project. Additionally, up and down migrations live under the same file which leads to less context switching. Furthermore, it has a library API which will be useful for the Testcontainers implementation ([#14](https://github.com/Lucioschenkel/seat-reservation-system/issues/14)). Finally, every `goose` migration runs in a transaction and Postgres can rollback DDL.

#### Installation method

The preferred method for installing command line tools in this project is `mise`, but `goose` isn't available in its registry. For that reason, I chose to install it as a dependency via `go get github.com/pressly/goose/v3` at version `3.30.2` (which is the latest release that is at least a month old, as required by [ADR-004](./004-dependency-policy.md)) and create a small wrapper for it under `apps/inventory/cmd/migrate/main.go` using its library API. An alternative would have been to install with `go get -tool`, but that brought in ~70 dependencies into `apps/inventory/go.mod`, in contrast with only 7 indirect and 2 direct dependencies when installed as a library. Their `go.mod` checksums still land in the workspace-level `go.work.sum`, but are not a part of the inventory service's binary since they're not imported anywhere. Using it from a separate project in the monorepo (e.g. `tools/`) proved too complex for what it was worth: dealing with `-modfile` + setting `GOWORK=off` on the fly, and being careful about the working directory for each command. The wrapper approach was already planned for the Testcontainers implementation, so this work can be reused later on.

Using `goose` from a wrapper command also required a driver to be installed, since the database connection is started with a call to `database/sql`'s `Open`. For that, I used the `pgx` driver. It is lightweight, high-performance, and battle-tested by the Go community.

> [!WARNING]
> A package named `goose-agent` is available from `mise`, but it is a totally different tool (an AI agent), not a database migration tool.

### Migrations directory

Migrations should be placed under `apps/inventory/migrations`. The checkout system will have a separate database and its own migrations, so this keeps things separate from day one. Additionally, if `apps/inventory` is ever renamed, the migrations directory gets carried over with it.

### Nx targets

Since Nx has built-in support for `.env` files, I'll leverage that for the connection string used by the database `Open` call in the wrapper command (i.e. `DATABASE_URL`).

Nx also supports environment variable expansion, so the `DATABASE_URL` can be built up from the individual credentials used by the workspace-level `compose.yaml` file, avoiding duplication.

The `DATABASE_URL` environment variable for local development will live under a Git-committed `.env.development` file (which is safe to commit since it only expands other environment variables) under the `apps/inventory` project. This will require a target configuration named `development` in the migration target.

### Down migrations

I've decided to leverage `down` migrations for local development, since they make iterating on and undoing a migration easier during its testing phase. Staging and production databases will only ever run `up` migrations.

## Consequences

- Multiple migrations directories will coexist in different locations in the repo.
- CI can simply set a `DATABASE_URL` environment variable directly, no fiddling with `.env` needed.
- `goose` is a lightweight tool focused on migrations, it's not an ORM library. As it stands, in-app types must be kept in sync with the database schema manually. A future ADR should examine whether to bring in a tool like `sqlc` to generate Go code from SQL in an automated fashion.
- Migrations that can't run in a transaction need `-- +goose NO TRANSACTION` at the top.

## Results and Lessons Learned

- Nx overrides workspace-level environment-variables (set through a `.env.development` file in the workspace root) with a project-level file (tested with `apps/inventory/.env.development` overriding `POSTGRES_DB` from root).
- Nx expands environment variables within `.env` files (tested with a dummy environment variable interpolating `GOTOOLCHAIN` in `apps/inventory/.env.development` and a dummy target).
- Loading environment variables within a project's `.env.development` file needs a `development` target configuration. A `defaultConfiguration` of development must also exist on the target, or otherwise be specified manually with `-c` or `--configuration` every time a target is invoked.
- Bringing in `goose` with `go get -tool` inside `apps/inventory` bloated its `go.mod`. Adding it as a dependency with `go get github.com/...` kept the project-level `mod` file clean, and only required setting up a small wrapper.
