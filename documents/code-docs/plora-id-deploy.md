# (UKNX) .github/workflows/plora-id-deploy.yml

Deploys a release to the **Plora ID** compose service in Dokploy (project **Support Services**, compose ID
`A8hEAAI0pIOtCMfzSK31D`, app name `plora-id-qpf1ar`). From the `project-guidelines/project-generic-rules/github-deployment.md` deploy template,
with the app check adapted (see [LFYZ](#lfyz-check-the-app-is-running-step) and [service-application-exceptions.md](../service-application-specific-rules/service-application-exceptions.md#github-deploymentmd-deploy-app-check)).

| Started by | Deploys |
| ---------- | ------- |
| `workflow_dispatch` (**Run workflow**), with an optional `version` input | that version (an older one rolls back); **empty = the latest version on `main`** (its `VERSION`) |

Deploys only when started by hand (decided 2026-12-01): a merge to `main` releases an image but never deploys it.
Nothing else starts it: no build, merge or pull request.

Steps: version → registry login → registry check → build only if the image is missing → point `latest` at the
version → note the newest Dokploy deployment → redeploy → wait for it to finish → check the app is up and stays up
→ clean up.

- **Job:** `deploy`, runner `[self-hosted, dokploy]`, `contents: read` (it pushes images, never git tags),
  60-minute timeout.
- **Concurrency:** group `plora-id-deploy`, not cancelled: deploys queue and run in order.
- **Service settings** (job `env`): `DOKPLOY_COMPOSE_ID`, `DOKPLOY_APP_NAME` (prefixes the service's container
  names), `APP_CONTAINER` (the pattern that picks the app's container, `-plora-id-[0-9]+$`) and `APP_URL`
  (`http://192.168.0.101:11784/healthz`).
- **Checkout:** `main`; full history and tags, without keeping the token.
- **Runner settings it needs:** `DOCKER_REGISTRY`, `DOCKER_REGISTRY_USER`, `DOCKER_REGISTRY_PASSWORD`,
  `DOKPLOY_URL`, `DOKPLOY_API_KEY` (the runner's Dokploy Environment tab).

## The Dokploy service

The compose file is in Dokploy, not in this repository. It has one container:

| Container | Compose service | What |
| --------- | --------------- | ---- |
| `plora-id-qpf1ar-plora-id-1` | `plora-id` | the app: image `127.0.0.1:11783/plora-id:latest` (Nexus `docker-hosted`) with `pull_policy: always`, published on LAN port **11784** |

- **Public address:** **https://id.plora.pro**, through the Cloudflare tunnel **DC101** (its `cloudflared` runs on
  the Dokploy server); the route is set by DockRoute labels on the app container.
- **Database:** not in this compose. The app uses **Postgres General**, a Dokploy-managed PostgreSQL 17.12 in the
  Dokploy project **Database** (app name `postgres-general-yutyor`), reached over the external network
  `dokploy-network` at `postgres-general-yutyor:5432`: database `plora_id` (owned by `user_general`), login
  `user_general`, the shared Postgres General login (since 2026-12-01; before, its own login `user_plora_id`, now
  dropped). The server is shared: one database per app, and one login for all of them. The database started empty:
  no data was copied from the earlier local instance.
- **Email:** through **ZeptoMail** SMTP (2026-12-01): `SMTP_HOST=smtp.zeptomail.in`, `SMTP_PORT=587`,
  `SMTP_TLS=starttls`, `SMTP_USER=emailapikey`, `SMTP_PASSWORD` = the ZeptoMail Mail Agent's SMTP password (Send
  Mail token), `SMTP_FROM=id@plora.pro` (`plora.pro` is verified in ZeptoMail: its DKIM and bounce records are in
  Cloudflare DNS). Until then the service had a Mailpit container that only caught the emails.
- The app's settings (`APP_URL`, secrets, database, SMTP) are in the service's Dokploy Environment tab.

## (ONBX) Version step

Takes the `version` input, or else `VERSION` from the checked-out commit, and fails unless it matches
`yyyy.mm.dd.N` and the runner provides `DOCKER_REGISTRY`, `DOKPLOY_URL` and `DOKPLOY_API_KEY`. Masks the API key in
the log and outputs `version`, `image` (`$DOCKER_REGISTRY/plora-id`), `dokploy_url` and `dokploy_api_key`
(runner variables are not in the `env` context, so they reach the deploy action as step outputs).

## (BMSP) Registry check step

`docker manifest inspect --insecure <image>:<version>`: found → `exists=true`; "no such manifest" →
`exists=false`; any other error fails the job.

## (PQZM) Build missing image step

Only when the registry lacks the version: checks out the tag `v<version>` if it exists, else requires the checked-out
`VERSION` to be that version (otherwise fails: nothing to build from). Runs `build-scripts/build.sh` and pushes
`<image>:<version>`. Never creates git tags.

## (XBTE) Point latest step

Pulls `<image>:<version>` unless it was just built, tags it `latest` and pushes that. Only this step moves `latest`
(the release build pushes `<version>` only), so `latest` is always the deployed version, and a rollback moves it back.

## (QTFL) Last deployment step

Before the trigger, reads `GET <dokploy_url>/api/deployment.allByCompose?composeId=<id>` (header `x-api-key`) and
outputs the `deploymentId` of the newest deployment by `createdAt`, or empty.

## (HHZD) Deploy to Dokploy step

[`qbix-tech/dokploy-deploy-action`](https://github.com/qbix-tech/dokploy-deploy-action) pinned to the v1.0.0 commit
`ce0bb2db07974f1a611ca4f8f1c30786b1897af6`, `type: compose` with `compose_id` (its lookup by name doesn't work). It
sends one `POST <dokploy_url>/api/compose.deploy` and only **starts** the deployment.

## (LYSS) Wait for deployment step

Polls the deployment list every 10 seconds for up to **10 minutes**: the newest deployment still being the one
recorded before, or `running`/`queued` → keep waiting; a new one `done` → pass; a new one with any other status →
fail with Dokploy's `errorMessage`; 10 minutes without a finished new one → fail.

## (LFYZ) Check the app is running step

One probe reads the service's containers as Dokploy sees them
(`GET <dokploy_url>/api/docker.getContainersByAppNameMatch?appName=<app name>&appType=docker-compose`) and picks the
**app container by name**: the first whose name matches `APP_CONTAINER` (`-plora-id-[0-9]+$`, compose service
`plora-id`). Not the first container in the list, as the template does, so the check stays right if the service
gets more containers (it had a `mail` container until 2026-12-01).
No match counts as `missing`. The app container must be `running` with `(healthy)` in its status (the image's
`HEALTHCHECK`, `pocket-id healthcheck`, see [build.md](build.md)), and `APP_URL`, Pocket ID's health endpoint
`GET /healthz`, must answer **200 or 204** (it answers 204 No Content when healthy; the template's 200-or-redirect
would never pass). Repeats every 10 seconds for up to **3 minutes**; any container state other than `running` or
`created` fails at once; a Dokploy API error counts as "not yet". After the first success it waits **60 seconds**
and probes again, so an app that starts and then crashes still fails the job.

## (ZVQN) Clean up step

Always runs: logs out of the registry, deletes the Docker config folder, and removes what the run made while keeping
the base images and a capped layer cache, the same commands as the build's clean up step
([plora-id-build.md](plora-id-build.md#xpzi-clean-up-step)).
