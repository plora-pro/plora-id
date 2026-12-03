# (ORUI) .github/workflows/auto-merge.yml

Merges pull requests labelled `automerge` by itself once they are ready. Copied unchanged from the template in
[github-deployment.md](../../../../project-guidelines/github-deployment.md#the-auto-merge-workflow-optional) with
`<service>` = `plora-id` and the runner label `dokploy`, with only the doc tags added.

- **Triggers:** `pull_request_target` (labeled) into `main`, and `workflow_run` of `version-check` and
  `plora-id-build` (completed). Both run the workflow file from `main`; nothing from the pull request is checked out.
- **Job:** `auto-merge`, runner `[self-hosted, dokploy]` (where `PR_MERGE_TOKEN` is), `checks: read`, 5-minute
  timeout, concurrency group `auto-merge`, not cancelled. No job-level `if`.
- **Token:** `PR_MERGE_TOKEN` from the runner reads the pull requests, merges and deletes the branch; the job's
  own token reads the check runs.

## (TGCF) Merge a ready pull request step

Reads the first page (up to 100) of open pull requests into `main` that carry the label and come from this
repository. For each in turn it skips one that is a draft, behind `main`, lacks a successful `version-check` or
`build` on its newest commit, or has another check running or failed. It merges the first ready one with
`merge_method: merge` and `sha` set to the checked commit, deletes its branch (404/422 is fine, anything else
only warns) and stops, since `main` has moved.
