# Policy owner guide

The feature pull request contains the code. A separate policy pull request carries an approved policy change to the default branch.
The GitHub issue number identifies the request in Archfit.

[Answer a request](#answer-a-request) · [Read a check](#pull-request-and-comment) · [Configure enforcement](#configure-the-ruleset) · [Troubleshoot](troubleshooting.md)

## Answer a request

1. **Open the exact request.** Note the repository and issue number. Sign in to the App.
   In the [Archfit App](https://app.coupling.dev), open `/r/<owner>/<repo>/requests/<issue-number>` or use the request link in the feature pull request comment.
   The App posts **View request in Archfit** in an App reply on the issue.
2. **Review the code on GitHub.** Open each feature pull request named in the request.
   The page links directly to each one with **Review pull request #N on GitHub**.
   Read the changed lines, the rule, the author's reason, and the effect on other modules.
   Treat measurements marked **as reported** as the author's evidence.
3. **Approve the first policy if prompted.** Only a repository administrator listed in the proposed policy's `owners` can do this.
   Read the policy and workflow. Confirm the versions shown with your [passkey](#register-a-passkey).
   For approval on a setup pull request, merge the approved head and wait for activation.
   Return to the original request by its issue number. It still needs an answer.
   In the App, first approval on the default branch returns you to that request.
4. **Choose an answer as a policy owner.** Read the policy diff and the predicted effect on each pull request.
   Use **Allow** for a permanent dependency or **Allow until** for an exception with a future expiry date.
   A surface request can offer **Make it public** or **Declare it as shared model** for the named package.
   To reject, give the author an alternative. Confirm a change that loosens the policy with your passkey.
   A rejection needs no passkey. If the policy changes during review, read the new preview before you confirm.
5. **Check the policy pull request.** The App records the answer on GitHub and creates or updates `archfit/policy`.
   Several answers can share this pull request. The App attempts the merge when GitHub permits it.
   If GitHub requires another check or review, open the policy pull request and resolve that requirement.
   For the effect of required reviews, see [Configure the ruleset](#configure-the-ruleset).
   If approval is stale or the proposal changed outside Archfit, open **Policy** and [review the proposal](#edit-the-policy-yaml).
6. **Read the new check on the feature pull request.** After the policy merges, the App attempts a recheck.
   The request page shows progress for each affected pull request. If it asks for a new push, update the feature branch and push it.
   Use the fresh `archfit/gate` result on the current commit to continue code review. Other errors can still require action.

## Install and set up

For CLI installation, setup files, and your first feature pull request, use [Check pull requests on GitHub](https://github.com/coupling-dev/archfit/blob/main/docs/user-guide.md#check-pull-requests-on-github) in the Engine user guide.
`archfit setup --publish` needs Archfit CLI 0.10.1 or later. Run bare setup to prepare local files or read progress.
For workflow inputs, token permissions, and upload configuration, use the [Action workflow reference](https://github.com/coupling-dev/archfit-action#workflow).

Install the Archfit App (listed on GitHub as [Archfit Review](https://github.com/apps/archfit-review/installations/new)) on the selected repository. This guide calls it the App.
If GitHub needs organization approval, send the installation request to an organization administrator.
Review the policy and workflow in the setup pull request. Read the App comment for its current commit.
If the App has no result, use [setup recovery](troubleshooting.md#recover-a-setup-result).

Before a policy is in force, the unguarded setup pull request can receive a neutral check.
The App calls the expected result **Setup check finished: review the proposed files**.
Merge the reviewed setup pull request to start advisory checks. First approval is necessary for owner answers and required mode.

The checked-in [release manifest](../internal/wire/manifest/manifest4.json) lists the exact engine and Action identities this source accepts. Existing workflows can keep their pins while the deployed App accepts those identities.
A different Action commit or image digest needs a matching manifest release. For the serving App revision, open **About**.

### Who the App serves

The installation needs admission before the App can process events. An operator can admit the installed account to the beta. Until admission, the App shows a page titled **Waiting to be admitted** and does no checks. This is not the `waiting` check status.
Admission is per account. [Request beta access](https://github.com/coupling-dev/archfit/issues/new?template=beta-access.yml) for the account that owns the repository.
The form creates a public issue. Do not write an email address, a token, or a password in it. Do not write the name of a private repository. The repository name is optional.
Admission grants neither repository access nor policy ownership.

## Register a passkey

1. From **Passkeys**, select **Request confirmation**. From an owner action, select **Request the token**.
2. Send the installation ID and attempt ID to the operator through the private beta admission channel.
3. Enter the token in **Token from the operator**. Select **Confirm and register a passkey**. Complete the browser prompt.
4. Return to the request or owner action. Review the change before you confirm it.

Never share the token in an issue, URL, ticket, shared document, or screenshot.
If the token is lost or exposed, ask the operator to revoke it.
If registration fails after confirmation, request a new attempt. See the [operator guide](operator-guide.md#first-passkey-confirmation).

The first-passkey token procedure applies to App v0.10.0 and later.
Before a valid policy exists, a repository administrator can register a passkey. Otherwise, the policy must name you as an owner.
A passkey confirms a specific action. The policy determines who can act.
Use an existing passkey to add a second one or remove a credential. Removing the last one opens a notice for owners.

## Configure the ruleset

On the default branch, require pull requests and `archfit/gate` from the Archfit App.
The Archfit owner approval and a GitHub review are separate. Neither one replaces the other.
The count of required GitHub approvals is your decision. If it is more than 0, Home shows a warning and keeps the setup step open.
Choose one of these options:

- **Keep your review rule.** Feature pull requests need the same reviews as before, and the `archfit/gate` result does not change.
  GitHub also requires the reviews on the policy pull request, so a person must review it before the App can merge it.
  An approving review can start a merge attempt at once, if the App receives review events from GitHub.
  With or without those events, the App tries again at the latest in its next hourly sweep.
  A push to the default branch also starts an attempt. A person with merge rights can merge it on GitHub.
- **Set approvals to 0.** The App merges the policy pull request by itself when its checks pass and GitHub reports it mergeable.
  The same count applies to every pull request on this branch, so feature pull requests lose the review requirement.

Use `gate: required` in the approved policy to make a failing rule block a merge.
Keep an administrator bypass for emergencies. Do not give the App a bypass on the branch ruleset.

On supported private or internal organization repositories, a separate push ruleset can protect `.archfit.yaml`.
Give the App an **always** bypass on that push ruleset so it can write approved proposals.
If Home says **verify in GitHub**, inspect the applicable rules and bypass lists as a repository administrator.
After you save the settings in GitHub, select **Check again** on Home. The App only reads these settings.

### Remove the App from a repository

Remove the `archfit/gate` requirement from each applicable GitHub ruleset before removing the App or workflow.
Otherwise, a required check can stay pending and block merges. Remove the repository from the installation.
Use a reviewed pull request to remove the Archfit files. Keep unrelated rules and hooks.

## Pull request and comment

Read **Next** in the Archfit comment. A pull request author or a collaborator with write access can comment
`/archfit request <reason>` for an eligible error. If the report is pending, the App holds the comment for that head.
If a new push supersedes it, read the new result before requesting again.

| Result | What to do |
| --- | --- |
| Pass | Continue normal review on the checked commit. |
| Fail | Fix the error or request an owner decision where the record permits it. Advisory failures report a neutral check. |
| Waiting | Open the named request. Only required mode sets `waiting`, when open requests cover all errors. The `archfit/gate` check shows in progress, which blocks the merge, and the title names who to wait for. Advisory mode keeps the neutral fail and names the requests. For the general meaning, see [Statuses](https://github.com/coupling-dev/archfit/blob/main/docs/user-guide.md#statuses). |
| Unknown | Read the reason and restore the named input or authority. Only a verified advisory report without a verdict can be neutral outside unguarded setup. |
| Unverifiable upload | Resolve the identity, digest, workflow, or target mismatch. The check requires action in either mode. |

## Repositories

Open **Needs you** at `/` for owner actions. Open **Repositories** at `/repositories` to select a repository.
If access is missing, ask an administrator to check your GitHub access and the App installation.

## Home and the map

Home shows setup progress, owner actions, and the ruleset status. Open the matrix or diagram to inspect module relationships.
On **Policy**, read the owners, allowed dependencies, and exceptions. Open the source to inspect the exact policy.

### Edit the policy YAML

Use **Edit** for changes beyond one request. Preview the complete diff against the open proposal or the default branch.
Each manual edit needs a passkey. The App maintains its proposal branch.

- If required checks are pending, wait for their result on the policy pull request.
- If approval no longer holds, review the diff against the current default branch. Approve it again or discard the change.
- If someone changed the proposal on GitHub, review the lines **Restore #N** will remove before restoring the recorded approvals.

## Owner actions

If the policy changed outside Archfit, checks become unknown. An owner from the previously approved policy must act.
Open the issue and compare the exact files. **Confirm the policy** accepts the change.
**Revert the policy** restores approved policy content. Review any earlier approved answers included in the preview.
Confirm either action with your passkey. A GitHub review alone cannot authorize this change.

If a pull request changes the workflow, review its diff and head before approval.
A change limited to an accepted Action ref can qualify without this step.
For a first-policy approval on a pull request, or a combined workflow and policy approval, success covers the entire head, including code.
Keep unrelated code out of that pull request. A new head needs a new approval.
A combined approval passes the check on that head. It does not change the approved policy.
After the merge, checks will be unknown, even if the merged files match the files you approved.
The App opens an issue. An owner from the previously approved policy must open it, compare the files,
and select **Confirm the policy** with a passkey.
The passkey binds the displayed files. GitHub refs can still move after the App reads them.
If the App says the files moved, reload the change and review it again.
If the pull request already merged, return to Home to check activation.

## Merge queue

Require the App check on the default branch and configure the workflow for merge groups.
A group needs its own result. If GitHub rebuilds the group, queue the pull request again.
See [merge queue recovery](design/merge-queue.md#recovery).

## Expiry and drift

Exceptions expire at the end of the named UTC date. From seven days before expiry, the App maintains an `archfit-expiry` issue.
Fix the code or ask an owner to extend the exception. After expiry, the App withdraws the old result and attempts a recheck.

For an `archfit-drift` issue, fix the reported drift and run the workflow again.
The App closes the issue after an accepted default-branch result reports no drift and no unread places.
