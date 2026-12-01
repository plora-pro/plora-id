# (ONWC) .github/workflows/plora-id-build.yml

The build and release pipeline, from the `project-guidelines/project-generic-rules/github-deployment.md` template with `<project>` =
`plora-id`. The build itself is `build-scripts/build.sh` ([build.md](build.md)).

| Started by | Builds | Publishes |
| ---------- | ------ | --------- |
| `pull_request` into `main` (every new commit) | yes | no: the image stays on the runner and is cleaned up |
| `push` to `main` (every merge) | unless the registry already has the version | image `<registry>/plora-id:<version>` (not `latest`: only the deploy moves it), then git tag `v<version>`. It never deploys |
| `workflow_dispatch` | as for its branch; on `main`, a version already in the registry only when `skip_if_present` is off ([FPGZ](#fpgz-skip_if_present-input)) | only on `main`; the git tag only if it doesn't exist yet |

- **Job:** `build` (required by the branch ruleset under that name). Runner `[self-hosted, dokploy]`; fork pull
  requests get `ubuntu-latest` and are refused (step ZESU).
- **Permissions:** `contents: write`, for the release tag only.
- **Concurrency:** group `plora-id-build-<PR number or ref>`, cancelling the older run: a new commit cancels
  its own pull request's build; pull request builds never cancel a release.
- **Registry login** from the runner's `DOCKER_REGISTRY` (Nexus `docker-hosted`, `192.168.0.101:11783`), `DOCKER_REGISTRY_USER` and `DOCKER_REGISTRY_PASSWORD`;
  `DOCKER_CONFIG` is the job's temp folder.
- The runner has no Go or Node: `build.sh` builds everything inside Docker (upstream's `docker/Dockerfile`, see
  [build.md](build.md)). It builds the server binary first (the Dockerfile's `backend-builder` stage), then the
  image, whose stages reuse that build's cached layers.

## (FPGZ) skip_if_present input

A checkbox on **Run workflow** (`workflow_dispatch` only), **on by default**. Pushes and pull requests behave as if it
were on. It decides what a manual run on `main` does when the registry already has `<version>` (decided 2026-12-01):

| `skip_if_present` | Image `<version>` in the registry | Image missing |
| ----------------- | --------------------------------- | ------------- |
| on (default) | nothing is built or pushed; the run passes with a notice | built and pushed |
| off | **rebuilt and pushed over it**, with a large warning in the log, as a `::warning::` annotation and in the run summary | built and pushed |

The release tag is never moved: if `v<version>` already exists it stays on its commit. When an overwrite builds a
different commit than the tag's, the warning says that the image no longer matches its tag. No build deploys; run
the deploy workflow afterwards to put the new image on the server.

## (ZESU) Refuse fork pull request step

Runs only for pull requests from forks and fails them on purpose: a job skipped with `if:` would count as a passed
required check. A maintainer pushes such a branch into the repository and opens the pull request from there.

## (MILZ) Version step

The release backstop: `VERSION` must match `yyyy.mm.dd.N`, the tag `v<version>` must not exist, and `N` must be
greater than the newest `v*` tag's. Exception: on a `workflow_dispatch` run an existing tag is allowed; the version is
then **released** (`released=true`, with a notice naming the tag's commit) and the `N` check is skipped. Pushes and
pull requests still fail with "tag v<version> already exists: bump VERSION". Computes `publish` (true only for a
non-pull-request run on `main`), `released` and, when publishing, `image` (`$DOCKER_REGISTRY/plora-id`).

## (LRRD) Registry check step

Publishing runs only. Outputs `build`, which the Build and Push image steps follow.
`docker manifest inspect --insecure <image>:<version>`:

- **found**, `skip_if_present` on (always for pushes) → `build=false`: build and push are skipped, with a notice and
  a summary line; the tag is still created if it is new (a re-run after a failed tag is safe);
- **found**, `skip_if_present` off → `build=true`, with the overwrite warning described in
  [FPGZ](#fpgz-skip_if_present-input);
- **"no such manifest"** → `build=true`;
- **any other error** fails the run.

The Build step runs for every non-publishing run (pull requests, manual runs on other branches) and when `build=true`.

## (TCAH) Tag release step

Publishing runs only, and only when the Version step found no `v<version>` tag (`released` is not `true`), after
the image is in the registry: an annotated tag `v<version>` on the built commit, tagger
`github-actions[bot]`, pushed with the job's `GITHUB_TOKEN` passed as an HTTP header for that one command.

## (XPZI) Clean up step

Always runs, also after a failure or cancellation. It removes what the run made and keeps what the next build can
reuse (decided 2026-11-30, to stop every build starting from nothing):

1. logs out of the registry and deletes the Docker config folder;
2. removes stopped containers (`docker container prune -f`);
3. removes every `plora-id` image, local or registry-named, and then dangling images;
4. removes unused volumes (`docker volume prune -af`);
5. trims the build cache: entries unused for 7 days go (`docker builder prune --filter until=168h`), then the rest is
   capped at 20 GB (`--max-used-space 20GB`, or `--keep-storage 20GB` on an older Docker CLI);
6. prints `docker system df`.

The base images (`voidzero-dev/vite-plus` through the Nexus ghcr.io proxy, `golang:*-alpine`, `alpine`) and the layer cache stay on the
runner's own Docker engine, so the next build reuses every unchanged step, the pnpm install and `go mod download`
included while the lock files are unchanged. Fork pull requests never run
on this runner, so only this organisation's own branches share the cache.
