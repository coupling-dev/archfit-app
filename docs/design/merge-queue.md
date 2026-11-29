# Default-branch merge queue

GitHub tests the combined changes on a group commit. A passing check on a feature branch cannot satisfy the check on that commit.
Configure the [workflow trigger](https://github.com/coupling-dev/archfit-action/blob/main/README.md) and the [branch ruleset](../user-guide.md#configure-the-ruleset).

For a merge-group upload, the App checks the workflow run, attempt, repository, and head against GitHub.
It reads the default branch's queue and looks for the group commit. The queue branch name does not establish membership.
The App checks the protected inputs and producer identity before it publishes the result on the group commit.
See the [ingest implementation](../../internal/gate/ingest/bind.go) and [App upload contract](../architecture.md#report-upload).

## Recovery

- If the upload reports `409 stale_group`, GitHub no longer lists that commit in the default branch's queue.
  Inspect the current entry. If GitHub rebuilt the group, use the run for the new commit.
- If the App cannot read the queue, check the installation's **Merge queues** read grant.
  Use the [operator instructions](../../infra/README.md#routine-changes) to restore access.
- If there is no group run, check the workflow trigger and the target branch. Wait for a fresh result on the group commit.
