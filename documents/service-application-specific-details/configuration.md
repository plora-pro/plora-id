# plora-id: configuration

What plora-id's settings mean. Pocket ID reads everything from environment variables: locally from
`build-scripts/env/app.env` and `app-<environment>.env` ([build.md](../code-docs/build.md#fczr-build-scriptsenvappenvexample)),
in production from the Dokploy service's environment ([deployment.md](deployment.md)). Pocket ID's own list:
https://pocket-id.org/docs/configuration/environment-variables. Back to the
[details index](service-application-specific-details-root.md).

| Setting | Value and why |
| ------- | ------------- |
| `APP_URL` | the address users reach it at: `https://id.plora.pro` in production, `https://id.plora.in` locally (the Cloudflare tunnel `DEV01`, [local-infra.md](../../../../project-knowledge-base/project-specific-details/local-infra.md)). Links it builds (emails, OIDC redirects) use it. Pocket ID refuses an IP address here (its passkey setup needs a domain). The code login also needs HTTPS or `localhost`: Pocket ID always marks its `device_token` cookie `Secure`, so over plain HTTP from another machine (http://192.168.0.100:11227) the browser drops it and every code is rejected as invalid or expired. |
| `PORT` | the port it listens on: 11227 locally, 1411 (Pocket ID's default) inside the production container, published on 11244. |
| `TRUST_PROXY` | `true` locally (behind the Cloudflare tunnel); production sets its own value in Dokploy. Trusting the proxy in front of the app gives each visitor their own IP, which the rate limits and the audit log need. |
| `DB_CONNECTION_STRING` | Postgres, database `plora_id`, login `user_general` (the shared Postgres General login). Pocket ID creates its tables on start. |
| `FILE_BACKEND` | `database`: uploaded images (logos, profile pictures) are stored in Postgres too. |
| `ENCRYPTION_KEY` | encrypts secrets stored in the database. Never change it once data exists. Each environment has its own. |
| `STATIC_API_KEY` | the API key backends send as `X-API-KEY` ([for-apps.md](for-apps.md)). At least 16 characters. |
| `UI_CONFIG_DISABLED=true` | the admin UI's application settings are read-only; they come from the variables in this table. |
| `ALLOW_USER_SIGNUPS=disabled` | upstream's sign-up form stays off. Anyone can still create an account with their email, the code and their name ([CHANGES.md](../../CHANGES.md), change 6). Apps decide access through groups. |
| `EMAIL_ONE_TIME_ACCESS_AS_UNAUTHENTICATED_ENABLED=true` | users can request sign-in codes by email (the email-first login). |
| `EMAIL_ONE_TIME_ACCESS_AS_ADMIN_ENABLED=false` | admins and backends can't email login codes; the code blocks it anyway (CHANGES.md, change 5). |
| `SMTP_*` | locally Mailpit (`127.0.0.1:11232`, or `plorat-mailpit:1025` in container mode), where every email shows up at http://127.0.0.1:11233 and nothing is delivered. Production sends through ZeptoMail ([deployment.md](deployment.md)). |
| `OIDC_REQUIRED_SCOPES` | per OIDC client, the scopes a user must approve as a set: `<client id>:<scope> <scope>...;<client id>:...`. Partial approvals are rejected; clients not listed keep optional scopes ([CHANGES.md](../../CHANGES.md), change 8). Empty locally. |
| `CONTAINER_*` | local container mode only: replaces the setting of the same name ([build.md](../code-docs/build.md#qfne-local-runsh-app_settings)). |
