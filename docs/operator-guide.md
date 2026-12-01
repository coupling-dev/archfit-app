# Operator guide

This procedure applies to App v0.10.0 and later with first-passkey confirmation.
A GitHub user ID in `ARCHFIT_OPERATORS` can admit accounts and confirm identities for the first passkey.
Policy owners [review code and answer requests](user-guide.md#answer-a-request).

## Installation administration

Open **Installations** at `/admin`. Match the account and installation ID before you admit the account.
Admission starts processing for that installation. GitHub controls access to each repository.
If a row says **Managed by configuration**, change the account configuration through a pull request.

To stop processing, revoke admission and confirm the account. Revocation takes effect on the next event.
Existing GitHub checks remain visible. Admission and revocation do not change the repository policy or its rulesets.

## First-passkey confirmation

1. Ask the owner to select **Request confirmation** on **Passkeys**.
2. Obtain the installation ID and attempt ID through the private channel used for beta admission.
3. Open **First-passkey confirmations** in **Installations**. Enter both IDs and select **Find confirmation**.
4. Verify the numeric GitHub user and repository IDs with the known owner through that channel.
   If the identity or channel is uncertain, stop. An address supplied with the request does not establish identity.
5. Select the verification checkbox. Select **Issue token**. Send the token to the owner through the same private channel.
6. Select **Hide token**. The owner enters the token in the App and registers their own passkey.

The App displays the token once. Never include it in a URL, issue, pull request, ticket, shared document, or screenshot.
The App stores its SHA-256 digest. Audit records identify confirmation and registration events without the token.

| Condition | Operator action |
| --- | --- |
| Pending attempt older than 30 minutes | Ask the owner to request confirmation again. Use the new attempt ID. |
| Unused token lost, exposed, or expired | Revoke the token. Verify the attempt before issuing another. A token lasts 10 minutes and works once. |
| Five wrong tokens | Wait for the 15-minute lock to expire. If the attempt expired, obtain the new attempt ID. |
| Registration failed after token confirmation | Ask the owner to request confirmation again. Issue a token for the new attempt. |

## GitHub permissions

Use **Permissions & events** in the GitHub App settings. Each installation owner must accept new permissions.
The workflow token has separate [Action permissions](https://github.com/coupling-dev/archfit-action#workflow).

| Repository permission | Access | App operation |
| --- | --- | --- |
| Metadata | Read | Identify the installation's repositories. |
| Actions | Read and write | Read workflow runs and artifacts. Re-run an eligible workflow after a policy merge. |
| Checks | Read and write | Read check suites and request a setup suite re-run. Publish the gate on the checked commit. |
| Contents | Read and write | Read protected files and write approved proposals to the policy branch. |
| Pull requests | Read and write | Inspect changes, open policy proposals, and request their merge. |
| Issues | Read and write | Open or update request issues and post comments. |
| Merge queues | Read | Bind a group upload to the current default-branch queue. |

The registration also specifies organization **Members** read. Leave **Workflows** and **Administration** without access.
Setup recovery uses the existing Checks permission. If GitHub refuses the suite re-run, use the run link or push a new commit.
Repository administrators install the workflow and configure rulesets. See the [registration procedure](../infra/README.md#5-register-the-github-app).

If request comments produce no reply, inspect the **Issue comment** subscription and the workflow endpoint on the default branch.
For author-filed request issues, inspect the **Issues** subscription. Also check account admission and the author's repository access.
For a merge queue, check the installation grant and the workflow trigger. **Check suite** lets the App retry a policy merge when checks finish.
**Pull request review** lets the App retry a policy merge after an approving review. The review never counts as an Archfit approval.
Both subscriptions are optional. Without them, the hourly sweep retries the merge.
To get the faster retry after a review, [subscribe to pull request reviews](../infra/README.md#routine-changes).
See the [webhook event mapping](../internal/github/webhook/module.md#mapping) and [routine changes](../infra/README.md#routine-changes).

## Request issue without a stored request

If the store fails after the App opens a request issue, the App reads the request back. The result is one of these:

- The store has no request. The App closes the issue with a note. If the close fails, the issue stays open and the log has `a request issue has no stored request and stays open`.
- The store cannot answer. The App keeps the issue open. The log has `a request issue stays open because its stored request could not be read`.

1. Find the issue from the log entry. The entry names the `repository` and the `issue`.
2. If the issue is closed, do nothing.
3. Sign in to the App as a user with read access. Open `<App URL>/r/<owner>/<repo>/requests/<issue>`.
4. If the page says `Request #<issue> was not found in <owner>/<repo>.`, the App stored no request. Add a note that no request was stored. Close the issue. Ask the author to write the request line again. The App opens a new issue.
5. If the page shows an error, the App could not read the request. Wait and open the page again.
6. If the page shows the request, keep the issue open. An owner can answer it.

## Roll back a release

1. Identify the serving revision in **About**. Use the Deploy release record for the image digest and previous traffic revisions.
2. Disable releases on push. If the worker causes damage, pause the webhook queue.
3. Use the [rollback procedure](design/cloud/operations.md#roll-back) from `main`.
   Choose traffic rollback when the previous revisions can still read their pinned secrets.
   If an old secret was destroyed, choose image rollback with the last good digest and current secrets.
4. Confirm the rollback run started. Check its post-release results for both services. Keep releases on push off until the cause is fixed.

Rollback changes the running service. Stored records and merged GitHub policy changes survive.
For a policy changed outside Archfit, send the owner to [Confirm or revert](user-guide.md#owner-actions).
For infrastructure or database recovery, use the [infrastructure runbook](../infra/README.md#roll-back).
