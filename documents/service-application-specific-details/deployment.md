# plora-id: deployment

How plora-id is released and where it runs in production. Back to the
[details index](service-application-specific-details-root.md).

- **Release:** every merge to `main` is built and released by `plora-id-build` (image
  `<registry>/plora-id:<VERSION>`, tag `v<VERSION>`) ([plora-id-build.md](../code-docs/plora-id-build.md)).
- **Deploy:** by hand only, with `plora-id-deploy` ([plora-id-deploy.md](../code-docs/plora-id-deploy.md)).

## The Dokploy service

On `dc101`: Dokploy project **Support Services**, compose service **Plora ID** (compose ID
`A8hEAAI0pIOtCMfzSK31D`, app name `plora-id-qpf1ar`). The compose file is in Dokploy, not in this repository. One
container, `plora-id-qpf1ar-plora-id-1` (compose service `plora-id`): image `127.0.0.1:11783/plora-id:latest`
with `pull_policy: always` and `stop_grace_period: 75s` (added 2026-12-04; it applies from the next deploy),
published on LAN port **11244** (container port 1411, Pocket ID's default; `PORT=1411`), which the
DockRoute tunnel label `dockroute.tunnel.service` also names. Ports changed 2026-12-04 from 11784 and 5222, to follow
[port-range.md](../../../../project-knowledge-base/project-specific-rules/port-range.md); they apply from the next
deploy.

- **Public address:** https://id.plora.pro, through the Cloudflare tunnel on `dc101`; the route comes from the
  DockRoute labels on the container.
- **Database:** `postgres-general` (Dokploy project **Database**, app `postgres-general-yutyor`, PostgreSQL 17.12),
  reached on the external network `dokploy-network` at `postgres-general-yutyor:5432`: database `plora_id`, owner
  and login `user_general`, the shared login of that server.
- **Email:** ZeptoMail SMTP: `SMTP_HOST=smtp.zeptomail.in`, `SMTP_PORT=587`, `SMTP_TLS=starttls`,
  `SMTP_USER=emailapikey`, `SMTP_PASSWORD` the ZeptoMail Mail Agent's SMTP password, `SMTP_FROM=id@plora.pro`
  (`plora.pro` is verified in ZeptoMail; its DKIM and bounce records are in Cloudflare DNS).
- **Settings** (`APP_URL`, secrets, database, SMTP): in the service's Dokploy environment.

The compose file was checked on `dc101` on 2026-12-04; the database and email facts come from the service's
earlier notes.
