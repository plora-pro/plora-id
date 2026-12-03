# (UKNX) .github/workflows/plora-id-deploy.yml

Deploys a release to the Dokploy compose service **Plora ID** on `dc101`. Written from
[the deploy workflow](../../../../project-guidelines/github-deployment.md#the-deploy-workflow)'s steps for the
project's [deploy target](../../../../project-knowledge-base/project-specific-rules/deploy-target.md), with the
health codes of the
[exception](../service-application-specific-rules/service-application-exceptions.md#release-deploymd-health-url-answers-204).
Another service deploying to Dokploy may start from it, changing the four job `env` values below.
The service itself: [deployment.md](../service-application-specific-details/deployment.md).

| Started by | Deploys |
| ---------- | ------- |
| `workflow_dispatch` (**Run workflow**), with an optional `version` input | that version (an older one rolls back); **empty = the version in main's `VERSION`** |

Nothing else starts it: a merge releases an image but never deploys it.

- **Job:** `deploy`, runner `[self-hosted, dokploy]`, `contents: read` (it pushes images, never git tags),
  90-minute timeout. **Concurrency:** `plora-id-deploy`, not cancelled: deploys run one at a time.
- **Service settings** (job `env`): `DOKPLOY_COMPOSE_ID` (`A8hEAAI0pIOtCMfzSK31D`), `DOKPLOY_APP_NAME`
  (`plora-id-qpf1ar`, the prefix of the service's container names), `HEALTH_URL`
  (`https://id.plora.pro/healthz`, the public address) and `HEALTH_CODES` (`200|204`).
- **Runner settings it needs:** `DOCKER_REGISTRY`, `DOCKER_REGISTRY_USER`, `DOCKER_REGISTRY_PASSWORD`,
  `DOKPLOY_URL`, `DOKPLOY_API_KEY` ([github.md](../../../../project-knowledge-base/project-specific-details/github.md)).
- It never backs up or restores the database.

## (ONBX) Version step

The `version` input, or main's `VERSION` read strictly; fails unless it is `yyyy.mm.dd.N` with a real date and the
runner provides the five settings above. Masks the API key and outputs `version` and `image`
(`$DOCKER_REGISTRY/plora-id`).

## (EDRM) Log in to registry step

`docker login` with the runner's login, into the job's own `DOCKER_CONFIG`: pushing `latest` needs it.

## (BMSP) Registry check step

`docker manifest inspect --insecure <image>:<version>`: found → `exists=true`; "no such manifest" →
`exists=false`; anything else fails.

## (PQZM) Build missing image step

Only when the registry lacks the version: checks out `v<version>` if that tag exists, else requires main's
`VERSION` to be that version (otherwise fails: nothing to build from). Runs `build-scripts/build.sh image` and
`build-scripts/publish.sh`. Never creates git tags. Tags up to `v2026.12.03.17` hold the older build scripts
(no `image` mode, no `publish.sh`), so a missing image of those versions can't be rebuilt; their images are in
the registry from their release.

## (XBTE) Point latest step

Pulls `<image>:<version>` unless it is already local, tags it `latest` and pushes that. Only the deploy moves
`latest`, so `latest` is the deployed version, and a rollback moves it back.

## (QTFL) Last deployment step

`GET <DOKPLOY_URL>/api/deployment.allByCompose?composeId=<id>` (header `x-api-key`): outputs the newest deployment's
`deploymentId` by `createdAt`, or empty, so the wait step can tell the new one apart.

## (VNSG) Stop the old release step

`POST /api/compose.stop` (Dokploy runs `docker compose stop`, which waits for the service's `stop_grace_period`),
then polls `GET /api/docker.getContainersByAppNameMatch?appName=<app name>&appType=docker-compose` every 5 seconds
until no container of the service runs; fails after 3 minutes. This is the "scale to 0, wait" of
[deploying an image](../../../../project-guidelines/release-deploy.md#deploying-an-image), step 4: old and new
releases never run side by side.

## (HHZD) Redeploy step

`POST /api/compose.deploy` with the compose ID. Dokploy queues a deployment that pulls `latest`
(`pull_policy: always`) and recreates the containers. It only starts the deployment.

## (LYSS) Wait for deployment step

Polls the deployment list every 10 seconds for up to 10 minutes (the 75-second stop timeout plus the health
check's 240 seconds, with a margin): a new deployment `done` → pass; any other final status → fail with Dokploy's
`errorMessage`; no finished new one in time → fail.

## (LFYZ) Check the app is running step

One probe: `HEALTH_URL` must answer one of `HEALTH_CODES`, and every container of the service (by app name) must
be `running` with `(healthy)` in its status (the image's `HEALTHCHECK`). A container in any state other than
`running` or `created` fails at once; a Dokploy API error counts as "not yet". Repeats every 10 seconds for up to
6 minutes (at least the 240 seconds the health check may take, with a margin); after the first success it waits
60 seconds and probes again, so an app that starts and then crashes still fails.

## (ZVQN) Clean up step

Always runs, with the same commands as the build's (XPZI) ([plora-id-build.md](plora-id-build.md#xpzi-clean-up-step)).
