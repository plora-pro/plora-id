# plora-id: exceptions to the project guidelines

Where plora-id differs from the gps-tracker project guidelines in `../../../../project-guidelines/` (see `project-guidelines-root.md` section 4). Each
entry overrides the named rule, for plora-id only. plora-id is a fork of Pocket ID, so most entries keep
upstream's way of doing things where changing it would make every upstream merge harder.

## build-deploy.md: build.sh `jar` builds inside Docker

- **Overrides:** [build-deploy.md, build.sh](../../../../project-guidelines/project-generic-rules/build-deploy.md#buildsh)
  (`build.sh jar` builds the frontend apps and the backend binary with their own tools, no Docker image).
- **Instead:** `build-scripts/build.sh jar` builds the SvelteKit frontend and Pocket ID's Go binary (the frontend
  embedded in it) inside Docker, from the Dockerfile's `backend-builder` stage, and copies the binary to
  `build/plora-id` (git-ignored). `local-run.sh`'s start check waits for Pocket ID's log line `Server listening`.
- **Why:** the host needs neither Go nor pnpm, and the binary is built exactly as in the image.
- **Date:** 2026-12-01.

## monolith.md and spring-boot.md: upstream layout and stack

- **Overrides:** [monolith.md](../../../../project-guidelines/project-generic-rules/monolith.md) (service layout, `<service>-backend` and
  `<app>-frontend` folders, recommended stacks) and [spring-boot.md](../../../../project-guidelines/project-generic-rules/spring-boot.md).
- **Instead:** upstream Pocket ID's layout and stack stay as they are: `backend/` (Go), `frontend/` (SvelteKit),
  `email-templates/`, `tests/`, `docker/` at the repository root.
- **Why:** it is a fork; moving upstream's folders would make every upstream merge a conflict.
- **Date:** 2026-12-01.

## build-deploy.md: local-run.sh container mode stops the old container gracefully

- **Overrides:** [build-deploy.md, local-run.sh](../../../../project-guidelines/project-generic-rules/build-deploy.md#local-runsh), container mode
  step 2 ("If a container of the service already exists, it kills it and removes it").
- **Instead:** `local-run.sh container` stops an existing `plora-id` container with `docker stop -t 30` before
  removing it, and also stops a binary started by `local-run.sh` (both use port 5222).
- **Why:** Pocket ID allows one running instance per database; a killed container leaves its registration behind
  and the new one refuses to start for about two minutes. Binary and container share the port and the database.
- **Date:** 2026-12-01.

## build-deploy.md: upstream version numbers stay

- **Overrides:** [build-deploy.md, The VERSION file is the single source](../../../../project-guidelines/project-generic-rules/build-deploy.md#the-version-file-is-the-single-source)
  ("the only place a version is written"; npm `version` fields left at `0.0.0`).
- **Instead:** `VERSION` is the release version of plora-id, used for image tags, OCI labels and `v<version>` git
  tags. Upstream's `.version` file (`2.19.3`, compiled into the binary and shown in the admin UI as Pocket ID's
  version) and the `version` fields in upstream's `package.json` files are left as upstream has them. The
  repository also carries upstream's own `v*` tags (`v2.19.3`, ...); they don't match `yyyy.mm.dd.N`, so the
  version tooling (bump-version.sh, the build workflow's backstop) ignores them.
- **Why:** they tell which Pocket ID release the fork is based on, and changing them would conflict with every
  upstream merge.
- **Date:** 2026-12-01.

## build-deploy.md: Alpine packages are not mirrored

- **Overrides:** [build-deploy.md, build.sh](../../../../project-guidelines/project-generic-rules/build-deploy.md#buildsh) and
  [github-deployment.md, The build workflow](../../../../project-guidelines/project-generic-rules/github-deployment.md#the-build-workflow)
  ("Package mirror": a CI build downloads its packages through the team's package mirror).
- **Instead:** the runtime stage's Alpine packages (`apk add`) come from Alpine's servers, also in CI builds.
- **Why:** Nexus has no Alpine (apk) proxy set up. The cache mounts keep repeated downloads low.
- **Date:** 2026-12-01.

## github-deployment.md: deploy app check

- **Overrides:** [github-deployment.md, The deploy workflow](../../../../project-guidelines/project-generic-rules/github-deployment.md#the-deploy-workflow)
  ("the app's LAN URL must answer 200 or a redirect", and the template's `first` container of the service).
- **Instead:** `APP_URL` is Pocket ID's health endpoint `http://192.168.0.101:11784/healthz`, which answers
  **204** when healthy; the check accepts 200 or 204. The check picks the app container by name (compose service `plora-id`, container name
  ending in `-plora-id-<n>`) instead of the first one in the list.
- **Why:** `/healthz` is upstream's health endpoint and returns no content; the service has had more than one
  container (a database and a Mailpit, both gone since 2026-12-01), and the first container in Dokploy's list may not
  be the app.
- **Date:** 2026-12-01.

## documentation.md: Plora changes in upstream code

- **Overrides:** [documentation.md, One-line comments with a doc tag](../../../../project-guidelines/project-generic-rules/documentation.md#one-line-comments-with-a-doc-tag)
  and [Documentation lives outside the code](../../../../project-guidelines/project-generic-rules/documentation.md#documentation-lives-outside-the-code).
- **Instead:** upstream's own code keeps its comment style. A Plora change inside upstream code is marked with a
  comment starting `Plora change` that points to `CHANGES.md` and names the change (for example
  `// Plora change, see CHANGES.md ("Numeric login codes")`); a few markers on new files or larger blocks run over
  several lines to explain the change. It is documented in `CHANGES.md`, not in `documents/code-docs/`. Files
  that can't hold comments (`frontend/messages/en.json`) and regenerated files (the email templates under
  `backend/resources/`) have no markers, and neither have plain renames (change 7's class rename `font-gloock` to
  `font-heading` in the Svelte pages and the header); CHANGES.md lists them. The service's own files (build scripts,
  workflows, the Dockerfile's `PACKAGE_MIRROR` and `GHCR_REGISTRY` lines) follow documentation.md: one-line
  tagged comments, documented in `documents/code-docs/`.
- **Why:** CHANGES.md is the list to replay on every upstream upgrade; one place for all of it keeps that safe.
- **Date:** 2026-12-01.

## agents-guidelines.md: one commit keeps an AI trailer

- **Overrides:** [agents-guidelines.md, 7. Version Control](../../../../project-guidelines/project-generic-rules/agents-guidelines.md#7-version-control)
  ("No AI Mention in Commits").
- **Instead:** commit `36237b5c` (2026-12-01, pull request #5) keeps its `Co-Authored-By` trailer; history is not
  rewritten. Every other plora-id commit follows the rule (upstream Pocket ID's own commits are upstream's).
- **Why:** it is on the protected `main` with release tags after it; rewriting it would need a ruleset bypass and
  would move those tags. The user chose to keep it.
- **Date:** 2026-12-01.
