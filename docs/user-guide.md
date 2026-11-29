# User guide

This guide is for repository administrators and policy owners using Archfit 4. The App checks changes against `.archfit.yaml` on the protected default branch. It records owner answers and carries policy changes in a pull request. See [architecture](architecture.md) for the trust boundary and failure handling.

The App accepts the engine releases and Action commits that its [release manifest](../internal/wire/manifest/manifest4.json) lists, by their exact identities. A workflow that pins another Action commit gets no verdict. Operators admit installations and confirm first passkeys; their steps are in the [operator guide](operator-guide.md).

## First 15 minutes

From nothing to a first answered request. Each step links to its section.

**1. Set up advisory checks (about 5 minutes).**

- On the default branch, run `archfit setup`; no separate `init` is needed. If there is no policy, the first run prepares files locally. Review the policy and hook files; nothing has been pushed. Run setup again to publish the setup branch and open a pull request, or follow the compare link to open it yourself.
- Install the App from the link setup prints ([Install and set up](#install-and-set-up)). When the App has the expected setup result, the check is neutral and says **Setup check finished: review the proposed files**. If it asks for a rerun instead, follow that instruction first.
- Merge the setup pull request. Checks are now advisory: they report on each pull request and never block a merge.

**2. Ask for the first request (about 2 minutes).**

- Commit and push the feature change and open its pull request. Run `archfit check` on that checkout. It names each error and its `next:` step. The CLI needs a current local result, not the result on GitHub.
- When the check asks for an owner, run `archfit request -m "<why you need it>"`, or comment
  `/archfit request <why you need it>` on the pull request. A comment posted before the check has a result is held
  and filed when the result arrives ([Pull request and comment](#pull-request-and-comment)).
- The App opens a request issue and assigns the owners. Select **Review and answer in Archfit** in the issue. On an author-filed issue, the App posts that link as a reply. The pull request comment names the request.

**3. Give the first answer (about 5 minutes, owner).**

- Once per repository, a repository administrator listed in `owners` approves the first policy with a passkey. Until then the request
  page shows **Approve the first policy** instead of the answers.
- The first passkey needs a one-time token from an Archfit operator ([Register a passkey](#register-a-passkey)).
- First-policy approval does not grant the requested dependency. Return to the request and review the affected pull request on GitHub. Choose an answer and confirm it with the passkey ([Answer a request](#answer-a-request)). The
  App opens and merges the policy pull request.

**4. Re-check (about 1 minute).** The App runs the pull request's check again with the new policy. Usually the author need not push. If the request page asks for a new push, update the feature branch and push it. Check the original pull request for the new verdict; once it passes, continue normal review and merge.

To make the check block merges later, see [Configure the ruleset](#configure-the-ruleset).

## Install and set up

For the end-to-end route, see [Try it on your pull request](https://github.com/coupling-dev/archfit/blob/main/docs/try-it-on-your-pull-request.md).

The account must be admitted to the beta. If it is not, [ask for beta access](https://github.com/coupling-dev/archfit/issues/new?template=beta-access.yml). If you are not an organization administrator, GitHub sends your install request to its administrators; send one of them the [install link](https://github.com/apps/archfit-review/installations/new).

The App reads version 1 `.archfit.yaml` and does not generate the policy or workflow. Verify the workflow and engine are approved in the App's release manifest.

Advisory checks can start without owner approval or a passkey. Answers to requests cannot: an owner answers a request only after a repository administrator approves the first policy, so approve it before the first request needs an answer. Until then the request page links to **Approve the first policy** instead of offering answers, and the pull request comment names that step as **Next**. For required mode, a repository administrator named as an owner in the proposed policy must approve the first policy with a passkey. See [Register a passkey](#register-a-passkey) and [Configure the ruleset](#configure-the-ruleset). The owner action supports a same-repository open pull request when the default branch has no valid policy, or the current default-branch policy otherwise. Follow **Review and approve** from Home when you have a passkey, or **Review proposed files** without one. The pull page uses **Review first policy**. The App resolves the correct destination for eligible viewers; other viewers see which role can act.

After installation on an admitted account, the App looks for an open same-repository pull request from `archfit/setup`.
It asks GitHub to re-run the check suite. If GitHub refuses or no suite is available, the App comments
with the next step. If a run exists, open the workflow run and choose **Re-run all jobs**. An earlier green job did not publish a result to this App. Without a run, push a new commit on the setup branch. Read the App comment for the current commit before merging.

When the App first sees an open `archfit/setup` pull request in the same repository, it posts one welcome comment.
Merge it to start advisory checks; an owner can make the check required later. The repository Home shows the
weekly counts of recorded checks: checked, quiet, and asked. Some checks may be missing. If the counts are unavailable,
Home says so instead of showing zero.

After an owner approves the onboarding pull request, the App sets `archfit/gate` to success on that exact head, bound to the approved policy and workflow digests. This is the owner's approval, not an engine pass; run diagnostics remain visible in the pull request comment. Merge the pull request to activate change control. You can require `archfit/gate` before or after activation. A new head needs a new approval.

The App's setup API reads the policy and workflow at one default-branch commit and reports admission, first approval and ruleset advice. It does not change GitHub rulesets. Home keeps setup visible until the applicable required-check settings are confirmed, even after owner approval. A proposed policy or workflow is labelled as present in its PR, not yet on the default branch. Unavailable ruleset features do not block setup progress; unknown settings still need an administrator to check them. Setup progress is not an enforcement verdict.

**Owner approval** distinguishes a pull request the owner approved from active default-branch files.
**Approved for pull request #N. Waiting for merge.** means the current head and both file digests match the
recorded approval; no second approval is offered. After a known merge, **Approval recorded; checking
activation** remains until push processing confirms activation. A changed head needs a new approval, and
**Could not confirm approval** is not success. A first approval of an existing default-branch policy can take
effect without a pull request merge.

Setup has four steps. Each shows one chip: **done**, **to do**, or **after step N** when it waits for an earlier
step. A done step collapses to one line; select **Details** to open it. Step 4, **Require the archfit/gate
check**, is done when the App confirms both required pull requests and the `archfit/gate` check on the default
branch. Missing settings keep it **to do**. It does not wait for approval.

Each ruleset row ends with one word: **on**, **off**, **optional**, **verify in GitHub** or **does not apply**.
**Optional** rows, such as bypass lists and approval counts, do not hold step 4 back. **Verify in GitHub** means
the App could not read the setting, so it is not a successful check. The App deliberately lacks Administration
permission: inspect each default-branch ruleset's **Bypass list** yourself and keep it empty or
administrators-only for emergencies. The shared GitHub steps appear once under step 4; each row names only what to
tick. After saving changes on GitHub, select **Check again** to read the settings again; it changes nothing in
GitHub. A policy-push row appears only when it applies to the repository.

When setup is complete, Home shows one line, **Setup complete · archfit/gate required**, with the details behind a
disclosure.

With no passkey, step 3 says that your first passkey needs a one-time token from an Archfit operator and offers
**Request the token** (see [Register a passkey](#register-a-passkey)). This does not prevent reading the review. An
unreadable passkey inventory is shown separately from an empty inventory. **Manage passkeys** is a secondary link.

Step 2, **Open a pull request with both files**, is done when an existing setup pull request is open or when both
files are already on the default branch. That does not mean the pull request is approved or merged. **View pull
request #N on GitHub** opens an existing workflow pull request. When no setup pull request exists and files are
missing, **Create a pull request on GitHub** opens the compare page. An administrator must enable the required
check in the repository settings: the App cannot change rulesets without Administration permission.

For a workflow change, an owner named in the approved policy can follow the review action from Home or **Review workflow change** from the pull page. Being a repository administrator alone does not qualify. You can read either review before registering a passkey; the final approval still requires one.

## Repositories

Open `/repositories` after signing in to choose a repository. Each row shows the repository's **State** (`clean`, `drift`,
`expired`, `changed outside the flow`, `advisory`, `not set up` or `unknown`) and its **archfit/gate** check: **required** when
GitHub requires pull requests and the check on the default branch, **not required** when either is confirmed off,
and **not confirmed** when the App could not confirm it. The rows appear first; **Checking…** stands in the
**archfit/gate** column until the App has read each repository's settings, and the check and **Next step** fill in
then. A **Next step** appears only while setup is incomplete. **advisory** appears with the check, as on Home: before
the check is read, such a repository shows **not set up**. The App reads the check of the first 25 repositories; the
others keep **not set up**. The **Not set up** filter does not list **advisory** rows.
Open `/` for **Needs you**, the owner queue across repositories. Each row names the step
(**Review the workflow change #413**, **Confirm the policy**), the repository, how long it has waited, and links to the
page that resolves it, so you need no URL. The longest wait is first. A step with no recorded time, such as a policy
changed outside the flow, has no wait and comes last. A repository with no approved policy has a row only when requests wait on its first approval: **Approve the first policy**, waiting since the oldest of them. The App reads the first 25 repositories with an approved
policy; when it cannot read a repository, or reads fewer, a line under **Needs you** says so. When nothing waits and the read is complete, the page says **Nothing needs you.** When no repository is installed, it shows the first-run steps and an install link.
A repository whose installation no operator has admitted shows **not admitted** and links to the beta access request; an operator admits, and an owner
approves. The **Repositories** link in the header opens the list. `/repos` is not an alias; it shows **Page not available**.

When you come back to the repository list, a repository's Home, its policy or a pull request page you already opened in
this tab, the App shows the last answer at once and a **waiting** line says it is reading the current one. The page then
changes to the current answer. If the current answer cannot be read or is refused, the page shows that instead of the old
answer. The App keeps these answers in memory only; a reload or **Sign out** drops them. Owner actions, requests and
passkey pages are always read fresh.

## Home and the map

Open `/r/<owner>/<repo>` for **Home**. The title is the repository. Under it, one status shows the repository
state (`clean`, `drift`, `expired`, `changed outside the flow`, `advisory`, `not set up` or `unknown`) and one sentence that
says what it means. Next to the title sit at most two buttons. The primary button is the oldest item that waits
for you, such as **Review workflow change**, or else the action of the setup step you are on, such as
**Create a pull request on GitHub** or **Open ruleset settings**. With nothing to do there is no primary
button. **View policy** appears only when the default branch has a policy. A button that leaves for GitHub
shows an external-link icon.
Owner steps come first in **Needs you**, so the primary button is the oldest owner step.

**Needs you** comes directly after the head and appears only when something waits. It lists open requests,
exceptions near their date, drift and owner actions, one row each with an icon for its kind. Each item opens its
page, or its GitHub issue. A request's record folds away. Setup comes after **Needs you**. Before the first
policy is approved, Home shows the setup steps, what is missing and the ruleset advice instead of the map.
The review link opens a read-only page; the note under the status says that approval needs your passkey, or, when
you have none yet, that step 3 starts the request for your first one.

After the setup pull request is merged, an advisory policy and the workflow are on the default branch, and the
checks report on each pull request without blocking a merge. Home then says **advisory**: _Advisory checks are on:
they report on each pull request and do not block a merge. Next: approve the first policy; an owner can answer
requests after that. Then make the check required._ A required policy that no owner approved stays **not set up**:
its checks give no verdict until the approval.
Owner actions open the pages below.

![Home: a request and the map](images/home.png)

**The map** starts with **Matrix**, including on phones. **Diagram** is the second view; the browser remembers
your explicit choice when local storage is available. Matrix needs no diagram layout worker.

The matrix shows **Policy and review status**, not observed imports. Rows are sources and columns are targets:
**row depends on column**. Both axes use the same order: policy layer order (outer first), then module name.

| Symbol | Meaning                                                              |
| ------ | -------------------------------------------------------------------- |
| ✓      | An allowed dependency in the policy.                                 |
| ×      | One a rule denies.                                                   |
| ?      | A requested dependency.                                              |
| !      | Drift.                                                               |
| ◷      | An exception. Within seven days of its date, or past it, the cell is ringed. |

From 12 modules the matrix is compact: 32 px cells, vertical column names and a 220 px row header, so 24 modules fit
a laptop page without horizontal scrolling. Names break only after `_` and `-`; hover a name for the full text.
A cell shows its strongest status (drift, deny, request, allow) and, when it has several statuses, how many. A later
exception is grey and does not change the symbol. An exception with no date is never read as a pass.

A blank means **the matrix shows no status for this pair**. It does not mean the dependency is allowed, and a deny rule may still apply. Deny status is
only known for touched, requested or drift pairs; **About this view** explains this. Every status remains in the cell's
accessible name and in its details, including multiple rules, requests and exception dates. Select a cell for details.
Tab enters the table; arrow keys move between cells (the shaded diagonal is skipped), Enter opens details, and Escape
closes details and returns focus. A repository with one module shows "One module is declared, so there is nothing to draw."

Headers stay visible while the table scrolls in either direction. From 12 modules, search names or layers, focus on
explicit inbound/outbound neighbors, collapse layers, or use **With denies, requests, drift or exceptions** to show only
modules with those statuses. Filters use the same modules on both axes; **Reset filters** restores all.

**Diagram** loads the SVG and its layout worker only when selected, including on phones. It shows declared
volatility. Its line precedence is drift, deny, request, exception, allow: unlike Matrix, it draws only one
status per pair. Use Matrix for complete pair details, including when the diagram cannot load.

![Diagram: modules by layer, with the legend and toolbar above](images/diagram-1280.png)

The diagram sits in a box of fixed height, so the page does not grow with it. It opens with module names at
least 11 px high. Layers with many modules wrap into rows, so a large repository still fits about one page wide.

Until you pick a module, the diagram draws one line for each pair of layers, in the margin on the left, with
the number of dependencies it stands for. The line takes the strongest kind among them (drift first). Picking a
module draws its own lines.

- **Move:** drag, or use the arrow keys on the focused diagram.
- **Zoom:** Ctrl or Cmd with the mouse wheel, pinch, double-click, the **+** and **−** buttons, or the **+** and
  **-** keys. A plain wheel keeps scrolling the page.
- **Fit** and **100%** reset the zoom; **0** fits from the keyboard. **Full screen** fills the screen where the
  browser allows it.
- **Focus a module:** click it, or Tab to it. Its own lines appear, the rest dim, and each line is named by
  both ends, for example `handlers → api · exception until 2027-01-15`. Click it again or press Esc to clear.
- **Find a module:** type or pick a name; the diagram moves to it and focuses it.

An arrow points at the module it depends on. The outer layer is on top. The lines are allowed dependencies,
not observed imports.

On request pages, the map has **Show the map as a list** and **Show the map as a diagram** disclosures.
The diagram is closed at every width, so no layout worker loads until you open it. Below 720px the list opens
first. The list remains available if the layout worker fails.

Use **Skip to main content** (the first keyboard link) to bypass the header. Theme and action controls have
larger hit areas on narrow screens and touch devices. Request fields use the selected light or dark theme.

## Policy

The repository tabs are **Home**, **Policy** and **Passkeys**. Policy starts with owners, layers in inner-first order, **The check**,
and counts. **The check** is the `gate` key: `advisory` means rules are reported and `archfit/gate` does not fail; `required`
means a failing rule makes `archfit/gate` fail. Whether GitHub requires the check is shown on Home.
**Ask and deny rules** counts the rules set to `ask` or `deny`, not off settings or notes.

A repository with no `.archfit.yaml` on its default branch shows **No policy on the default branch yet.** with
**Continue setup**, which opens Home. A repository you cannot see shows **Page not available**.

Search filters rules, exceptions, and modules without changing the totals. Each rule is named by its id, as on the
pull request and request pages. Expand a rule for its scope, **Why**, and **Instead**. A note is **Not checked**: it
tells the reader what to do.

Exceptions are grouped by rule, largest group first, with a count for each (for example **coupling · 62**). Expand a
group to see its exceptions. The first 20 rows show, then **Show all**. A column appears only when a shown row has its fact: **Expiry** when an end date
exists, **Request** when a request link exists. Exceptions without an end date say so once above the table. Exceptions
show server-supplied days remaining, including today in the next 30 days. Bars appear only when a shown row has an end
date and show the remaining days capped at 30, not exception age.
Request links appear only when the response supplies a safe destination.

The module table follows the rules and exceptions. Expand a module for its public part, its model part (version 1), volatility, and subdomain. A module that declares neither is public as a whole; a module that declares only a model part has no public part.
**Show graph** is closed by default at every width, and its layout worker loads only when it opens. It uses the same
map as Home: module names are shown in full, layers are bands, and it draws allowed dependencies, not measured
imports. Select a module to see what it depends on and what depends on it, below the graph; **Show in the table**
opens its details in the table. Search filters the table, not the graph. Dependency targets missing from the module
list are reported, not invented.

**View source** opens **Show raw YAML**. **Copy digest** copies the complete digest; clipboard refusal leaves the value
selectable. **Edit** appears only when change control is available. The existing edit and passkey flow is unchanged.

Additional examples: [phone](images/policy-mobile.png), [dark phone](images/policy-mobile-dark.png),
[expanded graph](images/policy-graph.png), [phone graph](images/policy-graph-mobile.png), and [expiry states](images/policy-expiry.png).

![Policy: modules, rules and exceptions](images/policy.png)

### Edit the policy YAML

![Policy YAML edit and preview](images/policy-edit.png)

Owners can edit here. Open **Edit** to start from the open policy proposal's file, or from the default branch when no
proposal is open. The editor accepts a whole file up to 32 KiB. **Preview the edit** lists every decoder error by line,
such as **Line 4: `foo` is not a policy key.**, and shows the App's text diff against the open policy pull request's
file, or against the default branch when no proposal is open; the heading says which. A file equal to the open
proposal's is refused with **Nothing changed against the open policy pull request.**: no approval, no comment and no
branch write. Check path globs locally before approval:
`archfit check --policy <file>`.

Text diffs show separate hunks with old/new line ranges and three unchanged lines of context.
`-` means removed, `+` means added, and a leading space means unchanged. Line-ending annotations
identify LF/CRLF changes and a missing final newline. Tabs, backslashes and non-printing characters
use visible escapes; file content is text, not HTML. Very large replacements can show the whole
changed block instead of a minimal diff; no changed bytes are omitted.

While a policy pull request is open, the policy page shows it above the policy, with its change against the default
branch and one next action:

- **Approved, waiting for the checks**: **Next: nothing for you.** The App brings the pull request up to date with the
  default branch by itself and merges it when GitHub allows (see below). No button.
- **Approved, waiting** because its last answer chose merge later: **Approve and merge #N (k lines) with passkey**
  approves the pull request's file as it is and merges it now.
- **Your approval no longer holds**: the policy on the default branch changed after the approval. A code-only push
  never does this. The change is still in the pull request; the diff shows what it would merge on the current policy.
  **Approve and merge #N (k lines) with passkey** approves it again. **Discard the change instead** lists the lines
  that discarding removes from the pull request before you discard them.
- **#N changed outside Archfit**: someone changed the `archfit/policy` branch on GitHub. **Restore #N** writes the
  branch again from the recorded approvals only, and lists first the lines it removes. It approves and merges nothing.

The passkey of **Approve and merge #N** is bound to the digest of the file the page shows and to the default branch's
head; a different file or a moved default branch refuses it. The edit form waits while the pull request needs one of
these decisions.

Every edit needs your passkey, even one that tightens the policy. **Approve and merge with passkey** appends it
as the last change in the App's `archfit/policy` pull request. Its comment names the owner and the passkey.
The merge push consumes the approval once.

The App owns its pull request's git steps. When the branch does not contain the default branch's head, it writes the
same policy bytes as one new App commit on that head, sets `archfit/gate` and checks the digest again. The approval
binds the policy bytes, not the commit, so it stays valid. The App then merges the pull request when GitHub reports it
mergeable: right after the answer, on each default-branch push, at the hourly sweep, and, when the App is subscribed to
check suites, as soon as the checks finish. Nobody updates the branch or merges by hand. When GitHub has not merged it
yet, the answer shows a warning with GitHub's reason, such as **required checks or reviews have not passed yet**.

If the starting file changed, the App says **the policy changed; reload**. Reload and read the preview again.
A change of the policy on the default branch before the merge voids the edit's approval; a code-only push does not.
The App does not replay a whole-file edit on a changed policy; the policy page says the approval no longer holds and
offers to approve the pull request again. This is the fail-closed reading of D9, not a comparison of whether the new
policy loosens or tightens a rule.

## Configure the ruleset

On the default branch, require pull requests and the `archfit/gate` check from this App's integration. Set required GitHub approvals to **0**. Do not make the App a bypass actor on the branch ruleset: bypass would also bypass the required check. Keep an administrator bypass covering each applicable branch ruleset as an emergency path. The App cannot always read bypass actors; an unknown result is not confirmation. Ask an administrator to check them.

For an organization-owned private or internal repository, a supported push ruleset can restrict `.archfit.yaml`. The App needs an **always** bypass on that separate push ruleset to write approved policy proposals. This does not grant it a branch-ruleset bypass. The setup API reports the rules it can read; it does not apply them.

## Merge queue

The App accepts a `merge_group` upload and binds it to GitHub queue authority. Require `archfit/gate` on the default branch ruleset for the queue as well. The workflow must run for merge-group events.

## Owner actions

On GitHub, a check that waits for a person says so and links straight to the page that resolves it. The check
title reads `⏳ Waiting for an owner: <action>`, and the summary and the pull request comment start with
`**Next:** [<action>](<page>) (owner, passkey)`; the comment is headed the same way and folds the records into **Details**. The check's **Details** link opens the same page. A branch behind the default branch is told to update the branch, with no owner link. The links are:
**Review the workflow change** (`/owner/workflow?pull=<number>`), **Confirm the policy** (`/owner/confirm`, also the first
line of the issue the App opens when the policy changed outside the flow, with a link to revert it) and **Approve the
first policy** (`/owner/first`, with `?pull=<number>` for an onboarding pull request). Status markers are `✅` pass,
`❌` fail, `⏳` waiting and `⚠️` unknown. The owner approval check says `✅ Owner approved this head (not an engine pass)`
and keeps the fingerprints in a collapsed block.
The App's own policy pull request waits for an owner on the **Policy** page, not on these pages: an approval that no longer holds,
a merge GitHub refused, or a branch changed outside Archfit each shows there with its one next action (see
[Edit the policy YAML](#edit-the-policy-yaml)).

The pull request page puts the owner step first as the primary button while one waits, including before any check has reported.

Each page is titled with its action, such as **Approve the first policy**, and names the repository and the pull request
when there is one. It then shows the status, as `unknown — <why>`, and the files. The GitHub pull request and
**View policy** links are secondary navigation. The button after the files (**Approve with passkey**, **Confirm with
passkey** or **Revert with passkey**) is the only strong action and asks for your passkey before it submits. GitHub
issue links and direct loads use the same pages.

A policy changed outside the flow is one the default branch received without an owner's approval. **Confirm the
policy** keeps that change and makes it the approved policy. **Revert the policy** restores the approved policy. Each
page links to the other.

For a workflow change, **unknown** means no verdict until the change is approved: the App cannot use the
changed workflow's result without your approval. When the pull request also changes the policy (its branch changed
`.archfit.yaml` since it left the default branch), your approval is the verdict: the App sets `archfit/gate` to success on that exact head, as for an onboarding pull
request, because no engine run can judge the change. The approval covers the whole head, code included, so such a pull
request should change only the policy and the workflow. A new head needs a new approval. After the merge, the App
treats the new policy as changed outside the flow until an owner confirms it. The workflow diff compares with the named default-branch
commit; the policy diff compares with the named pull-request base commit. Added and removed lines have
`+` and `-` signs and green and red backgrounds, with a legend. An unchanged policy appears as a compact
row, but its bytes are still included in the approval. Unchanged from the pull-request base does not mean
previously approved. The confirmation names both files, the pull request number and its head commit.

**Full files and approval details** opens the complete file versions, grouped by file and labeled by version
and commit. Use these to inspect unchanged lines or compare another copy. Each version's **Technical details**
contains its SHA-256 fingerprint, which identifies its bytes; you do not need to compare fingerprints to approve.

**Why a passkey?** explains that GitHub sign-in identifies your account, which an agent can also use.
Your passkey adds a separate confirmation for these file versions. Read both files before confirming a workflow
change. Approval does not mean the check passed. If a passkey is unavailable, use a second registered passkey;
GitHub sign-in alone cannot replace this confirmation.

| Action                                                 | Path after `/r/<owner>/<repo>`  |
| ------------------------------------------------------ | ------------------------------- |
| Approve the first policy on the default branch         | `/owner/first`                  |
| Approve the first policy in an onboarding pull request | `/owner/first?pull=<number>`    |
| Approve a workflow change                              | `/owner/workflow?pull=<number>` |
| Confirm a policy changed outside the flow              | `/owner/confirm`                |
| Revert a policy changed outside the flow               | `/owner/revert`                 |

The first approval has no previously approved policy: every policy line is shown as an addition.
Only a repository administrator named in that policy can make it. Other actions require an owner
of the previously approved policy, not an owner added by an outside-flow change.
A revert shows the exact policy it will write, including earlier approved answers kept from the open
policy pull request. It also shows those answers relative to the approved policy and names that pull request.
An approval does not mean the check passed. For first-policy and workflow pull-request approvals, the outcome
says whether a new run was requested, is pending, or could not be started. First approval on the default
branch and confirm do not report each re-run outcome.

**Known limits:** Submit re-reads the displayed files, refs and open proposal answers before the passkey is
consumed. A difference refuses the action and asks you to reload. GitHub and the Store do not provide one
atomic snapshot: a ref can still move after the last read. Proposal consumption re-checks its files and
digest, and outside-flow reconciliation surfaces a later default-branch policy change. The passkey binds
the displayed view; it does not remove this residual window or prove that the owner read the files. A file
that is not valid UTF-8 cannot be displayed or acted on from these pages; use the existing M2 owner-action
API flow referenced by the GitHub issue instead.

### Unavailable policy or owner action

If the policy cannot be read, **View current setup** leads back to Home. The Policy page does not infer
whether an invalid policy is still being prepared in a first-policy pull request. An unavailable
editor leaves the policy read-only and shows the server's reason. It does not ask you to fix YAML
just because setup has not finished.

An old owner-action link keeps its title and says why there is nothing to do, in one notice with one button. For
example: **The first policy is already approved.**, **Nothing to confirm: the policy has not changed outside the
flow.**, **Nothing to revert: the policy has not changed outside the flow.** or **Nothing to approve: pull request
#213 is merged.** A merged pull request is a normal state, not an error. **Open the repository** (or **Open pull
request #213**) is the next step; do not reload the action. A changed artifact still prevents submission; **Reload
the change** fetches the new contents before you confirm anything. Policy and Owner read/service failures offer **Try
again**; not-found and stale-action states do not.

**Page not available** uses the same message for a missing resource and one your account cannot access.
Its **Repositories** link returns to `/`. For a repository you can see, a missing pull request or request says so, and any other missing page of it (for example a policy or an owner action) says it was not found in that repository. Each names the repository and offers **Back to <repository>**, with the repository tabs. A repository you cannot see gets the generic message and no tabs, so the page never shows that it exists.

## Register a passkey

![Passkeys page](images/passkeys.png)

Your first passkey needs a one-time token from an Archfit operator. Home's owner-approval step and the owner page
say so before you approve, and their **Request the token** starts the request; **Passkeys** offers the same as
**Request confirmation**, and returns the same attempt. Send the installation and attempt IDs through the private
channel you used to join the beta. The operator confirms who you are and sends a token. Enter it in **Token from
the operator** and select **Confirm and register a passkey**; the browser prompts at once. The token is single-use and
valid for 10 minutes, and five wrong tokens lock the attempt for 15 minutes. If registration fails after
confirmation, request confirmation again and ask for a token for the new attempt. Never put a token in a URL, a GitHub
issue, a pull request, a ticket, a shared document or a screenshot. The operator's steps are in the
[operator guide](operator-guide.md).

Open `/r/<owner>/<repo>/passkeys` after signing in. Your passkeys work in every repository of this account where the policy names you as owner. They do not grant access or an owner role. A policy owner can register a passkey; before the first policy, a repository administrator can register one. Follow the browser's registration prompt. Registration opens a GitHub issue notifying the user and owners. A second passkey and each removal require an existing passkey. The App uses user verification for the assertion; it does not prove that the owner read the request.

Each passkey is listed by the date it was added, its last use, and a short ID. **Remove** names its passkey for screen readers.
Removing your last passkey needs a confirmation with an existing passkey and opens an issue for the owners. The sentence beside **Remove** says you need a passkey to confirm an approval.

The Owner and Policy editor links preserve their return path. After successful registration, the App returns to that page, where you must still read and confirm the action. The passkey page also accepts `?return=` with an encoded same-repository request, owner action, or policy-editor path. Other destinations are ignored; failed registration never redirects.

## Answer a request

![The answer page of a request](images/answer-page-open.png)

A worker can comment `/archfit request <reason>` on a pull request, or file a request through the CLI. The App creates or joins request issues. CLI-filed measurements are marked **as reported**, not verified.

1. From the request issue, follow **Review and answer in Archfit** to `/r/<owner>/<repo>/requests/<number>`. Use **Review pull request #N on GitHub** to inspect each linked code change before choosing an answer. The title is the question, for example **May pkg_tc depend on pkg_util?** Under it: the request number and its status, the author's reason, and the story of the change (change, check, ask, answer, policy, re-check) with the current step marked. **Evidence** shows where the code is, the rule, the balance and the request issue. Numbers without a confirming pull request remain **as reported**. A balance from engine 0.9.0 names its inputs, for example `9/10 (min 7): contract, pkg_util is low`.
2. Read the answers. Each one says what it does before you choose it: how many lines it adds to the policy, which open pull requests then pass, and which still have errors. The page reads these effects when it opens; nothing is answered by reading them. A request about a dependency offers **Allow**, **Allow until a date** (the date starts 90 days from today; it must be in the future and at most 365 days away) and **Reject, and say what to do instead**.

   A request for a use past the declared public and model parts of a module (engine 0.9.0) is never approved as such. It offers **Make it public**, **Allow until a date** and **Reject, and say what to do instead**, and a smaller **Declare it as shared model**. The declarations appear only when the request names the package.
3. Choose an answer. **Show the change to the policy and the pull requests** opens its diff and the affected pull requests, each with links to Archfit and GitHub. Editing the date or the text reads the effect again.
4. Confirm. **Answer with passkey** confirms an answer that loosens the policy; a reject needs no passkey. An answer that changes the policy opens a policy pull request, and the App merges it when its checks pass: there is nothing else to do. The page says so, or that the policy is already updated.

The order is: first policy approval, then answers. Before a repository administrator approves the first policy, no answer can be written: the page shows **Approve the first policy** instead of the answers. When you start from the request, approving the first policy on the default branch returns you to the same request. Read the proposed change before answering; approving the first policy did not answer it.

The page reads the request again every 20 seconds while it is open. If someone answers it, or the policy on the default branch changes, while you look, a note says what changed and the effects shown are the new ones. You never need to reload. The policy editor stays available as **Advanced: edit the policy file**, for changes that are not a request.

An answered request shows its answer, for example **Allowed until 2027-02-20.**, and the story moves to the policy step. When the policy pull request merges, the story moves to the re-check, and a line under it says for each waiting pull request whether its check has no result with the new policy yet, passes, fails, waits on another request, or runs again only after a new push. The page reads the request every 20 seconds until the policy is merged and every result is in, and follows the re-check for at most 10 minutes; a re-check usually takes about a minute. Its record is under **The record as checked when the request was made**. It links to the GitHub issue that names the owner and passkey. Older records without an approval pointer show the issue link only, with no answers.

Only an owner named in the current policy can answer. The requester may answer if also an owner. Several answers can join one policy pull request. After consumption, the App attempts to re-check affected pull requests; a fresh result is needed before they can pass.

## Pull request and comment

The comment starts with the change story, from the check through any request and re-check.
The current step is bold. When an action is needed, **Next** names who acts and links to the request.
The App updates the same comment as the check runs again.

A `/archfit request` comment posted before the check has a result for the pull request's head is held. The App
replies once that it files the request when the check reports, and then files it as if it had been posted then: the
same permission checks and the same replies. A new push before the result, or a passing result, discards it with a
short reply. A later request line on the pull request replaces the held one. If the App cannot file it when the
result arrives, it files it with the next result of the same head (a re-run).

When a request is filed and the open requests cover every error, the App posts the comment again at once. With
`gate: required` the check shows **waiting**. With an advisory policy the check stays a neutral **fail**, and each
error says `wait for an owner: #<n>`; **Next** names who answers the request.

Open `/r/<owner>/<repo>/pull/<number>` to see the check result. The page and the GitHub comment use the same status,
records, and instructions for the author and owner. A result can be **pass**, **fail**, **waiting**, or **unknown**.
Unknown is not a pass. A request number links to the request page. An unknown result says why under its heading in one sentence. A pull request with no check result yet says so and that the check runs on the next push. Unknown results have no author line: each record's `next:` line names the step and who takes it.

**Advisory and required.** With `gate: advisory`, or no `gate`, `archfit/gate` never blocks a merge and no owner approval is
needed to start: checks begin when the setup pull request merges. A pass is success, titled `pass, advisory`. A fail is
neutral, titled `fail, <n> errors, advisory`, and the summary says how to make the check required. Before that merge, the
expected setup result shows **Setup check finished: review the proposed files** with a neutral conclusion and the App
reads nothing from its files, even when they say `gate: required`. An `unknown` is neutral when the report is verified and
there is no verdict yet (the engine has none, the policy changed since the run, or the first policy has not merged); the
check says why and the one next step. An `unknown` the App cannot verify (a wrong binding, digest or target, a changed
workflow, an engine the App does not list, or a policy changed outside the flow) is `action_required` in every mode. With
`gate: required` the first approval is still needed, and every `unknown` is `action_required`. A head that edits `gate` to
`required` changes nothing until the policy merges and an owner approves it.

![Pull request waiting for a request](images/pull.png)

For example, the comment for this fixture says:

```markdown
## Archfit: waiting, request #431

`pkg/tc/netem.go:12` **graph** pkg_tc -> pkg_util is not an allowed dependency

- why: a new dependency between modules needs an owner
- balance: 9/10 (min 7): contract, pkg_util is low

**Author:** nothing to do. This check runs again when #431 is answered.
**Owner:** answer #431.
```

## Expiry and drift

An exception is valid through its expiry date, in UTC. From seven days before expiry the App maintains an `archfit-expiry` issue for the exception. Fix the code or ask an owner to extend the exception. After expiry an old pull-request result is withdrawn and the App attempts a fresh check; if it cannot re-run, it can publish an expired-exception failure.

An accepted default-branch result that reports drift opens or updates an `archfit-drift` issue for owners. Fix the reported drift and run the workflow again. The App closes the issue only when the accepted result reports no drift and no unread places. Missing or unread evidence is not a clean result.

## Troubleshooting

| Situation                                  | Action                                                                                                           |
| ------------------------------------------ | ---------------------------------------------------------------------------------------------------------------- |
| The check is `unknown`                     | Read its reason and restore the named authority or input. Unknown is not a pass.                                 |
| A policy changed outside the flow | An owner must confirm or revert it with a passkey. Read the issue and the policy before acting.                  |
| A workflow changed                         | An owner must approve the workflow change with a passkey unless only the Action ref moved to an approved commit. |
| A request shows **as reported**            | Treat its measurements as a claim. Read the source and a current pull-request result.                            |
| The App cannot confirm a ruleset or bypass | Ask a repository administrator to inspect the ruleset in GitHub.                                                 |
| A passkey prompt fails or the policy moved | Start the action again and read the new preview. A passkey confirmation is bound to one action and expires.      |

For operators, see [configuration](architecture.md#configuration) and [cloud operations](design/cloud/operations.md).
