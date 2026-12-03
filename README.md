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
├── AGENTS.md                                              agent entry file: imports the project guidelines and this service's rules and details
├── CLAUDE.md                                              one line, @AGENTS.md
├── VERSION                                                the release version, yyyy.mm.dd.N
├── build-scripts/                                         build.sh, publish.sh, local-run.sh, bump-version.sh, env/ templates, runtime/ (git-ignored)
├── documents/                                             the service's own documents
│   ├── service-application-specific-rules/                rules for this service only
│   │   ├── service-application-specific-rules-root.md     index: imports each file in this folder
│   │   └── service-application-exceptions.md              where this service differs from the project guidelines
│   ├── service-application-specific-details/              notes on this service: configuration, apps, limits, deployment
│   │   └── service-application-specific-details-root.md   index: imports each file in this folder
│   └── code-docs/                                         documentation of the build scripts, Dockerfile changes and workflows
├── .github/workflows/                                     plora-id-build, plora-id-deploy, version-check, auto-merge
└── build/                                                 build output, git-ignored: the server binary plora-id, and data/ when run from it
```

Remotes: `origin` is the fork (`plora-pro/plora-id`), releases are built from it; `upstream` is Pocket ID.

## Build and run

Agents and people build and run it only through `build-scripts/`
([build.md](documents/code-docs/build.md)); only Docker is needed on the machine.

| Command | Does |
| ------- | ---- |
| `build-scripts/local-run.sh package` | builds the server binary and runs it at http://localhost:11227 |
| `build-scripts/local-run.sh container` | builds the image and runs it as the container `plora-id`, same port |
| `build-scripts/build.sh package` / `image` | builds the binary `build/plora-id` / the image `plora-id:<VERSION>` |
| `build-scripts/publish.sh` | pushes `plora-id:<VERSION>` to `DOCKER_REGISTRY` |
| `build-scripts/bump-version.sh` | writes the next release version to `VERSION` |

Local runs use the project's local Postgres and Mailpit (`local-infra/`); their settings are in the git-ignored
`build-scripts/env/app-local.env`, and `app.env.example` lists the keys. Add `--force-restart` after a code change.

## More

- What the settings mean, how apps use it, its limits and where it runs:
  [documents/service-application-specific-details/](documents/service-application-specific-details/service-application-specific-details-root.md).
- Where it differs from the project guidelines:
  [service-application-exceptions.md](documents/service-application-specific-rules/service-application-exceptions.md).
