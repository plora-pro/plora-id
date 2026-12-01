# (GAHR) .github/workflows/version-check.yml

The pull request check for `VERSION`, copied unchanged from the `project-guidelines/project-generic-rules/github-deployment.md` template.

- **Trigger:** `pull_request` into `main`, types `opened`, `synchronize`, `reopened`, with no path filter (a
  required check that never runs would block the pull request forever).
- **Job:** `version-check` (the branch ruleset requires it by that name), on `ubuntu-latest`, never the
  self-hosted runner, so fork pull requests can't run code on it. `contents: read`, 5-minute timeout.
- **Checkout:** the pull request's merge commit, full history (`fetch-depth: 0`), without keeping the token.

## (GDSK) Check VERSION step

Fails on the first broken rule, with one message saying what would pass:

1. `VERSION` exists and matches `yyyy.mm.dd.N`, with a real calendar date;
2. its date is on or after the date in main's `VERSION`;
3. its date is not after today (UTC);
4. its `N` is greater than main's `N`.

When main has no `VERSION` yet (the first pull request), only 1 and 3 apply. Writes the result to the job summary.
