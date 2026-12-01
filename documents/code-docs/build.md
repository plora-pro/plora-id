# Build and version

How plora-id is versioned, built and run locally, following `project-guidelines/project-generic-rules/build-deploy.md` with the exceptions in
[service-application-exceptions.md](../service-application-specific-rules/service-application-exceptions.md) (mainly: `build.sh jar` builds Pocket ID's Go binary inside Docker). The Dockerfile
is upstream's `docker/Dockerfile`.

The release version is in `VERSION` at the repository root (`yyyy.mm.dd.N`). Upstream's `.version` (`2.19.3`, the
Pocket ID version compiled into the binary) and the `package.json` versions stay as upstream has them.

## (JDLH) build-scripts/bump-version.sh

Writes the next release version to `VERSION`. It does not commit. Copied from webzfs.

1. `git fetch origin main --tags`; fails if that fails.
2. Takes the higher `N` of main's `VERSION` (`git show origin/main:VERSION`) and the newest `v*` tag matching
   `yyyy.mm.dd.N`; neither exists → `N` is 0. Upstream's own tags (`v2.19.3`, ...) don't match the format and are
   ignored. A malformed `VERSION` on main fails the script.
3. Writes today's UTC date and `N + 1`, and prints main's version, the newest tag, and the old and new `VERSION`.

Running it twice on the same day gives the same version: it counts from main, not from the local `VERSION`.

## (KGHK) build-scripts/build.sh

The one place that knows how plora-id is built. Reads `VERSION` and fails if it is missing or not `yyyy.mm.dd.N`.
Needs only Docker: Node, pnpm and Go run inside the image build. Never pushes, tags, changes `VERSION` or runs
anything it builds.

| Command | Does |
| ------- | ---- |
| `build-scripts/build.sh jar` | the server binary only, into `build/plora-id` |
| `build-scripts/build.sh` | the server binary as above, then the Docker image `plora-id:<version>` |

Any other argument fails. So does a missing `docker`.

**The binary:** deletes and recreates `build/`, then builds the Dockerfile's `backend-builder` stage (which
builds the frontend first and embeds it) with `--provenance=false` and the mirror arguments below, writing the stage's
image ID to `build/.builder-id` (`--iidfile`) instead of tagging it. It copies `/build/pocket-id` out of a
container created from that image into `build/plora-id`, then removes the container and the untagged stage image
on exit (the layer cache stays). Fails if the binary isn't there afterwards.

**The image:** `docker build --pull --provenance=false <mirror arguments> -f docker/Dockerfile .` with the
labels `org.opencontainers.image.version` (the version), `org.opencontainers.image.revision` (the commit, `unknown`
outside git) and `org.opencontainers.image.source` (`https://github.com/plora-pro/plora-id`), tagged
`plora-id:<version>`. Its stages reuse the binary build's cached layers.

**Mirror arguments,** the same for both builds: `--build-arg PACKAGE_MIRROR` is passed without a value, so Docker
takes it from the environment (see [SEVK](#sevk-package-mirror)); when `IMAGE_MIRROR` is set, also
`--build-arg GHCR_REGISTRY=$IMAGE_MIRROR` (see [ATHY](#athy-ghcrio-base-image-through-nexus)). Both variables are
set on the CI runner and unset locally, where everything comes from the public servers.
The image's `HEALTHCHECK` is upstream's: `/app/pocket-id healthcheck` every 90 seconds, which calls `GET /healthz`
(answers 204).

## Dockerfile

Upstream's `docker/Dockerfile`, three stages: `frontend-builder` (`ghcr.io/voidzero-dev/vite-plus`, pnpm install
and SvelteKit build), `backend-builder` (`golang:*-alpine`, `go build` with the frontend embedded) and the runtime
image (`alpine`, port 1411 by default; plora-id sets `PORT`). The only Plora changes are the package mirror and
the ghcr.io registry below (CHANGES.md, change 12).

### Cache mounts

Upstream's Dockerfile already uses BuildKit cache mounts, so they are kept unchanged:

| Step | Mount |
| ---- | ----- |
| pnpm install (`vp -C frontend install --frozen-lockfile --prefer-offline`) | the pnpm store, `/home/vp/.local/share/pnpm/store` (id `pocket-id-pnpm`, `sharing=locked`, owned by the `vp` user) |
| frontend build | Vite's cache (`frontend/node_modules/.vite`) and `frontend/.svelte-kit` |
| `go mod download` and `go build` | the Go module cache `/go/pkg/mod` and the build cache `/root/.cache/go-build` |

The mounts are not part of any layer, so the image is unchanged; when a lock file changes, only new packages are
downloaded. They live in the runner's build cache and are trimmed with it by the workflows' clean up steps.

### (SEVK) Package mirror

The Dockerfile declares `ARG PACKAGE_MIRROR=` (empty) and the `frontend-builder` stage takes it. The CI runner sets
it to the base URL of the Nexus repositories (`http://192.168.0.101:11781/repository`) and `build.sh` passes it with
`--build-arg PACKAGE_MIRROR`. When it is set, the pnpm install runs with
`npm_config_registry=<mirror>/npm-group/` (pnpm reads the registry from that variable), so npm packages come
from Nexus over plain HTTP on the LAN. Nexus proxies npmjs, and `pnpm-lock.yaml` holds only integrity hashes (no
registry URLs), so the packages and the image are the same. The `backend-builder` stage takes it too: its
`go mod download` runs with `GOPROXY=<mirror>/go-proxy/,direct` (Nexus proxies `proxy.golang.org`; `go.sum` is
still checked against `sum.golang.org`). Empty or unset (local builds), both run exactly as upstream's.

Not mirrored (see [service-application-exceptions.md](../service-application-specific-rules/service-application-exceptions.md#build-deploymd-alpine-packages-are-not-mirrored)): the runtime stage's `apk add` (Alpine's servers). Docker Hub base
images (`golang`, `alpine`) come through the runner's Docker Hub mirror, and the `ghcr.io` base image through
(ATHY).

### (ATHY) ghcr.io base image through Nexus

The `frontend-builder` stage's base image is `${GHCR_REGISTRY}/voidzero-dev/vite-plus:1.4.0`; the build argument
`GHCR_REGISTRY` defaults to `ghcr.io`. Docker's registry mirror only covers Docker Hub, so ghcr.io images need their
registry in the image name. The CI runner sets `IMAGE_MIRROR=192.168.0.101:11782` (the Nexus docker group, which
holds the `ghcr-proxy` repository), and `build.sh` passes it as `--build-arg GHCR_REGISTRY=$IMAGE_MIRROR`; the
runner's Docker engine already allows that plain-HTTP registry. Unset (local builds), the image comes from ghcr.io
as upstream's does. It is the same image either way: Nexus only caches it.

### (GIGN) .dockerignore entries

Added at the end of upstream's `.dockerignore`: `/build` (the binary `build.sh` writes before building the image),
`/build-scripts` (its git-ignored `local-container.env` holds secrets) and `/documents`. The Dockerfile copies none
of them; this only keeps them out of the build context.

## (RQKC) build-scripts/local-run.sh

Runs plora-id locally. Agents always use it to run the service. Port **5222** in both modes (the
`PORT` in `local-container.env`), so only one runs at a time; it fails if the port is taken.

| Command | Runs |
| ------- | ---- |
| `build-scripts/local-run.sh` | `build/plora-id` in the background |
| `build-scripts/local-run.sh container` | a Docker container from a freshly built image |

**Without an argument:**

1. Fails if `local-container.env` is missing. If `build/plora-id` is missing, runs `build.sh jar` first.
2. If `local-run.pid` names a running process whose executable is `build/plora-id`, stops it (`kill`, then
   `kill -9` after 30 seconds); fails if it can't. A PID that now belongs to another program (a stale pid file whose
   number was reused) is left alone.
3. Starts the binary in `build/` (so Pocket ID's `data/` stays in the git-ignored folder), with the variables from
   `local-container.env` read line by line (`KEY=value`, as `docker --env-file` reads them: no quoting, and not
   sourced, so values may hold spaces), detached from the terminal (`setsid nohup`).
4. Writes its PID to `local-run.pid` and its output to `local-run.log` (overwritten on each run).

**With `container`:**

1. Reads and validates `VERSION`, runs `build.sh` (binary and image `plora-id:<version>`).
2. Stops an existing container named `plora-id` gracefully (`docker stop -t 30`: Pocket ID allows one instance per
   database, and a killed one leaves its registration behind for about two minutes), then removes it. Also stops
   a running binary.
3. Runs a new one: name `plora-id`, `--restart unless-stopped`, `-p 5222:5222`, network `gps-tracker_default`
   (the support services: Postgres, Mailpit), `--env-file local-container.env`, with `DB_CONNECTION_STRING`'s host
   `localhost` replaced by `postgres` and `SMTP_HOST=gps-mailpit`.

**Start check:** waits up to 120 seconds for Pocket ID's `Server listening` line, in `local-run.log` or in
`docker logs`. The container's logs are captured into a variable and searched, not piped into `grep -q`: grep
quitting at the first match would fail the pipe under `pipefail`. A crashed container still shows `Running=true`
while `unless-stopped` restarts it, so the check also requires `Restarting=false`.

- The process exits first, or the container stops or restarts → prints the app's errors (lines with `ERR`, `WRN`,
  `panic` or `error=`, else the last 40 lines) and fails; a failed process also removes the pid file.
- No line within 120 seconds → prints the output and fails, leaving the process or container running.
- A failed build, or an old process or container that can't be removed → fails with what went wrong.

## (FCZR) build-scripts/local-container.env.example

The app's environment for local runs, in both modes. Committed without secrets; copy it to `local-container.env`
(git-ignored) and fill in `ENCRYPTION_KEY`, `STATIC_API_KEY` and the database password. What each setting means:
[README.md](../../README.md), section "Configuration". In container mode, local-run.sh overrides the Postgres and
Mailpit hosts with their Docker names (see (RQKC)). The file has no comments besides its tag line: docker's
`--env-file`, and local-run.sh, would not take a comment after a value.

## (RPMI) .gitignore entries

Added at the end of upstream's root `.gitignore`: `/build/` (the binary and its `data/`), `local-run.pid`,
`local-run.log` and `local-container.env` in `build-scripts/`.
