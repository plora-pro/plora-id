# plora-id

Plora ID, the common identity server for Plora apps, at **https://id.plora.pro**. It is
[Pocket ID](https://pocket-id.org) v2.19.3 with a few changes. Users sign in with a code sent to their email, and a
passkey is optional. App redirects use the same email-first sign-in page; they never launch a passkey prompt
automatically. Apps sign people in with OIDC, and backends manage users and groups through its API.

The changes are listed in **[CHANGES.md](CHANGES.md)**. Everything else is upstream Pocket ID, and its own
[docs](https://pocket-id.org/docs) apply.

## Layout

This repository is a fork of Pocket ID: upstream's files at the root as upstream has them, with the changes in
CHANGES.md (upstream's readme is `UPSTREAM-README.md`, change 13), plus the service's own files:

```
plora-id/
├── README.md                                              this file: what Plora ID is and how it is run
├── UPSTREAM-README.md                                     upstream Pocket ID's readme, unchanged
├── CHANGES.md                                             what differs from upstream Pocket ID, and how to upgrade
├── CLAUDE.md                                              agent instructions (imports the project guidelines)
├── VERSION                                                the release version, yyyy.mm.dd.N
├── build-scripts/                                         build.sh, local-run.sh, bump-version.sh and their files
├── documents/                                             the service's own documents
│   ├── service-application-specific-rules/                rules for this service only
│   │   ├── service-application-specific-rules-root.md     index: imports each file in this folder
│   │   └── service-application-exceptions.md              where this service differs from the project guidelines
│   ├── service-application-specific-details/              notes on this service (no details files yet)
│   │   └── service-application-specific-details-root.md   index: imports each file in this folder
│   └── code-docs/                                         documentation of the build scripts, Dockerfile changes and workflows
├── .github/workflows/                                     plora-id-build, plora-id-deploy, version-check, auto-merge
└── build/                                                 build output, git-ignored: the server binary plora-id, and data/ when run from it
```

Remotes: `origin` is the fork (`plora-pro/plora-id`), releases are built from it; `upstream` is Pocket ID.

## Build and run

The service follows the shared build guidelines (`build-deploy.md`, in `project-guidelines/project-generic-rules/` at the gps-tracker root),
with the exceptions in [service-application-exceptions.md](documents/service-application-specific-rules/service-application-exceptions.md). Details:
[documents/code-docs/build.md](documents/code-docs/build.md).

| Command | Does |
| ------- | ---- |
| `build-scripts/build.sh` | builds the Docker image `plora-id:<VERSION>` |
| `build-scripts/build.sh jar` | builds the server binary only, into `build/plora-id` |
| `build-scripts/local-run.sh` | runs the binary in the background (pid in `build-scripts/local-run.pid`, output in `build-scripts/local-run.log`) |
| `build-scripts/local-run.sh container` | builds the image and runs it as the container `plora-id` (`--restart unless-stopped`, network `gps-tracker_default`) |
| `build-scripts/bump-version.sh` | writes the next release version to `VERSION` |

Notes:
- **It's a Go binary, not a jar.** Pocket ID is one Go binary with its Svelte frontend built in. The `jar`
  argument keeps build-deploy.md's name and builds that binary.
- **Builds run inside Docker.** Both builds use upstream's `docker/Dockerfile`, so this machine needs only Docker,
  not Go or pnpm. The binary comes out of the Dockerfile's `backend-builder` stage.
- **Start check:** local-run.sh waits for the log line `Server listening`.
- **Port:** both modes use port **5222**, so only one runs at a time. local-run.sh refuses to start while the
  port is taken: stop the container with `docker rm -f plora-id`, or the binary with `kill $(cat build-scripts/local-run.pid)`.

## Release and deployment

Every merge to `main` is built and released by `plora-id-build` (image `<registry>/plora-id:<VERSION>`, git tag
`v<VERSION>`). Deploying is by hand only, with `plora-id-deploy`, to the Dokploy compose service **Plora ID**: see
[documents/code-docs/plora-id-deploy.md](documents/code-docs/plora-id-deploy.md). The service runs on the Dokploy
server: the app on LAN port 11784 (public at https://id.plora.pro through the DC101 Cloudflare tunnel), the database
`plora_id` on the shared Dokploy PostgreSQL **Postgres General**, and email through **ZeptoMail** SMTP. Its settings
are in Dokploy; the table below describes local runs.

## Configuration

Everything comes from environment variables in `build-scripts/local-container.env`. That file is git-ignored
because it holds the secrets. `local-container.env.example` lists the same keys without them.

| Setting | Value |
| ------- | ----- |
| `APP_URL` | `https://id.plora.pro`. Pocket ID needs a domain name: it doesn't start on a bare IP address. Since 2026-12-01 the DC101 tunnel sends that address to the deployed service, not to local runs: a local run is reached at `http://192.168.0.100:5222`, and links it builds (emails, OIDC redirects) point to the deployed service. |
| `TRUST_PROXY` | `192.168.0.100`. The local cloudflared (`gps-cloudflared`) runs on the host network and connects from that address. Trusting its `X-Forwarded-For` gives each visitor their own IP, which the rate limits and audit log need. |
| `DB_CONNECTION_STRING` | the shared Postgres (`gps-postgres`): database `plora_id`, login `user_plora_id`. It is created by `infra/support-compose/postgres/init-databases.sh`. Pocket ID creates its tables on start. Container mode swaps `localhost` for `postgres`. |
| `FILE_BACKEND` | `database`. Uploaded images (logos, profile pictures) are stored in Postgres too, so both modes share all data. |
| `ENCRYPTION_KEY` | encrypts secrets stored in the database. Never change it once data exists. |
| `STATIC_API_KEY` | the API key our backends (sales-foundation) send as `X-API-KEY`. At least 16 characters. |
| `UI_CONFIG_DISABLED=true` | the admin UI's application settings are read-only. They come from the variables below (`APP_NAME`, `ALLOW_USER_SIGNUPS`, `REQUIRE_USER_EMAIL`, `EMAILS_VERIFIED`, `SMTP_*`, the `EMAIL_*` switches, `OIDC_REQUIRED_SCOPES`). |
| `ALLOW_USER_SIGNUPS=disabled` | upstream's own sign-up form stays off. Anyone can still create an account by entering their email, the code, and their name (CHANGES.md, change 6). Apps decide access through groups. |
| `EMAIL_ONE_TIME_ACCESS_AS_UNAUTHENTICATED_ENABLED=true` | users can request sign-in codes by email (the email-first login). |
| `EMAIL_ONE_TIME_ACCESS_AS_ADMIN_ENABLED=false` | admins and backends can't email login codes. The code blocks it anyway (CHANGES.md, change 5). |
| `SMTP_*` | local runs: Mailpit (`localhost:5220`, or `gps-mailpit` in container mode). Every email shows up at http://192.168.0.100:5219 and nothing is delivered. The deployed service sends through ZeptoMail instead ([plora-id-deploy.md](documents/code-docs/plora-id-deploy.md)). |

## For apps

- **OIDC issuer:** `https://id.plora.pro`. Discovery is at `/.well-known/openid-configuration`.
- **Restricting an app to a group:** in the app's OIDC client settings, restrict it to user groups. A user outside
  them gets "You are not allowed to access this service". Removing a user from the group also stops their saved
  sign-in from being renewed.
- **ID token claims:** `groups` (the group names) and `amr` (`otp` for a code sign-in, `phr` for a passkey). With
  the `profile` scope also `name`: the user's name, a single field. `given_name` and `family_name` are empty for
  accounts created by email code. `preferred_username` is their generated 10-letter username.
- **Accounts:** anyone can create one with their email (CHANGES.md, change 6), so an account alone grants nothing.
  Restrict each app to its groups.
- **API**, with header `X-API-KEY`:
  - `POST /api/users`: create a user;
  - `GET /api/users?search=`: find users;
  - `PUT /api/users/{id}/user-groups`: set a user's groups. This replaces the whole list, so read the current
    groups first.
  - Backends can't email users login codes: users request their own on the sign-in page (CHANGES.md, change 5).

## Known limits

- **Codes:** 6 digits, valid 15 minutes, only in the browser that asked. At most 2 code emails per address in any
  10 minutes (and 5 at once / 2 per 10 minutes per IP address), and 5 wrong codes per browser. These counts are
  kept in memory, so they reset when the server restarts.
- **Replacing the container:** Pocket ID allows one running instance per database. local-run.sh stops the old
  container cleanly first. If one is killed instead (`docker rm -f`), the next start fails with "there's already
  one instance of Pocket ID running" until the old registration expires, about two minutes. The container keeps
  restarting and comes up by itself.
- **Admin account:** the first one was created on 2026-12-01 on the deployed service. Create another when needed
  with `pocket-id one-time-access-token <username>`, or through the API.

## Required consent permissions

The local Affiliate Admin and Affiliate Portal clients require `openid`, `groups`, `profile`, and `email` using
`OIDC_REQUIRED_SCOPES` in `build-scripts/local-container.env`. Required permissions cannot be deselected;
a user can approve the full set or cancel. The server rejects partial approvals as well as incomplete
requests. Other clients retain their existing optional-scope behavior unless listed in the policy.
See CHANGES.md for the configuration format and source changes.
