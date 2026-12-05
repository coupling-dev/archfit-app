# User guide

The Archfit App (on GitHub: **Archfit Review**) publishes the `archfit/gate` check and records owner decisions about the policy.
This guide covers the work that happens in the App, for each role.

The [Engine user guide](https://github.com/coupling-dev/archfit/blob/main/docs/user-guide.md) owns the CLI, the policy file, and the statuses.
Its [GitHub section](https://github.com/coupling-dev/archfit/blob/main/docs/user-guide.md#check-pull-requests-on-github) gives the short path from beta access to a required check.
The [glossary](https://github.com/coupling-dev/archfit/blob/main/docs/glossary.md) defines owner, policy, request, and the statuses.

| Role     | Who                                                   | In the App                                 |
| -------- | ----------------------------------------------------- | ------------------------------------------ |
| Admin    | A repository administrator.                           | Signs in. Installs the App and sets rules. |
| Owner    | A GitHub login in `owners` of the policy.             | Signs in. Approves with a passkey.         |
| Author   | A person or an agent that opens a pull request.       | Never signs in. Needs no passkey.          |
| Operator | A member of the Archfit team who runs the hosted App. | Admits accounts. Confirms a first passkey. |

## Install and set up

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/user-guide-setup-dark.svg">
    <img src="assets/user-guide-setup-light.svg" alt="Seven steps, each with its role and what you see. 1 Admin: request beta access. The App shows Waiting to be admitted until an operator admits the account. 2 Admin: install Archfit Review on the repository. 3 Admin or owner: run archfit setup --publish, which opens the setup pull request with both files. 4 Admin: read archfit/gate on the setup pull request: Setup check finished: review the proposed files. 5 Admin: merge the setup pull request, and advisory checks start. 6 Owner: register a passkey and approve the first policy. The App shows First policy approved. 7 Owner and admin: make the check required and set the ruleset, so archfit/gate blocks a failing merge." width="900">
  </picture>
</p>

1. **Admin:** [request beta access](#who-the-app-serves) for the account that owns the repository.
2. **Admin:** install the App: [Archfit Review](https://github.com/apps/archfit-review/installations/new). Select the repository. If GitHub asks for organization approval, send the request to an organization administrator.
3. **Admin or owner:** run `archfit setup --publish` in a checkout. It opens the setup pull request with `.archfit.yaml` and `.github/workflows/archfit.yaml`. See [Prepare the setup pull request](https://github.com/coupling-dev/archfit/blob/main/docs/user-guide.md#prepare-the-setup-pull-request).
4. **Admin:** on the setup pull request, open **Checks**. Expect `archfit/gate` with the title **Setup check finished: review the proposed files**. If the check is missing, see [Recover a setup result](#recover-a-setup-result).
5. **Admin:** review the policy and the workflow in **Files changed**. Then merge the setup pull request. The advisory checks start: `archfit/gate` reports on each pull request and blocks nothing.
6. **Owner who is also an admin:** [register a passkey](#register-a-passkey). Then open **Home** in the App and select **Review and approve** under **Owner approval**. The App shows **First policy approved.**
7. **Owner and admin:** when the advisory results are correct, [make the check required](#configure-the-ruleset).

Home in the App shows the setup as four steps: **Add the policy**, **Open a pull request with both files**, **Owner approval**, and **Require the archfit/gate check**.
Each open step names its next action.

Owners can answer requests only after the first policy approval.
`archfit setup --publish` needs Archfit CLI 0.10.1 or later.
For the workflow inputs and token permissions, see the [Action workflow reference](https://github.com/coupling-dev/archfit-action#workflow).

### Who the App serves

The App does work only for an admitted account. Admission is for the whole account, not for one repository.
To ask for it, [request beta access](https://github.com/coupling-dev/archfit/issues/new?template=beta-access.yml) for the account that owns the repository.
The issue is public, so do not put an email address in it. Email [archfit@coupling.dev](mailto:archfit@coupling.dev) with a link to the issue. The operator uses this email to confirm your first passkey.

> **CAUTION:** The form makes a public issue. Do not write an email address, a token, a password, or the name of a private repository in it.

Until an operator admits the account, the App shows **Waiting to be admitted** and does no checks:
"Until you are admitted, nothing runs and nothing is posted on your pull requests."
This page is not the `waiting` status of a check.

Admission gives no access to a repository and no policy ownership. GitHub controls repository access, and the policy names the owners.
You can install the App and prepare the setup pull request while you wait.

### Release manifest

The [release manifest](../internal/wire/manifest/manifest4.json) lists the exact engine and Action identities that the App accepts.
A workflow keeps its pin while the App accepts that identity. A different Action commit or image digest needs a matching App release.
To see the serving App build, open **About this App** at the bottom of an App page.

## Register a passkey

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/user-guide-passkey-dark.svg">
    <img src="assets/user-guide-passkey-light.svg" alt="Six steps across three lanes: owner, App, and operator. 1 The owner selects Request confirmation on the Passkeys page. 2 The App shows the installation ID and the attempt ID. 3 The owner emails both IDs to archfit@coupling.dev. 4 The operator checks the owner through a contact known before the request, such as the admission email, then replies with a token that works once. 5 The owner enters the token and completes the passkey prompt. 6 The App registers the passkey, and an issue tells the owners. The attempt expires after 30 minutes. After 5 wrong tokens, it locks for 15 minutes, and the token is revoked." width="900">
  </picture>
</p>

**Who:** an owner named in the policy. Before the repository has a valid policy, a repository administrator.

A passkey confirms one action, such as an answer or an approval. The policy decides who can act.
Your first passkey needs a one-time token from an operator:

1. Open **Passkeys** in the repository. Select **Request confirmation**. On an owner action page, select **Request the token** instead.
2. The App shows the installation ID and the attempt ID. Email both to [archfit@coupling.dev](mailto:archfit@coupling.dev).
3. The operator checks who you are through a contact from before your request, such as your admission email. Then the operator replies with a token.
4. Enter the token in **Token from the operator**. Select **Confirm and register a passkey**. Complete the browser prompt.
5. The App shows **Passkey registered. An issue tells you and the owners.** Go back to the request or owner action, and review it before you confirm.

| Limit        | Value                                                                |
| ------------ | -------------------------------------------------------------------- |
| Attempt      | Expires 30 minutes after **Request confirmation**.                   |
| Token        | Works once. Expires after 10 minutes.                                |
| Wrong tokens | After 5, the attempt locks for 15 minutes, and the token is revoked. |

> **CAUTION:** Never put the token in an issue, a URL, a ticket, a shared document, or a screenshot. If the token is lost or exposed, ask the operator to revoke it.

If registration fails after the token works, select **Request confirmation** again. The operator issues a token for the new attempt.

To add a second passkey, select **Add a passkey** and use an existing one. To remove one, select **Remove**, then **Confirm removal**.
Removing your last passkey opens an issue for the owners. You need a passkey to confirm an approval.

## Answer a request

**Who:** an owner. An author asks with `/archfit request <why>` on the pull request, or with `archfit request` in the CLI.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/user-guide-answers-dark.svg">
    <img src="assets/user-guide-answers-light.svg" alt="A request and its five answers. Allow adds the dependency to depends_on, or changes the rule. Allow until a date adds an exception with an expires date, and the rule stays. Make it public adds the package to public of the target module. Declare it as shared model adds the package to model of the target module. These four answers need a passkey. Reject, and say what to do instead, adds a deny rule with instead to rules, and needs no passkey. A use past the surface never gets Allow. Each answer goes to the archfit/policy pull request, and the App merges it when its checks pass." width="900">
  </picture>
</p>

1. Open the request. The request issue has the line **Owner: View request in Archfit**. **Needs you** at `/` lists every open request. The page title is the question, for example **May orders depend on billing?**
2. Select **Review pull request #N on GitHub**, and read the changed lines. Read **Where**, **The rule**, and **Balance** on the request page. A value marked **as reported** comes from the author's CLI, and no pull request confirms it yet.
3. If the page shows **Approve the first policy**, do that step first. Then come back to the request by its number.
4. Under **Your answer**, select one answer. The table below says what each one writes into `.archfit.yaml`.
5. Open **Show the change to the policy and the pull requests**. Read the diff and the effect on each pull request, for example "Pull request #42 passes when the policy is updated."
6. Select **Answer with passkey**, and complete the browser prompt. A reject needs no passkey: select **Answer**.

[![Example policy diff and its predicted effect on two feature pull requests.](images/readme-policy-decision.png)](images/request-approve-1280.png)

| Answer                                 | Offered for            | Change to the policy                                      | Passkey |
| -------------------------------------- | ---------------------- | --------------------------------------------------------- | ------- |
| **Allow**                              | A dependency or a rule | Adds the dependency to `depends_on`, or changes the rule. | Yes     |
| **Allow until a date**                 | Every request          | Adds an exception that ends on the date. The rule stays.  | Yes     |
| **Make it public**                     | A use past the surface | Adds the package to `public` of the target module.        | Yes     |
| **Declare it as shared model**         | A use past the surface | Adds the package to `model` of the target module.         | Yes     |
| **Reject, and say what to do instead** | Every request          | Adds a deny rule with your text as `instead:`.            | No      |

A use past the surface never gets **Allow**. A use past the surface with no named package offers only **Allow until a date** and a reject.
If the policy changes while you review, read the new preview before you confirm.

### After the answer

The App writes the answer on the request issue, for example "archfit: approved by \`octo\` with the passkey \`a1b2c3d4\`."
It puts the policy change on the `archfit/policy` branch, in a pull request titled **archfit: owners' answers to requests**.
Several answers can share that pull request.

The App merges the policy pull request when its checks pass and GitHub reports it mergeable. The request page then shows **Answered. The policy is updated.**
If GitHub requires a review or another check, the page shows **Answered, but GitHub has not merged the policy pull request.** Open the policy pull request and do what GitHub asks.
See [Configure the ruleset](#configure-the-ruleset) for the effect of required reviews.

After the merge, the App checks each affected pull request again. The request page shows one **Re-check** line for each, such as "pull request #42 passes".
If the line says "runs again after a new push", update the feature branch from the default branch and push it.
Only a fresh `archfit/gate` result on the current commit counts. Other errors on the pull request can still need action.

## Pull request and comment

**Who:** an author. You never sign in to the App.

On each pull request, the App publishes the `archfit/gate` check and one comment. The comment starts with the status, lists each error, and ends with one step for the author and one for the owner.
This comment is from a pull request that adds a dependency that the policy does not allow:

```text
## ❌ Archfit: fail, 1 error

`pkg/tc/netem.go:12` **graph** pkg_tc -> pkg_util is not an allowed dependency
- why: a new dependency between modules needs an owner
- balance: 9/10 (min 7): contract, pkg_util is low

**Author:** reply `/archfit request <why you need it>`. Do not copy the code.
**Owner:** nothing to do until a request exists.
```

To ask an owner, comment `/archfit request <reason>` on the pull request. An author or a collaborator with write access can do this for an error whose record allows a request.
If the result is not uploaded yet, the App holds the comment for that commit. If a new push replaces the commit, read the new result before you ask again.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/user-guide-check-dark.svg">
    <img src="assets/user-guide-check-light.svg" alt="Five check states on the left, and the conclusion of archfit/gate on the right. pass gives Success in both gate modes. fail gives Neutral in advisory mode and Failure in required mode. In required mode, a fail becomes waiting when open requests cover all its errors, and waiting gives In progress, which blocks a merge. unknown gives Action required in both modes. An owner step gives Action required in both modes. Two cases of unknown are neutral: the setup pull request, and an advisory report with no verdict yet." width="900">
  </picture>
</p>

| Status                  | Check title example                           | Conclusion, `gate: advisory` | Conclusion, `gate: required` | What to do                                                               |
| ----------------------- | --------------------------------------------- | ---------------------------- | ---------------------------- | ------------------------------------------------------------------------ |
| `pass`                  | `✅ pass`                                     | Success                      | Success                      | Continue the normal review.                                              |
| `fail`                  | `❌ fail, 1 error`                            | Neutral                      | Failure                      | Fix the code, or ask an owner, as the **Author:** line says.             |
| `waiting`               | `⏳ waiting, request #431`                    | Not used                     | In progress: blocks a merge  | Wait for the owner to answer the named request.                          |
| `unknown`               | `⚠️ unknown, no verdict`                      | Action required              | Action required              | Do the step that `next:` names. Unknown is never a pass.                 |
| An owner step is needed | `⏳ Waiting for an owner: Confirm the policy` | Action required              | Action required              | The owner opens the **Next:** link. See [Owner actions](#owner-actions). |

In advisory mode a `fail` stays `fail`, and the comment names the open requests. Only required mode sets `waiting`.
Two cases of `unknown` are neutral:

- The setup pull request before any policy is in force. Its title is **Setup check finished: review the proposed files**.
- In advisory mode, a verified report with no verdict yet, such as the first policy, or a policy that changed since the run. The check says why, and gives the next step.

An upload that the App cannot verify is always **Action required**. Examples are a workflow that differs from the default branch, a run from a fork, and an engine image that the App does not list.
For the meaning of each status, see [Statuses](https://github.com/coupling-dev/archfit/blob/main/docs/user-guide.md#statuses).

## Edit the policy YAML

**Who:** an owner. Use the editor for a change that no request asks for.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/user-guide-policy-pr-dark.svg">
    <img src="assets/user-guide-policy-pr-light.svg" alt="Four steps in a row. An owner answers a request, or edits the policy, with a passkey. The App puts the change on the archfit/policy pull request. When its checks pass and GitHub reports it mergeable, the App merges it and checks each affected pull request again. Four cases stop the merge, each with its next action. Your approval no longer holds, after the default branch changed: approve and merge again, or discard the change. #N changed outside Archfit, after a push to its branch: Restore #N. #N is approved and waits, as its last answer chose: approve and merge it now, or answer another request first. Answered, but GitHub has not merged the policy pull request, when GitHub requires a review or another check: open the policy pull request and do what GitHub asks." width="900">
  </picture>
</p>

1. Open **Policy** in the repository. Select **Edit**.
2. Change the YAML under **Policy YAML**.
3. Select **Preview the edit**. Read the complete diff against the open policy pull request, or against the default branch.
4. Select **Approve and merge with passkey**, and complete the browser prompt.

If the preview shows **Fix the policy**, correct each listed error, and select **Preview the edit** again.
The App puts the edit on the `archfit/policy` pull request, and merges it when its checks pass. Each edit needs your passkey.
To drop an edit before you approve it, select **Back to policy**.

**Policy** shows one of these banners when the policy pull request needs you:

| Banner                                                | Cause                                                              | Next action                                                                                                                                  |
| ----------------------------------------------------- | ------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------- |
| **Your approval no longer holds**                     | The default branch changed after your approval.                    | Read the diff against the current default branch. Select **Approve and merge #N (… lines) with passkey**, or **Discard the change instead**. |
| **#N changed outside Archfit**                        | Someone pushed to the branch of the policy pull request on GitHub. | Read the lines that **Restore #N** removes. Then select **Restore #N**.                                                                      |
| "#N is approved and waits, as its last answer chose." | The last answer asked to merge later.                              | Select **Approve and merge #N (… lines) with passkey** to merge it now, or answer another request first.                                     |

If required checks are pending on the policy pull request, wait for their result.

## Owner actions

**Who:** an owner named in the policy that was approved before the change.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/user-guide-outside-dark.svg">
    <img src="assets/user-guide-outside-light.svg" alt="Three states. The repository is in the flow, with the approved policy. A push changes .archfit.yaml on the default branch without an approval in the App. Then the repository is outside the flow: the App opens the issue archfit: the policy changed outside the flow, and every pull request is unknown. An owner opens Confirm the policy. Confirm with passkey keeps the change, and the App shows Policy confirmed. Revert with passkey goes back to the approved policy, and the App shows Policy reverted. If the change moved since the page read it, select Reload the change and confirm again." width="900">
  </picture>
</p>

A push can change `.archfit.yaml` on the default branch without an approval in the App. Then the repository is outside the flow:

1. The App opens the issue **archfit: the policy changed outside the flow**. "Every pull request is `unknown` until then."
2. Open the **Next:** link in the issue. The page is **Confirm the policy**.
3. Compare the files. To keep the change, select **Confirm with passkey**. To go back to the approved policy, select **Revert instead**, then **Revert with passkey**.
4. The App shows **Policy confirmed.** or **Policy reverted.** Checks of new uploads use that policy.

A revert can also take out earlier approved answers. Read each one in the preview before you confirm. A GitHub review alone cannot approve this change.

If the page says "The change moved since you looked. Reload it and confirm again with your passkey.", select **Reload the change**. The passkey binds the files that the page shows, and a GitHub ref can move after the App reads it.
If the page says "The repository no longer needs this action. Reload the page.", another owner already acted. Select **Open the repository**.

### Workflow changes

A pull request that changes `.github/workflows/archfit.yaml` needs an owner approval. The check title is `⏳ Waiting for an owner: Review the workflow change`.
Open the **Next:** link. The page is **Approve the workflow change**. Read the diff and the head, then select **Approve with passkey**.
A change of only the Action ref to an accepted release needs no approval.

An approval of a first policy or of a workflow change covers the whole head of the pull request, code included.
Keep other code out of that pull request. A new push needs a new approval.

A pull request that changes both the policy and the workflow needs a combined approval. It passes the check on that head only.
After the merge, checks are `unknown` until an owner selects **Confirm the policy**, even when the merged files equal the approved files.
If the pull request merged already, open **Home** to check activation.

## Configure the ruleset

**Who:** an owner sets `gate: required`, and an admin adds the ruleset.

1. **Owner:** on **Home**, under **Require the archfit/gate check**, select **Make the check required**. Read the diff, then select **Approve with your passkey**. The App opens a pull request that sets `gate: required`, and merges it when its checks pass.
2. **Admin:** in GitHub, open **Settings → Rules → Rulesets**. Create or edit a branch ruleset for the default branch, with **Enforcement status** set to **Active**.
3. **Admin:** do each row that Home lists, then select **Check again**. The App only reads the settings. A row that it cannot read shows **verify in GitHub**: check it by hand.

| Home row                                     | In the GitHub ruleset                                                                                                       |
| -------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------- |
| **Require archfit/gate**                     | Tick **Require status checks to pass**. Add `archfit/gate`, with the Archfit app as its source.                             |
| **Require a pull request before merging**    | Tick **Require a pull request before merging**.                                                                             |
| **Keep the App subject to branch rules**     | Remove the Archfit app from **Bypass list**.                                                                                |
| **Administrator bypass** (optional)          | Keep a bypass for administrators only, for emergencies.                                                                     |
| **GitHub pull request approvals** (optional) | Set **Required approvals**. See the choice below.                                                                           |
| **Restrict .archfit.yaml**                   | A push ruleset that restricts `.archfit.yaml`. Only some private and internal organization repositories have push rulesets. |
| **Let the App write policy pull requests**   | Add the Archfit app to **Bypass list** of that push ruleset, with mode **Always**.                                          |

If the `archfit/gate` check is not listed yet, run the Archfit workflow on a pull request first.

The owner approval in the App and a GitHub review are separate. Neither one replaces the other. Choose the count of required GitHub approvals:

- Keep your count. Feature pull requests keep their reviews. A person must also approve each policy pull request before the App can merge it. An approving review starts a merge attempt if the App gets review events. Otherwise the App tries again in its hourly sweep, or after a push to the default branch. A person with merge rights can also merge it.
- Set it to 0. The App merges the policy pull request when its checks pass. The count applies to every pull request on the branch, so feature pull requests lose the review requirement.

If the count is more than 0, Home shows "GitHub requires pull request approvals. These are separate from the Archfit owner approval." and keeps the step open.

### Merge queue

A merge queue tests the combined changes on a group commit. A passing check on the feature branch does not count for that commit.

1. **Admin:** add the `merge_group` trigger to the Archfit workflow. See the [Action workflow reference](https://github.com/coupling-dev/archfit-action#workflow).
2. **Admin:** in the branch ruleset, require `archfit/gate` and turn on **Require merge queue**.

Each group needs its own result. If GitHub rebuilds the group, queue the pull request again.
If the group never gets a result, check the workflow trigger and the target branch. If the App cannot read the queue, ask the operator to check the **Merge queues** permission.

## Expiry and drift

An exception holds until the end of its date, in UTC. Seven days before the date, the App opens the issue **Archfit: exception `<rule>` `<place>` expires on `<date>`** with the label `archfit-expiry`.
Before the date, fix the code, or ask an owner to change the date in a reviewed policy pull request.
After the date, the App takes back the old result and asks for a new run. While the code still breaks the rule, the check is `fail`.

A result for the default branch can find drift. The App then opens the issue **Archfit: drift on `<branch>`** with the label `archfit-drift`.
Fix the code and run the workflow again. The App closes the issue when a new default-branch result has no drift and no unread places.

## Find your way in the App

The hosted App is at [app.coupling.dev](https://app.coupling.dev). Sign in with GitHub.

| Page             | Path                             | Use it to                                                                     |
| ---------------- | -------------------------------- | ----------------------------------------------------------------------------- |
| **Needs you**    | `/`                              | See each request and owner action that waits for you.                         |
| **Repositories** | `/repositories`                  | Select a repository.                                                          |
| **Home**         | `/r/<owner>/<repo>`              | Follow the setup steps, the ruleset rows, and the module map.                 |
| **Policy**       | `/r/<owner>/<repo>/policy`       | Read the owners, the allowed dependencies, and the exceptions. Edit the YAML. |
| Request          | `/r/<owner>/<repo>/requests/<n>` | Answer request `<n>`.                                                         |
| Pull request     | `/r/<owner>/<repo>/pull/<n>`     | Read the same result as the comment on GitHub.                                |
| **Passkeys**     | `/r/<owner>/<repo>/passkeys`     | Register, add, or remove passkeys.                                            |

If a repository is missing, ask an admin to check your GitHub access and the App installation.

## Remove the App from a repository

**Who:** an admin.

1. Remove the `archfit/gate` requirement from each ruleset that has it. If you do not, the required check stays pending and blocks merges.
2. Remove the repository from the App installation in GitHub.
3. Remove the Archfit files in a reviewed pull request. See [Remove Archfit](https://github.com/coupling-dev/archfit/blob/main/docs/user-guide.md#remove-archfit).

## Troubleshooting

Use the check and the run of the current commit of the pull request. A result for an earlier commit does not apply.

| What you see                                            | Cause                                                                   | What to do                                                                                                  |
| ------------------------------------------------------- | ----------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------- |
| **Waiting to be admitted**                              | An operator has not admitted the account.                               | [Request beta access](#who-the-app-serves). A new workflow run does not give admission.                     |
| A green Actions job, but no `archfit/gate` check        | The workflow ran before the App was installed or admitted.              | [Recover a setup result](#recover-a-setup-result).                                                          |
| **Setup check finished: review the proposed files**     | The setup pull request has no policy in force yet.                      | Review the files, then merge. See [Install and set up](#install-and-set-up).                                |
| `unknown`, or an upload that the App cannot verify      | Evidence is missing, or an input differs from the protected one.        | Do the **Next:** step. A missing verdict is never a pass.                                                   |
| "The change moved since you looked."                    | A file changed after the page read it.                                  | Select **Reload the change**, and review the new diff.                                                      |
| The policy pull request does not merge                  | GitHub requires a review or a check.                                    | Open the policy pull request, and do what GitHub asks. See [Configure the ruleset](#configure-the-ruleset). |
| A required check stays pending after you remove the App | A ruleset still requires `archfit/gate`.                                | [Remove the requirement](#remove-the-app-from-a-repository) from each ruleset.                              |
| `/archfit request` gets no reply                        | The workflow on the default branch names another App, or no `endpoint`. | Ask an admin to check the `endpoint` input of the workflow.                                                 |
| A merge group has no result                             | GitHub rebuilt the group, or the trigger is missing.                    | See [Merge queue](#merge-queue).                                                                            |

### Recover a setup result

A workflow that ran before you installed the App has a green job but no App result.

1. With write access, open the Archfit run of the current commit in **Actions**.
2. Select **Re-run all jobs**.
3. If there is no run, or GitHub offers no re-run, push a new commit to the setup branch.
4. Read the `archfit/gate` check and the App comment of that commit.

For admission, tokens, and other operator work, see the [operator guide](operator-guide.md).
