# plora-id: exceptions to the project guidelines

Where plora-id differs from the project guidelines in `../../../../project-guidelines/` (see `project-guidelines-root.md` section 4). Each
entry overrides the named rule, for plora-id only. plora-id is a fork of Pocket ID, so most entries keep
upstream's way of doing things where changing it would make every upstream merge harder.

## project-guidelines-root.md: AGENTS.md holds no upstream text

- **Overrides:** [project-guidelines-root.md, section 4](../../../../project-guidelines/project-guidelines-root.md#4-service-and-application-rules-details-and-exceptions)
  ("Forks": the import block goes at the top of the original project's `AGENTS.md`, and the original content
  below stays as it is).
- **Instead:** `AGENTS.md` holds only the import block, the one sentence and a short note on the service. Upstream
  Pocket ID's `AGENTS.md` text is moved, unchanged, to
  [upstream-pocket-id-agent-notes.md](../service-application-specific-details/upstream-pocket-id-agent-notes.md).
- **Why:** the user wants the entry file clean, built only from the project guidelines. An upstream merge that
  changes `AGENTS.md` now conflicts; the conflict is resolved by keeping plora-id's `AGENTS.md` and carrying
  upstream's edits into the moved file ([CHANGES.md](../../CHANGES.md), change 11).
- **Date:** 2026-12-04.

## build.md: the package is a Go binary built inside Docker

- **Overrides:** [build.md, build.sh](../../../../project-guidelines/build.md#buildsh) (`package` invokes the
  native build tools) and [local-run.sh](../../../../project-guidelines/build.md#local-runsh), package mode (the
  backend runs on its own and each frontend through its dev server).
- **Instead:** `build-scripts/build.sh package` builds the SvelteKit frontend and Pocket ID's Go binary (the
  frontend embedded in it) inside Docker, from the Dockerfile's `backend-builder` stage, and copies the binary to
  `build/plora-id` (git-ignored). `local-run.sh package` runs that one binary, with no frontend dev server; its
  start check waits for Pocket ID's log line `Server listening`. `build.sh image` builds the package first, as
  build.md asks, but the image is built from the Dockerfile (whose stages reuse the package build's cached
  layers), not from the copied binary.
- **Why:** the host needs neither Go nor pnpm, the binary is built exactly as in the image, and upstream embeds
  its frontend in the binary.
- **Date:** 2026-12-01; package mode without a dev server recorded 2026-12-04.

## monolith.md and spring-boot.md: upstream layout and stack

- **Overrides:** [monolith.md](../../../../project-guidelines/monolith.md) (service layout, `<service>-backend` and
  `<app>-frontend` folders, recommended stacks) and [spring-boot.md](../../../../project-guidelines/spring/spring-boot.md).
- **Instead:** upstream Pocket ID's layout and stack stay as they are: `backend/` (Go), `frontend/` (SvelteKit),
  `email-templates/`, `tests/`, `docker/` at the repository root.
- **Why:** it is a fork; moving upstream's folders would make every upstream merge a conflict.
- **Date:** 2026-12-01.

## versioning.md: upstream version numbers stay

- **Overrides:** [versioning.md, The VERSION file is the single source](../../../../project-guidelines/versioning.md#the-version-file-is-the-single-source)
  ("the only place a version is written"; npm `version` fields left at `0.0.0`).
- **Instead:** `VERSION` is the release version of plora-id, used for image tags, OCI labels and `v<version>` git
  tags. Upstream's `.version` file (`2.19.3`, compiled into the binary and shown in the admin UI as Pocket ID's
  version) and the `version` fields in upstream's `package.json` files are left as upstream has them. The
  repository also carries upstream's own `v*` tags (`v2.19.3`, ...); they don't match `yyyy.mm.dd.N`, so the
  version tooling (bump-version.sh, the build workflow's backstop) ignores them.
- **Why:** they tell which Pocket ID release the fork is based on, and changing them would conflict with every
  upstream merge.
- **Date:** 2026-12-01.

## build.md: Alpine packages are not mirrored

- **Overrides:** [build.md, build.sh](../../../../project-guidelines/build.md#buildsh) and
  [github-deployment.md, The build workflow](../../../../project-guidelines/github-deployment.md#the-build-workflow)
  ("Package mirror": a CI build downloads its packages through the team's package mirror).
- **Instead:** the runtime stage's Alpine packages (`apk add`) come from Alpine's servers, also in CI builds.
- **Why:** Nexus has no Alpine (apk) proxy set up. The cache mounts keep repeated downloads low.
- **Date:** 2026-12-01.

## release-deploy.md: health URL answers 204

- **Overrides:** [release-deploy.md, Deploying an image](../../../../project-guidelines/release-deploy.md#deploying-an-image),
  step 5, and [github-deployment.md, The deploy workflow](../../../../project-guidelines/github-deployment.md#the-deploy-workflow),
  step 6 ("the health URL answers 200"), and the project's
  [deploy target](../../../../project-knowledge-base/project-specific-rules/deploy-target.md) rule that the health
  check accepts `200`.
- **Instead:** the deploy checks Pocket ID's health endpoint `https://id.plora.pro/healthz` and accepts **200 or
  204** (`HEALTH_CODES: "200|204"`).
- **Why:** `/healthz` is upstream's health endpoint; it answers 204 No Content when healthy.
- **Date:** 2026-12-01; moved to the new template 2026-12-04.

## documentation.md: Plora changes in upstream code

- **Overrides:** [documentation.md, One-line comments with a doc tag](../../../../project-guidelines/documentation.md#one-line-comments-with-a-doc-tag)
  and [Documentation lives outside the code](../../../../project-guidelines/documentation.md#documentation-lives-outside-the-code).
- **Instead:** upstream's own code keeps its comment style. A Plora change inside upstream code is marked with a
  comment starting `Plora change` that points to `CHANGES.md` and names the change (for example
  `// Plora change, see CHANGES.md ("Numeric login codes")`); a few markers on new files or larger blocks run over
  several lines to explain the change. It is documented in `CHANGES.md`, not in `documents/code-docs/`. Files
  that can't hold comments (`frontend/messages/en.json`) and regenerated files (the email templates under
  `backend/resources/`) have no markers, and neither have plain renames (change 7's class rename `font-gloock` to
  `font-heading` in the Svelte pages and the header); CHANGES.md lists them. The service's own files (build scripts,
  workflows, the Dockerfile's `PACKAGE_MIRROR`, `GHCR_REGISTRY` and `HEALTHCHECK` lines) follow documentation.md: one-line
  tagged comments, documented in `documents/code-docs/`.
- **Why:** CHANGES.md is the list to replay on every upstream upgrade; one place for all of it keeps that safe.
- **Date:** 2026-12-01.

## agents-guidelines.md: one commit keeps an AI trailer

- **Overrides:** [agents-guidelines.md, 7. Version Control](../../../../project-guidelines/agents-guidelines.md#7-version-control)
  ("No AI Mention in Commits").
- **Instead:** commit `36237b5c` (2026-12-01, pull request #5) keeps its `Co-Authored-By` trailer; history is not
  rewritten. Every other plora-id commit follows the rule (upstream Pocket ID's own commits are upstream's).
- **Why:** it is on the protected `main` with release tags after it; rewriting it would need a ruleset bypass and
  would move those tags. The user chose to keep it.
- **Date:** 2026-12-01.
