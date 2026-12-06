# Build and version

How plora-id is versioned, built, published and run locally: its `build-scripts/`, the env files and the
Dockerfile lines that are Plora's. They follow
[build.md](../../../../project-guidelines/build.md) and [versioning.md](../../../../project-guidelines/versioning.md),
with the exceptions in
[service-application-exceptions.md](../service-application-specific-rules/service-application-exceptions.md) (mainly:
the package is Pocket ID's Go binary, built inside Docker). The Dockerfile is upstream's `docker/Dockerfile`.

The release version is in `VERSION` at the repository root (`yyyy.mm.dd.N`). Upstream's `.version` (`2.19.3`, the
Pocket ID version compiled into the binary) and the `package.json` versions stay as upstream has them.


**Help:** `build.sh`, `local-run.sh` and `publish.sh` each have a `help` function printing the usage line, what the
script does, its commands and options ([build.md](../../../../project-guidelines/build.md#help-and-wrong-arguments)).
Run without a command (`build.sh`, `local-run.sh`), or with an unknown command or option, a script prints it on
standard error and exits 2 before doing anything (`usage`); with `-h` or `--help` it prints it on standard output
and exits 0.

## (JDLH) build-scripts/bump-version.sh

Writes the next release version to `VERSION`. It does not commit.

1. `git fetch origin main --tags`; fails if that fails.
2. Takes the higher `N` of main's `VERSION` (`git show origin/main:VERSION`) and the newest `v*` tag matching
   `yyyy.mm.dd.N`; neither exists → `N` is 0. Upstream's own tags (`v2.19.3`, ...) don't match the format and are
   ignored. Main's `VERSION` must be exactly one line holding a valid version, with no other bytes; otherwise the
   script fails.
3. Writes today's UTC date and `N + 1`, and prints main's version, the newest tag, and the old and new `VERSION`.

Running it twice on the same day gives the same version: it counts from main, not from the local `VERSION`.

## (KGHK) build-scripts/build.sh

The one place that knows how plora-id is built. Needs only Docker: Node, pnpm and Go run inside the image build.
Never starts or stops anything, pushes, tags or changes `VERSION`.

| Command | Does |
| ------- | ---- |
| `build-scripts/build.sh package [--env=<environment>]` | the server binary, into `build/plora-id` |
| `build-scripts/build.sh image [--env=<environment>] [--force-build]` | the binary, then the Docker image `plora-id:<version>` |

1. Loads `build-scripts/env/build.env`, then `build-<environment>.env` with `--env` (see (WJRB)).
2. Reads `VERSION`: exactly one line, `yyyy.mm.dd.N`, no whitespace; fails otherwise. Fails if `docker` is missing.
3. `package`: see (NQDV).
4. `image`: if `plora-id:<version>` is already in the machine's Docker image store, it says so and stops, unless
   `--force-build` or `--env=local` (which always forces). Otherwise it builds the package, then
   `docker build --pull --provenance=false <mirror arguments> -f docker/Dockerfile .` with the labels
   `org.opencontainers.image.version`, `org.opencontainers.image.revision` (the commit, `unknown` outside git) and
   `org.opencontainers.image.source` (`https://github.com/plora-pro/plora-id`). Its stages reuse the package
   build's cached layers.

**Mirror arguments:** `--build-arg PACKAGE_MIRROR` without a value, so Docker takes it from the environment (see
(SEVK)); when `IMAGE_MIRROR` is set, also `--build-arg GHCR_REGISTRY=$IMAGE_MIRROR` (see (ATHY)). The CI runner
sets both; locally they are unset and everything comes from the public servers.

### (WJRB) build.sh load_env_file

Reads an env file line by line: blank lines and lines starting with `#` are skipped, a trailing carriage return is
dropped, every other line must be `KEY=VALUE` with a shell-safe key and is exported as is (not sourced, no quoting).
A missing file is fine. Later files override earlier ones and the process environment.

### (NQDV) build.sh build_package

Builds the Dockerfile's `backend-builder` stage (which builds the frontend and embeds it) with
`--provenance=false` and the mirror arguments, writing the stage's image ID to `build/.builder-id` instead of
tagging it. Copies `/build/pocket-id` out of a container created from that image to `build/plora-id.new`, removes
the container and the untagged stage image (the layer cache stays), then moves the file over `build/plora-id`.
Nothing else in `build/` is deleted, so a local run's `data/` survives. Fails if the binary isn't there afterwards.

## (MFTU) build-scripts/publish.sh

`build-scripts/publish.sh [--env=<environment>] [--force-push]` publishes `plora-id:<version>` to
`DOCKER_REGISTRY`. CI's build and deploy workflows use it too.

1. Loads the `build` env files like build.sh (see (WMEZ)); fails unless `DOCKER_REGISTRY`, `DOCKER_REGISTRY_USER`,
   `DOCKER_REGISTRY_PASSWORD` and a valid `VERSION` are there.
2. Logs in to the registry (password on standard input).
3. Registry check: see (DHPX).
4. If `plora-id:<version>` is not in the local image store, runs `build.sh image` with the same `--env`.
5. Tags it `<registry>/plora-id:<version>` and pushes that tag only (never `latest`).

### (WMEZ) publish.sh load_env_file

The same as build.sh's (WJRB).

### (DHPX) publish.sh registry check

`docker manifest inspect --insecure <registry>/plora-id:<version>` (the registry is plain HTTP). Found: stops with a
message, unless `--force-push`, which prints a warning and overwrites it. "no such manifest": goes on. Anything
else (login, network) fails.

## (RQKC) build-scripts/local-run.sh

Runs plora-id locally. Agents always use it to run the service.

| Command | Runs |
| ------- | ---- |
| `build-scripts/local-run.sh package [--env=<environment>] [--force-restart]` | `build/plora-id`, detached |
| `build-scripts/local-run.sh container [--env=<environment>] [--force-restart]` | the container `plora-id` from a freshly built image |

The environment defaults to `local`. The port is the app's `PORT` (locally 11227,
[ports.md](../../../../project-knowledge-base/project-specific-details/ports.md)); both modes use it, so only one runs
at a time. Both listen on every interface, so it is also reachable from the LAN (http://192.168.0.100:11227 on
`dev01`). Pocket ID embeds its frontend, so package mode runs one process and no dev server.

State lives in `build-scripts/runtime/` (git-ignored): `local-run.lock`, `mode`, `local-run.pid` and
`local-run.log` (package), `container.id`, `container.env`, `container.log` and `container-logs.pid` (container).

### (PZVL) local-run.sh lifecycle lock

`flock -n` on `runtime/local-run.lock`, held on file descriptor 9 for the whole run. Another run holding it →
`Another local-run operation is in progress`, exit 1. The kernel releases it when the script exits or dies; the
detached app and log processes are started with fd 9 closed, so they never keep it.

### (QSCP) local-run.sh in_own_scope

Replaces the calling (sub)shell with the given command (`exec`, so the PID the script saves stays the process's
PID). When `systemd-run --user --scope` works on the host (a test run of `true` succeeds), the command runs through
`systemd-run --user --scope --quiet --collect`, which puts it in a new transient systemd user scope, removed when it
exits. `setsid nohup` alone survives a closed terminal but not the launcher's scope (cgroup) being stopped: an IDE or
agent session that runs each session in its own scope kills everything started from it when that scope stops. Where
`systemd-run` is missing or has no user manager (a container, a host without systemd), the command runs as it is.

### (XKSC) local-run.sh read_env_file

Reads env files as (WJRB) does, but calls a function per entry: the `build` files are exported for the script and
the builds it calls; the `app` files (`app.env`, then `app-<environment>.env`) are kept in a list for the app only.

### (QFNE) local-run.sh app_settings

Prints the app's settings for a mode. A `CONTAINER_<KEY>` entry replaces `<KEY>` in container mode (a
`CONTAINER_PORT` is the port inside the container; the host port stays `PORT`), where
Postgres and Mailpit are reached by their container names on `LOCAL_CONTAINER_NETWORK` instead of `127.0.0.1`; in
package mode the `CONTAINER_` entries are dropped.

### (BGWR) local-run.sh package_running

True when `runtime/local-run.pid` holds a PID whose executable is `build/plora-id` (or that path marked
`(deleted)`, after a rebuild). A PID now used by another program counts as not running and is never signalled.

### (CTJH) local-run.sh container_running

True when `runtime/container.id` names a running container called `plora-id`.

### (YHMA) local-run.sh stop_package

If the package runs: `SIGTERM`, waits up to 75 seconds, then `SIGKILL`; fails, keeping the PID file, if it still
runs. Then removes the PID file.

### (FUJT) local-run.sh stop_container

If the saved container still exists under the name `plora-id`: `docker stop -t 75` and `docker rm -f`; fails,
keeping its ID, if it can't be removed. Pocket ID allows one instance per database, and a killed one leaves its
registration behind for about two minutes, so the stop is graceful. Then stops the log mirror, only if its saved PID is still `docker logs -f <that container>`, and clears the state.

### (KVLA) local-run.sh start_package

Runs `build.sh package --env=<environment>`, fails if the port is taken, then starts the binary in `build/` (so
Pocket ID's `data/` stays in the git-ignored folder) with the `build` settings removed and the app settings exported, detached (`setsid nohup` in its own scope, see (QSCP)),
output to `runtime/local-run.log`, which is emptied first so the check never finds the previous run's line. Waits up to 120 seconds (the image's start period) for `Server listening`. The
process exits first → prints the log and fails. No line in time → prints the log, stops the process and fails.

### (OWMN) local-run.sh start_container

Runs `build.sh image --env=<environment> --force-build`, fails if the port is taken, writes the container settings
to `runtime/container.env` (mode 600) and creates the container with `docker create --name plora-id --restart
unless-stopped --stop-timeout 75 -p <port>:<container port> --env-file runtime/container.env`, on
`LOCAL_CONTAINER_NETWORK` when it is set. It saves the container's ID before `docker start`, so a failed start
still removes it. A detached `docker logs -f` (in its own scope, see (QSCP)) mirrors its output to `runtime/container.log`, emptied first like the package's log. Waits up to 120 seconds for
`Server listening`; if the container stops or restarts first, or the time runs out, prints the log, removes the
container and fails.

### (TRDE) local-run.sh main flow

1. Container mode without `docker` on the PATH fails before anything is stopped.
2. The requested mode already runs completely → says so and exits without building, unless `--force-restart`.
3. Container mode and a container named `plora-id` exists that this script did not start → fails before
   stopping anything.
4. Stops whatever runs (package, container, or what is left of a failed run), then builds and starts the
   requested mode.

## (UXEN) build-scripts/env/build.env.example

The script settings, committed without values: `DOCKER_REGISTRY`, `DOCKER_REGISTRY_USER`,
`DOCKER_REGISTRY_PASSWORD` (publish.sh only), `PACKAGE_MIRROR`, `IMAGE_MIRROR` (the CI runner sets them; unset
locally) and `LOCAL_CONTAINER_NETWORK` (container mode). Comment lines other than the tag line are left out; this section explains the keys. The real files
`build.env` and `build-local.env` are git-ignored; on `dev01`, `build-local.env` sets `LOCAL_CONTAINER_NETWORK=plorat-infra_default`.

## (FCZR) build-scripts/env/app.env.example

The app's settings (Pocket ID environment variables), committed with the secrets empty. The real files `app.env`
and `app-local.env` are git-ignored. What each setting means:
[configuration.md](../service-application-specific-details/configuration.md). The `CONTAINER_` keys are read by
(QFNE).

## Dockerfile

Upstream's `docker/Dockerfile`, three stages: `frontend-builder` (`ghcr.io/voidzero-dev/vite-plus`, pnpm install
and SvelteKit build), `backend-builder` (`golang:*-alpine`, `go build` with the frontend embedded) and the runtime
image (`alpine`, port 1411 by default; plora-id sets `PORT`). The Plora changes are the package mirror, the ghcr.io
registry and the health-check timings below ([CHANGES.md](../../CHANGES.md), change 12).

### Cache mounts

Upstream's Dockerfile already uses BuildKit cache mounts, so they are kept unchanged:

| Step | Mount |
| ---- | ----- |
| pnpm install (`vp -C frontend install --frozen-lockfile --prefer-offline`) | the pnpm store, `/home/vp/.local/share/pnpm/store` (id `pocket-id-pnpm`, `sharing=locked`, owned by the `vp` user) |
| frontend build | Vite's cache (`frontend/node_modules/.vite`) and `frontend/.svelte-kit` |
| `go mod download` and `go build` | the Go module cache `/go/pkg/mod` and the build cache `/root/.cache/go-build` |

The mounts are not part of any layer, so the image is unchanged; when a lock file changes, only new packages are
downloaded. They live in the builder's cache and are trimmed with it by the workflows' clean up steps.

### (SEVK) Package mirror

The Dockerfile declares `ARG PACKAGE_MIRROR=` (empty). The CI runner sets it to the Nexus repositories' base URL
([registry.md](../../../../project-knowledge-base/project-specific-details/registry.md)) and `build.sh` passes it with
`--build-arg PACKAGE_MIRROR`. When it is set, the `frontend-builder` stage's pnpm install runs with
`npm_config_registry=<mirror>/npm-group/`, and the `backend-builder` stage's `go mod download` with
`GOPROXY=<mirror>/go-proxy/,direct` (`go.sum` is still checked against `sum.golang.org`). Empty (local builds),
both run exactly as upstream's.

Not mirrored ([exception](../service-application-specific-rules/service-application-exceptions.md#buildmd-alpine-packages-are-not-mirrored)):
the runtime stage's `apk add`. Docker Hub base images (`golang`, `alpine`) come through the runner's Docker Hub
mirror, and the `ghcr.io` base image through (ATHY).

### (ATHY) ghcr.io base image through Nexus

The `frontend-builder` stage's base image is `${GHCR_REGISTRY}/voidzero-dev/vite-plus:1.4.0`; `GHCR_REGISTRY`
defaults to `ghcr.io`. Docker's registry mirror only covers Docker Hub, so the CI runner's `IMAGE_MIRROR` (the Nexus
Docker group, which includes the ghcr.io proxy) is passed as `--build-arg GHCR_REGISTRY=$IMAGE_MIRROR`. Unset
(local builds), the image comes from ghcr.io. It is the same image either way.

### (HZQB) Health check

`HEALTHCHECK --interval=30s --timeout=10s --start-period=120s --retries=3 CMD ["/app/pocket-id", "healthcheck"]`:
the guidelines' fixed timings ([build.md](../../../../project-guidelines/build.md#what-a-build-produces)); upstream
used 90 s / 5 s / 10 s / 3. `pocket-id healthcheck` calls `GET /healthz`, which answers 204.

### (GIGN) .dockerignore entries

Added at the end of upstream's `.dockerignore`: `/build` (the binary `build.sh` writes), `/build-scripts` (its
git-ignored env files hold secrets) and `/documents`. The Dockerfile copies none of them; this only keeps them out
of the build context.

## (RPMI) .gitignore entries

Added at the end of upstream's root `.gitignore`: `/build/` (the binary and its `data/`), the real env files
`/build-scripts/env/*.env` (the `*.example` templates stay tracked) and `/build-scripts/runtime/`.
