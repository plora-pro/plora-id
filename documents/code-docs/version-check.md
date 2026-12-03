# (GAHR) .github/workflows/version-check.yml

The pull request check for `VERSION`, copied unchanged from the template in
[github-deployment.md](../../../../project-guidelines/github-deployment.md#the-version-check-workflow), with only
the doc tags added. It applies the
[pull request rules](../../../../project-guidelines/release-deploy.md#rules-a-pull-request-must-meet).

- **Trigger:** every pull request into `main` (opened, synchronize, reopened), no path filter.
- **Job:** `version-check` (required by the branch ruleset by that name), on `ubuntu-latest`, never the
  self-hosted runner, `contents: read`, 5-minute timeout.

## (GDSK) Check VERSION step

Reads `VERSION` and main's `VERSION` strictly (exactly one line, `yyyy.mm.dd.N`, a real date, no other bytes) and
fails on the first broken rule: the date is before main's, the date is after today (UTC), or `N` is not above
main's. With no `VERSION` on main, only the format and the date checks apply.
