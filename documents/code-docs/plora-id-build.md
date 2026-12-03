# (ONWC) .github/workflows/plora-id-build.yml

The build and release pipeline, from the template in
[github-deployment.md](../../../../project-guidelines/github-deployment.md#the-build-workflow) with `<service>` =
`plora-id` and the runner label `dokploy`, with only the doc tags added. It implements the
[pull request build](../../../../project-guidelines/release-deploy.md#pull-request-build) and the
[release](../../../../project-guidelines/release-deploy.md#release-after-the-merge).

| Event | Does |
| ----- | ---- |
| pull request into `main` | version backstop and `build.sh image`; publishes nothing |
| push to `main` (every merge) | version backstop, registry check, `build.sh image` and push through `publish.sh` when needed, tag `v<version>` |
| `workflow_dispatch` | like a push; may rerun a released version (see (FPGZ)) |

- **Job:** `build` (required by the branch ruleset by that name), runner `[self-hosted, dokploy]` (fork pull
  requests: `ubuntu-latest`, failed on purpose), `contents: write` for the tag, 60-minute timeout.
- **Concurrency:** `plora-id-build-<PR number or ref>`, cancelling: a new commit cancels its own pull request's
  build; pull request builds never cancel a release.
- **Runner settings it needs:** `DOCKER_REGISTRY`, `DOCKER_REGISTRY_USER`, `DOCKER_REGISTRY_PASSWORD`,
  `PACKAGE_MIRROR`, `IMAGE_MIRROR` ([github.md](../../../../project-knowledge-base/project-specific-details/github.md)).
- Never deploys and never pushes `latest`.

## (FPGZ) skip_if_present input

Manual runs only, default on: a version already in the registry is not built again. Off: it is rebuilt and
pushed over (`publish.sh --force-push`), with a large warning in the log, an annotation and the run summary. A
manual run of a released version keeps its tag where it is.

## (ZESU) Refuse fork pull request step

Fails a pull request from a fork on purpose (a skipped job would count as passed): its code never runs on the
self-hosted runner. A maintainer pushes the branch into the repository instead.

## (MILZ) Version step

Reads `VERSION` strictly; fails if the tag `v<version>` exists (except on a manual run, which outputs
`released=true`) or if `N` is not above the newest `v*` tag matching `yyyy.mm.dd.N` (upstream's own `v2.19.3`-style
tags are ignored). Outputs `version`, `publish` (not a pull request and on `main`), `released` and `image`
(`$DOCKER_REGISTRY/plora-id`).

## (LRRD) Registry check step

Publishing runs only: `docker manifest inspect --insecure <image>:<version>`. Found → `build=false` (or `true` with
the overwrite warning when `skip_if_present` is off); "no such manifest" → `build=true`; anything else fails.

## (RCWE) Build step

`build-scripts/build.sh image` ([build.md](build.md#kghk-build-scriptsbuildsh)), on pull requests always, on
publishing runs only when (LRRD) says so.

## (KMDQ) Push image step

`build-scripts/publish.sh` ([build.md](build.md#mftu-build-scriptspublishsh)), which logs in with the runner's
login and pushes `<image>:<version>`; `--force-push` only on a manual run with `skip_if_present` off.

## (TCAH) Tag release step

Publishing runs of a new version: the annotated tag `v<version>` on the built commit, tagger
`github-actions[bot]`, pushed with the job's token passed as an HTTP header for that one command.

## (XPZI) Clean up step

Always runs: logs out, deletes the Docker config folder, removes stopped containers, every `plora-id` image,
dangling images and unused volumes, and trims the build cache to 7 days and 20 GB; base images and the layer cache
stay for the next build.
