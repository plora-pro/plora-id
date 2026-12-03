# plora-id: service-specific details

Notes on plora-id itself: how it is built, run and connected, and the decisions behind it. What differs from
upstream Pocket ID, and how to upgrade: [CHANGES.md](../../CHANGES.md). The build scripts and workflows are
documented in [code-docs](../code-docs/).

- What its settings mean: @configuration.md
- How apps and backends use it (OIDC, claims, API): @for-apps.md
- Known limits (codes, one instance per database, admin account): @known-limits.md
- Release, deploy and the production service on `dc101`: @deployment.md
- Upstream Pocket ID's notes for agents (code layout, build tags, tests, migrations, coding style): @upstream-pocket-id-agent-notes.md
