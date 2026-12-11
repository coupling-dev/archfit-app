# Operator guide

This guide is for the operators of the hosted App at `https://app.coupling.dev`.
An operator is a GitHub user ID in `ARCHFIT_OPERATORS`. The default is `1898375,1788671` (`internal/app/config.go`).
Operators admit accounts, confirm first passkeys, release the App, and respond to incidents.

Owners and authors use the [user guide](user-guide.md). The [infrastructure runbook](../infra/README.md) owns the OpenTofu stacks and the first deployment.
The [architecture](architecture.md#system-context) shows the services, queues, and data that this guide operates.

| Environment | Facts                                                                                                                                 |
| ----------- | ------------------------------------------------------------------------------------------------------------------------------------- |
| Production  | One Google Cloud project, `coupling-dev-510710` (display name `coupling-dev`), region `europe-west1`. Commands need the project ID.   |
| Local       | One process with every route, the memory store or the Firestore emulator, and inline webhook work. See [Development](development.md). |
| Staging     | None for the beta. See the trigger in [Add later](../infra/README.md#add-later).                                                      |

## Admit an account

An account gets checks in one of two ways:

- **Configuration.** `ARCHFIT_APPROVED_ACCOUNTS` lists logins that need no operator. The default is `alexei-led`, `vladikk`, and `coupling-dev`. Logins are case-insensitive. **Installations** shows these accounts as **Managed by configuration**.
- **Admission.** An operator admits an installation on the **Installations** page at `/admin`.

The person who asks opens a public beta access issue, and emails [archfit@coupling.dev](mailto:archfit@coupling.dev) with a link to it. Keep that email thread.
It is the known contact for the [first-passkey confirmation](#first-passkey-confirmation).

To admit an installation:

1. Open **Installations** at `/admin`. Under **Waiting**, find the row of the account that asked for beta access.
2. Make sure that the account and the installation ID match. Then select **Admit**.

Admission starts the processing of events for that installation. GitHub controls access to each repository.
To change a configured account, change `internal/app/config.go` in a pull request, and release it. Send the invitation only after the release.

To stop the processing for an account, select **Revoke**. The App asks "Revoke `<account>`? Checks stop on its next event." Confirm it.
Existing checks stay visible on GitHub. Admission and revocation do not change the policy or the rulesets of a repository.

## First-passkey confirmation

An owner's first passkey needs a token from an operator. The owner's side and a figure of the whole exchange are in [Register a passkey](user-guide.md#register-a-passkey).

1. The owner selects **Request confirmation** on **Passkeys**, and emails the installation ID and the attempt ID to [archfit@coupling.dev](mailto:archfit@coupling.dev).
2. Open **Installations**. Under **First-passkey confirmations**, enter both IDs. Select **Find confirmation**.
3. Check the numeric GitHub user ID and repository ID with the owner, through a contact you knew before this request. An example is the email thread of the beta admission.
4. Tick **I verified this owner through a contact I knew before this request.** Select **Issue token**.
5. Send the token only to that contact. Then select **Hide token**.

> **CAUTION:** If you are not sure of the identity or of the contact, stop. An address that comes with the request does not prove who the owner is.

The App shows the token once: "Shown once. Send it only to the verified contact. Single use; expires in 10 minutes. Do not log or screenshot it."
The App stores only the SHA-256 digest of the token. Audit records name the confirmation and the registration, without the token.

| Condition                                    | Operator action                                                                                                                                |
| -------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------- |
| The attempt is older than 30 minutes         | Ask the owner to select **Request confirmation** again. Use the new attempt ID.                                                                |
| An unused token is lost, exposed, or expired | Select **Revoke token**. Check the attempt again before you issue another token.                                                               |
| The owner entered 5 wrong tokens             | The attempt locks for 15 minutes, and the token is revoked. After the lock, issue a new token. If the attempt expired, get the new attempt ID. |
| Registration failed after the token worked   | Ask the owner to request confirmation again. Issue a token for the new attempt.                                                                |

## GitHub App settings

The App is registered as `archfit-review` ("Archfit Review", App ID `5348120`) on `coupling-dev`. Its bot is `archfit-review[bot]`.
Change its settings at `https://github.com/organizations/coupling-dev/settings/apps/archfit-review/permissions`.
Each installation owner must accept new permissions. The registration itself is [step 5 of the first deployment](../infra/README.md#5-register-the-github-app).

### GitHub permissions

| Repository permission | Access         | What the App does with it                                                                 |
| --------------------- | -------------- | ----------------------------------------------------------------------------------------- |
| Metadata              | Read           | Lists the repositories of the installation.                                               |
| Actions               | Read and write | Reads workflow runs and artifacts. Runs an eligible workflow again after a policy merge.  |
| Checks                | Read and write | Reads check suites, and asks GitHub to run a setup suite again. Publishes `archfit/gate`. |
| Contents              | Read and write | Reads protected files. Writes approved changes to the policy branch.                      |
| Pull requests         | Read and write | Reads changes, opens policy pull requests, and asks GitHub to merge them.                 |
| Issues                | Read and write | Opens and updates request issues, and posts comments.                                     |
| Merge queues          | Read           | Binds a merge group upload to the current queue of the default branch.                    |

The registration also asks for organization **Members** read. **Workflows** and **Administration** have no access.
The workflow token has its own [Action permissions](https://github.com/coupling-dev/archfit-action/blob/main/docs/workflow.md#connect-the-app).

| Event               | Needed for                                                               |
| ------------------- | ------------------------------------------------------------------------ |
| Pull request        | Checks of pull requests.                                                 |
| Push                | Policy merges, and policy changes outside the flow.                      |
| Issues              | Requests that an author files with the CLI.                              |
| Issue comment       | `/archfit request` comments.                                             |
| Merge group         | Repositories with a merge queue.                                         |
| Check suite         | Optional. A policy merge as soon as the checks finish.                   |
| Pull request review | Optional. A policy merge attempt as soon as an approving review arrives. |

Without the optional events, the hourly sweep tries the merge again. A GitHub review never counts as an Archfit approval.

### Grant merge queue access

Do this once, after you release the App version that reads merge queues. The App never passes a merge group without the grant.

1. In the App settings, under **Repository permissions**, set **Merge queues** to **Read-only**.
2. Under **Subscribe to events**, tick **Merge group**. Save.
3. Each installation accepts the new permission. An account owner opens `https://github.com/organizations/<account>/settings/installations`, or `https://github.com/settings/installations` for a user account. Then **Configure** on Archfit Review, **Review request**, and **Accept new permissions**.
4. Check the result:

   ```sh
   gh api /orgs/coupling-dev/installations --jq '.installations[] | select(.app_slug=="archfit-review") | {permissions, events}'
   ```

   The output must show `"merge_queues": "read"`, and `"merge_group"` in `events`.

Until an account accepts, its merge groups get `503` and fail on GitHub's timeout.
To add **Check suite** or **Pull request review**, tick the event under **Subscribe to events** and save. The App already has the permissions that they need. The same `gh api` line shows them in `events`.

### Request comments get no reply

1. Check that the account is admitted, and that the author has access to the repository.
2. Check the **Issue comment** subscription. For a request that the author filed with the CLI, check the **Issues** subscription.
3. Check the `endpoint` input of `.github/workflows/archfit.yaml` on the default branch. Only the App at that base URL answers a request.
4. For a merge queue, check the grant and the `merge_group` trigger of the workflow.

### Request issue without a stored request

If the store fails after the App opens a request issue, the App reads the request back. The result is one of these:

- The store has no request. The App closes the issue with a note. If the close fails, the log has `a request issue has no stored request and stays open`.
- The store cannot answer. The App keeps the issue open. The log has `a request issue stays open because its stored request could not be read`.

1. Find the issue from the log line. The line names the `repository` and the `issue`.
2. If the issue is closed, do nothing.
3. Sign in to the App as a user with read access. Open `https://app.coupling.dev/r/<owner>/<repo>/requests/<issue>`.
4. If the page says `Request #<issue> was not found in <owner>/<repo>.`, the App stored no request. Add a note that says so, and close the issue. Ask the author to ask again. The App opens a new issue.
5. If the page shows an error, the App could not read the request. Wait, and open the page again.
6. If the page shows the request, keep the issue open. An owner can answer it.

## Release

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/operator-release-dark.svg">
    <img src="assets/operator-release-light.svg" alt="Five release steps in a row. 1 The full CI workflow runs on the exact source commit. 2 The build makes one image for each commit, deployed by its digest. 3 The worker deploys first, so that its new routes exist. 4 The public service deploys with the tag canary and no traffic, and GET /ready must answer 200. If it does not, the release stops and removes the canary tag. 5 Traffic moves to the exact revisions, never to latest. Then the post-release checks compare the worker exposure and the queue routing. The release record release.json holds the commit, the image digest, the new revisions, and the revisions that had traffic before." width="900">
  </picture>
</p>

The workflow [`.github/workflows/deploy.yaml`](../.github/workflows/deploy.yaml) runs the scripts in [`scripts/deploy/`](../scripts/deploy/). A run on a ref other than `main` gets no cloud credentials.

| Run                                                                       | What it does                                                                           |
| ------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- |
| Push to `main`, while the repository variable `RELEASE_ON_PUSH` is `true` | Builds the image of the commit, and releases it. A push of only docs releases nothing. |
| `gh workflow run deploy.yaml --ref main -f mode=release`                  | The same release, for the current `main`.                                              |
| `gh workflow run deploy.yaml --ref main -f mode=build`                    | Builds the image only, and records its digest in `build.json`.                         |
| `... -f mode=image -f image_digest=sha256:<digest>`                       | Image rollback: releases an earlier image again, with the current secrets.             |
| `... -f mode=traffic -f public_revision=<r> -f worker_revision=<r>`       | Traffic rollback: moves traffic back to earlier release revisions, one or both.        |

The figure shows the steps. Three more rules apply:

- Only the release job gets cloud credentials. Release validation refuses placeholder engine or image approvals.
- Both deployment checkouts compare `HEAD` with `GITHUB_SHA` before any cloud call.
- Releases never overlap. An infrastructure change never runs at the same time as a release.

`GET /ready` answers `200` when the App key works with GitHub and the store answers.

Each release names its revisions `archfit-worker-r<run>-<attempt>` and `archfit-public-r<run>-<attempt>`.
The release record is the artifact `release-<run>-<attempt>` (`release.json`) and the job summary. It holds the commit, the image digest, the new revisions, and the revisions that had traffic before.
A good release ends with `Release: released` and `Post-release checks: passed` in the job summary.

The post-release checks guard the [worker protection](architecture.md#worker-protection). A release or rollback fails if the worker ingress is not internal, or the worker invoker check is off. It also fails if the worker IAM policy has a binding other than `roles/run.invoker` for `archfit-invoker`, or a queue routes to another target. The new revisions then already have traffic: apply the runtime stack, or roll back.

Limits of the release checks:

- The canary gets no real webhooks and no uploads. GitHub and the Actions token name the main domain.
- The worker has no canary. A GitHub runner cannot call its `GET /ready`, because its ingress is internal. Cloud Run promotes it when the container starts. The canary's `GET /ready` checks the same image, key, and store.
- `GET /ready` is not a startup probe. The startup probe is `GET /health`, so a GitHub outage does not stop new instances.

### Check the serving build

Signed-in users see **About this App** at the bottom of each App page. It shows **Version**, **Source revision**, **Built (UTC)**, and **Runtime revision**.

| Row                  | Source                                                                                              |
| -------------------- | --------------------------------------------------------------------------------------------------- |
| **Version**          | The Go main-module version in the binary, when recorded. Else the footer shows the source revision. |
| **Source revision**  | The `APP_SOURCE_REVISION` build argument, or Go's embedded `vcs.revision`. A full 40-hex SHA.       |
| **Built (UTC)**      | The `APP_BUILT_AT` build argument: when the build ran, not when it was deployed.                    |
| **Runtime revision** | `K_REVISION` of the serving Cloud Run revision.                                                     |

The image digest is not in the App: an image cannot hold its own digest. Take it from `build.json` and `release.json`.
`scripts/deploy/build.sh` sets the source revision and the build time. A release that reuses the image of a commit keeps its metadata.
The App does not show the engine and Action versions of a pull request. Read the Action ref in the Archfit workflow of the pull request. The [release manifest](../internal/wire/manifest/manifest4.json) lists the identities that the App accepts.

### Release a UI change

1. Run `make all`, `make deploy-check`, and the browser tests of the change on the exact source commit.
2. Capture the changed screens. See [UI state fixtures](development.md#ui-state-fixtures). Use no production cookies.
3. Record the source SHA, the image digest, the build time, the project, region, and services, and the revisions that had traffic before.
4. Get a person's approval of that exact image and destination before the release. Passing CI does not authorize a deployment.
5. After the canary, compare **About this App** with the release record. Make sure that the engine and Action of the pull request analysis did not change.

## Roll back a release

1. Find the serving revision in **About this App**. Take the image digest and the revisions of "traffic before" from the release record.
2. Stop releases on push: `gh variable set RELEASE_ON_PUSH --body false`. A newer waiting run cancels an older one, so a push could replace the rollback.
3. If the worker causes harm, pause the webhook queue: `gcloud tasks queues pause archfit-webhooks --location=europe-west1 --project=coupling-dev-510710`.
4. Choose the rollback, and run it from `main`. Workload Identity admits no other ref.
   - **Traffic rollback**, when the previous revisions can still read their pinned secret versions: run `mode=traffic` with the revisions of "traffic before" (without `=<percent>`). It moves the public service first, then the worker. Then it removes the `canary` tag and runs the post-release checks.
   - **Image rollback**, when an old secret version was destroyed: run `mode=image` with the digest of the last good image. It releases that image with the current secrets.
5. Make sure that the rollback run started. Check its post-release results for both services.
6. Keep releases on push off until the cause is fixed. Then turn them on: `gh variable set RELEASE_ON_PUSH --body true`.

A rollback changes the running service only. Stored records and merged policy changes stay.
Tasks that the bad worker answered with a 5xx error run again. Tasks that it answered with success are lost, and the hourly sweep repairs their gate and control state.
For a policy that changed outside the App, send an owner to [Owner actions](user-guide.md#owner-actions). For an infrastructure or data rollback, see the [infrastructure runbook](../infra/README.md#roll-back).

## Observe

### Logs

- Both services write one JSON line for each event to stdout, with `severity` (`DEBUG`, `INFO`, `WARNING`, `ERROR`) and `message`.
- Each line has `role` and `revision`. A line inside a request also has the Cloud Logging trace fields, from `traceparent` or `X-Cloud-Trace-Context`. The trace needs `GOOGLE_CLOUD_PROJECT`.
- The request line has an outcome: `enqueue_failed`, `transient_error`, `permanent_error`, `swept`, `sweep_rate_limited`, `ready`, or `not_ready`. The verdict line records each gate decision. The intake line of a new installation also has `installation_created`.
- Logs never hold source, report content, tokens, headers, bodies, URL paths, or user names.
- The default log bucket keeps 30 days.

To follow a webhook, start from the delivery ID in the GitHub App settings. The same ID is on the intake line, in the task names, and on the worker lines.
To follow an upload, start from the request ID that the App returns to the Action.

### Metrics and targets

Use the built-in Cloud Run and Cloud Tasks metrics for traffic, errors, latency, instances, and queue depth.
A metric label has few values: never an installation, a repository, a commit, or a delivery ID.

| Target          | Value                                           |
| --------------- | ----------------------------------------------- |
| Upload feedback | 99% of uploads finish in less than 60 s.        |
| Webhook intake  | 99% of intake requests finish in less than 1 s. |
| Availability    | 99.5% of public requests are not 5xx.           |
| Sweep           | One finished pass at least every 2 hours.       |

The targets come from the deadlines in the code. They are not measured yet.

### Alerts

Each alert emails the owner through the channel `Owner email`. The runtime stack defines them, except the imported guardrail alert.

| Alert (the name in the email)                                     | Condition                                                                                           | First action                                                            |
| ----------------------------------------------------------------- | --------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------- |
| `archfit public health check failing`                             | The uptime check of `/health` on the `run.app` URL fails for 10 minutes.                            | Check the public service revisions and its logs.                        |
| `archfit public 5xx responses`                                    | At least one 5xx response in 5 minutes.                                                             | Find the request lines with a 5xx status.                               |
| `archfit error log line`                                          | A line with severity `ERROR` or higher on either service.                                           | Read the line and its trace.                                            |
| `archfit new installation`                                        | A GitHub `installation` webhook with action `created` reaches the public service.                   | Check **Installations** at `/admin`. Admit the account if it asked.     |
| `archfit sweep missing`                                           | No `POST /internal/sweep` request line with outcome `swept` in 2 hours. Off while `paused` is true. | Run the sweep now, and read the worker logs.                            |
| `archfit sweep job fails`                                         | A Scheduler attempt for `archfit-sweep` fails: 401, 5xx, or deadline. Off while `paused` is true.   | Check the invoker identity and the worker URL.                          |
| `archfit webhook queue growing`                                   | More than 50 tasks wait for 15 minutes.                                                             | Check the worker errors. Pause the queue if the worker does harm.       |
| `archfit task dispatches fail`                                    | A task attempt ends without OK in 5 minutes, 401 and 403 included.                                  | Check the queue routing and the invoker identity.                       |
| `Guardrail change (IAM, APIs, quotas, SA keys, Cloud Run region)` | A change to IAM, an API, a quota, a key, or Cloud Run outside `europe-west1`.                       | If you did not make it, follow [Incident response](#incident-response). |

The budget alerts are on the billing account. A metric-absence condition fires only after its metric had a data point. A sweep that never succeeds trips `archfit sweep job fails` instead.

### Weekly beta check

Run this from the repository, so direnv loads the personal gcloud profile (`.envrc`). It reads logs only:

```sh
scripts/ops/beta-activity.sh            # the last 14 days
scripts/ops/beta-activity.sh --days 30
```

For each installation, it prints the checks, the repositories, the date of the last check, the count of each status, and the top three reason codes. A refused upload has no status and shows as `http_<code>`, for example `http_403` for `installation_not_approved`. A refusal with no known installation is left out.

Under **Needs a message**, the script lists the installations to write to:

| Flag    | Meaning                                                    | What to do                                                                                            |
| ------- | ---------------------------------------------------------- | ----------------------------------------------------------------------------------------------------- |
| `quiet` | Checks earlier in the window, and none in the last 7 days. | Ask whether the workflow still runs, and whether the team left the beta.                              |
| `stuck` | 3 or more `unknown` results in the window.                 | Read the top reason codes and the check on the team's pull request. Write the one next step it names. |

`none` means no installation needs a message. An installation that only has `http_403` is not admitted: [admit it](#admit-an-account), or tell the team that the beta is full.

## Routine work

| Task                  | How                                                                                                                                                                            |
| --------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Pause processing      | `gcloud tasks queues pause archfit-webhooks --location=europe-west1`. Intake goes on, and tasks wait. The next runtime plan shows the queue as changed until `paused` matches. |
| Stop all intake       | Turn off the App webhook, and close the ingress of the public service. The sweep repairs the gap later.                                                                        |
| Run the sweep now     | `gcloud scheduler jobs run archfit-sweep --location=europe-west1 --project=coupling-dev-510710`                                                                                |
| Replay webhook work   | Run the sweep. Cloud Tasks refuses a GitHub redelivery for 24 hours, because the task name repeats.                                                                            |
| Grant or clear access | Add a task to the `archfit-operator` queue only. The token never appears on a command line.                                                                                    |
| Rotate a secret       | See [Rotate a secret](#rotate-a-secret).                                                                                                                                       |
| Restore Firestore     | Restore a backup into a new database. Fix single keys, or point the services at the new database.                                                                              |
| Change scale or cost  | Change the warm instances, the instance cap, the queue rate, or the log exclusions.                                                                                            |

A grant task has the body `{"installation_id": <id>, "until": "<RFC 3339>"}` and the header `X-Archfit-Operator: Bearer <operator token>`.

GitHub does not redeliver a failed webhook by itself. Read the failed delivery before you redeliver it, or run the sweep. An oversized payload needs investigation, not a new delivery.

Check the open alerts each day. Each week, check the dashboard, the failed deliveries in the GitHub App settings, the billing report, and the dependency updates. Each month, check the backups and the serving revisions.

## Rotate a secret

| Secret          | Interval                    | Rule                                                                                      |
| --------------- | --------------------------- | ----------------------------------------------------------------------------------------- |
| App private key | 6 months, and on suspicion  | GitHub allows several keys. Add the new key, deploy it, then delete the old key.          |
| Webhook secret  | 12 months, and on suspicion | Both services accept the old and the new value during the change. Follow the steps below. |
| OAuth secret    | 12 months, and on suspicion | Deploy the new value and change GitHub close together.                                    |
| Cookie key      | 12 months, and on suspicion | Every user signs in again.                                                                |
| Operator token  | 90 days                     | Rotate while no grant task is in the queue.                                               |

A secret reaches the App only through a new revision. Before a rotation, make sure that no release runs and no rollback pins traffic.
Keep a previous secret version enabled while a revision that can get traffic pins it. After a compromise, destroy it at once and do an image rollback.
The OpenTofu steps are in [Routine changes](../infra/README.md#routine-changes).

To rotate the webhook secret:

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/operator-rotate-dark.svg">
    <img src="assets/operator-rotate-light.svg" alt="Four steps of a webhook secret rotation, and the values in use at each step. 1 Deploy both services with the new value as current and the old value as previous: GitHub still signs with the old value, and the App accepts both. 2 Change the secret in the GitHub App settings: GitHub signs with the new value, and the App still accepts both. 3 Wait about 2 hours, while the queue retries tasks signed with the old value. 4 Deploy both services without the previous value, then disable the old version: the App accepts only the new value." width="900">
  </picture>
</p>

1. Add the new value as a new secret version. Deploy both services with the new version as current, and the old version in `ARCHFIT_GITHUB_WEBHOOK_SECRET_PREVIOUS_FILE`.
2. Change the secret in the GitHub App settings.
3. Wait until the webhook queue holds no task signed with the old value. The queue retries for about 2 hours.
4. Deploy both services without the previous secret. Then disable the old version.

## Incident response

If you suspect a compromise, contain it first. A new secret written into a compromised runtime is a new secret for the attacker.

1. **Stop** intake and processing: webhooks, uploads, queues, and the Scheduler.
2. **Cut** deploy access at the Workload Identity provider.
3. **Scope** the incident from the audit logs: deploys, IAM changes, secret reads, task runs, and the image digest of each serving revision.
4. **Restore** a trusted runtime: IAM from Terraform only, and a known good image digest.
5. **Rotate** each secret that the compromised component can read. Delete the old App key in GitHub. Destroy the compromised versions.
6. **Repair** the entitlements against the expected grants.
7. **Resume** in reverse order. Then run the sweep. It publishes feedback again from trusted inputs.
8. **Tell** the owners of each affected installation what happened, and what they must do.

Admin Activity audit logs record IAM changes, deploys, and queue changes. Data-read audit logs record each Secret Manager read with its principal.
Cloud Tasks does not record who created a task. See [Known gaps](../infra/README.md#known-gaps).

## Project guardrails

The project has no Google Cloud Organization, so no organization policy restricts it. These project controls replace it. The `data` stack imports all of them except the budget.

| Control                 | Setting                                                                                                                                                        |
| ----------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Enabled APIs            | `run`, `firestore`, `cloudtasks`, `cloudscheduler`, `secretmanager`, `artifactregistry`, `iam`, `iamcredentials`, `sts`, and the platform APIs that they need. |
| Disabled APIs           | The default BigQuery family, Dataform, Dataplex, Analytics Hub, `sql-component`, `apptopology`, `containerregistry`, `pubsub`, and the `cloudapis` bundle.     |
| Cloud Run quotas        | `europe-west1`: 8 vCPU, 4 GiB, 4 services. Each other region: 0. GPUs, jobs, and worker pools: 0.                                                              |
| Default compute account | No automatic `roles/editor` grant. Each component has its own service account.                                                                                 |
| Guardrail alert         | Emails the owner on IAM changes, API changes, quota changes, service account key creation, and Cloud Run outside `europe-west1`.                               |
| Essential contacts      | The owner gets security, billing, suspension, technical, and legal notices.                                                                                    |
| Budget                  | 200 ILS a month on the billing account. Alerts at 50%, 90%, and 100% of actual spend, and at 100% of forecast spend.                                           |

- An Owner or Editor credential can undo each control. The controls slow an attacker down, and the alert tells the owner.
- No budget action stops spending. A billing kill switch can delete resources, so the beta has none.
- The quotas fit a release, which runs a new revision of each service beside the live one. See **Sizing** in [Decisions](../infra/README.md#decisions).

Raise a Cloud Run quota before you raise the instance count. This also trips the guardrail alert:

```sh
gcloud quotas preferences update run-cpu-europe-west1 --service=run.googleapis.com \
  --quota-id=CpuAllocPerProjectRegion --preferred-value=<milli-vCPU>
```

Another region needs new quota preferences. The Firestore location cannot change.

## Drills

Run each drill once before the first invited installation:

- Roll back each service, by traffic and by image.
- Restore a backup into a scratch database, and read one entitlement.
- Rotate the webhook secret and the App private key.
- Trigger each alert.
- Send a task at another URL through each queue. Make sure that it still reaches the pinned route.
- Send one webhook through the queue. Make sure that the worker accepts the invoker ID token. The App reads the claims from `X-Serverless-Authorization` first, then from `Authorization`.
