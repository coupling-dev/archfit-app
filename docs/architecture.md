# Architecture

The Archfit App is a GitHub App. It receives engine results, publishes pull request feedback, and controls changes to the repository policy.
The engine runs in the customer's GitHub Actions workflow. The App uses GitHub and its own store as authorities. An uploaded result stays a claim of the workflow that sent it.

This page is for contributors. Owners use the [user guide](user-guide.md), and operators use the [operator guide](operator-guide.md).
The [module contracts](../internal/module.md) define the behavior of each package. The [Archfit 4 design](https://github.com/coupling-dev/archfit/blob/60fc669966efa08c288fe40d0ad0007bd0e9a5fd/docs/plans/20261110-archfit-4-architecture-change-control.md) gives the design intent.

## System context

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/architecture-context-dark.svg">
    <img src="assets/architecture-context-light.svg" alt="The components of the hosted App. GitHub sends signed webhooks and report uploads to the public service, and browsers reach the UI there. The public service puts each webhook into the webhook queue as two tasks, and the queue calls the worker. An operator adds grants through the operator queue, and Cloud Scheduler calls the hourly sweep on the worker. Both services call the GitHub API, and share Firestore, Secret Manager, and Cloud Logging. Only the public service calls Anthropic, and only after consent." width="900">
  </picture>
</p>

- **GitHub → public service:** signed webhooks, and report uploads with a GitHub Actions OIDC token.
- **Browser → public service:** the UI, after GitHub OAuth sign-in.
- **Public service → webhook queue → worker:** each verified webhook, as two tasks. The worker checks the signature again.
- **Operator → operator queue → worker:** grants, with the operator token. **Cloud Scheduler → worker:** the hourly sweep.
- **Both services → GitHub:** check runs, comments, file reads, and workflow runs. **Both services → Firestore:** state of each installation.
- **Public service → Anthropic:** an optional assist call, only after consent.

Secret Manager and Cloud Logging serve both services.

## Components

| Package            | Job                                                                                     |
| ------------------ | --------------------------------------------------------------------------------------- |
| `internal/app`     | Composes the service and mounts the routes of each role.                                |
| `internal/github`  | Authenticates webhooks and Actions OIDC tokens, and calls the GitHub API.               |
| `internal/gate`    | Admits uploads, decides feedback, manages requests and proposals, and reconciles state. |
| `internal/control` | Serves the signed-in pages, passkeys, owner actions, and account administration.        |
| `internal/wire`    | Holds the versioned envelope, result, policy, and request contracts.                    |
| `internal/store`   | Gives transactional state, in memory or in Firestore.                                   |
| `internal/queue`   | Hands webhook work to the worker: inline in one process, or through Cloud Tasks.        |

Both Cloud Run services run the same image. `ARCHFIT_ROLE` selects the routes and the secrets:

| Role     | Routes                                                                                                             | Secrets                                                          |
| -------- | ------------------------------------------------------------------------------------------------------------------ | ---------------------------------------------------------------- |
| `public` | `/health`, `/ready`, `POST /webhooks/github`, `POST /v1/reports`, OAuth, the UI and its APIs. Never `/internal/*`. | App key, webhook secret, OAuth secret, cookie key, Anthropic key |
| `worker` | `POST /internal/webhooks`, `POST /internal/grants`, `POST /internal/sweep`. Never the UI or the upload.            | App key, webhook secret, operator token                          |
| `all`    | Every route in one process, with inline webhook work. Local runs and tests only.                                   | All                                                              |

A role never reads a secret outside its row, even when the variable is set. A missing secret of its own row stops the startup.
The removed onboarding, discovery, overview, findings, graph, and pull-graph APIs return HTTP 404 with no repository access.

## Flows

### Report upload

`POST /v1/reports` accepts envelope 2 (`archfit.upload-envelope.v2`) with result JSON v1 (`archfit.result.v1`), up to 5 MiB.
The upload is synchronous on the public service, because the Action waits for the verdict. The handler deadline is 55 s.

1. The App decodes the envelope strictly, and checks the digest of the payload.
2. It verifies the GitHub Actions OIDC token. It resolves the installation, repository, workflow run, and attempt through GitHub.
3. It binds the event to a pull request, a push to the default branch, or a merge group. The workflow path must be `.github/workflows/archfit.yaml`.
4. It reads `.archfit.yaml` version 1 from the default branch, and checks its exact-byte digest, the approved policy state, and the workflow identity.
5. It compares the engine and Action identity with the [release manifest](../internal/wire/manifest/manifest4.json).
6. It publishes `archfit/gate` on the commit, under a publication lease.

The envelope and the result are claims. The App compares them with GitHub, the locked manifest, and the protected inputs. It does not prove that the analysis is correct.
Invalid payloads, mismatches, unsupported events, and forks become `unknown`, never neutral or skipped. Stale attempts and moved heads are refused.
A balance names its inputs, and a coupling error past the surface names that surface. A result of engine v4.0.0, whose balance has no inputs, is refused. See the [result contract](../internal/wire/result/module.md).
An HTTP 200 answer means that the App accepted the upload, not that the check passed.

For a merge group upload, the App reads the queue of the default branch through GitHub and looks for the group commit. The name of the queue branch proves nothing.
If GitHub no longer lists the commit in the queue, the upload gets `409 stale_group`. See the [ingest binding](../internal/gate/ingest/bind.go).

### Webhook

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/architecture-webhook-dark.svg">
    <img src="assets/architecture-webhook-light.svg" alt="Six steps across four lanes. 1 GitHub sends a signed webhook, and closes the connection after 10 seconds. 2 The public service checks the signature and queues two tasks. 3 It answers 202 to GitHub, or 503 when a task cannot be queued. 4 The webhook queue holds the gate task and the control task, named by the delivery ID. 5 The worker checks the signature again and does the work. 6 The worker writes the check run and the comment on GitHub. A 5xx answer makes the queue retry for about 2 hours, and the hourly sweep repairs what is still missing." width="900">
  </picture>
</p>

GitHub closes a webhook connection after 10 s and does not redeliver by itself. So intake only verifies and queues, and the worker does the work.

- A task carries GitHub's own body and headers. The worker checks the signature again, so the queue is not trusted, and the two services share no App-defined contract.
- The gate half and the control half are separate tasks, selected by the header `X-Archfit-Half`. A control failure never blocks or repeats gate work.
- Task names are `<delivery ID>_gate` and `<delivery ID>_control`. Cloud Tasks refuses a name for up to 24 hours after the task ran, so a redelivery inside that window is a duplicate.
- Intake answers `202` only when both tasks are in the queue. If an enqueue fails, intake answers `503` and logs an error. No inline fallback runs.
- The adapter caps a body at 900 KiB, below the Cloud Tasks task-size limit.
- A transient error answers 5xx, and the queue retries for about 2 hours. A permanent error answers success and is logged.
- Setup rechecks hold a 10-minute lease for each pull request. A busy lease returns a retryable error.

### Requests and answers

An author or a collaborator with write or admin permission can comment `/archfit request <reason>`.
Only the App whose base URL is the `endpoint` input of the Action, in `.github/workflows/archfit.yaml` on the default branch, answers. Another App on the same repository stays silent and logs why.
A workflow without an `endpoint` sends nothing, so no App answers. An `endpoint` written as an expression cannot be compared, and the App answers.

The App uses the current pull record and the `archfit-result` artifact that matches its recorded digest. It creates or joins a request for each eligible error. A matching deny rule answers instead.
A request that the CLI files as an issue can also become a request. Its measurements are marked **as reported**.
In required mode, a failed result becomes `waiting` only when open requests cover all its errors.

An owner previews and answers an open request. Each answer changes the policy as [policy3](../internal/wire/policy3/answer.go) defines:

- Approve adds the dependency to `depends_on`, or changes the rule. Approve-until adds a dated exception.
- Declare-public and declare-model add the requested package to `public` or `model` of the target. They answer a use past the surface, which is never approved as such.
- Reject adds a deny rule with `instead`. It answers later requests for the same change.

Each answer that loosens the policy needs a passkey assertion bound to the request, the answer, and the digest of the change. Reject needs none.
A recorded answer joins the other answers on `archfit/policy`. The App checks the head, the files, and the digest of the proposal before it sets its check and tries the merge.
Merge-later leaves the proposal open. A recorded answer does not prove that GitHub merged the proposal.

### Approvals and re-check

An administrator's first approval starts change control. Later owner approvals are recorded for one change, and used once when the matching proposal merges.
A policy push outside this flow puts the repository outside the flow and opens an issue. Checks are `unknown` until an owner confirms or reverts the policy.
A changed workflow also needs an owner action, except a change of only an approved Action ref.
A combined approval of a pull request that changes the policy and the workflow passes the check on that head only. Its merge uses the workflow approval, not the policy change. The repository is outside the flow until an owner confirms the policy.

After a proposal merges, the App refreshes the affected pull requests. It asks for a re-run only of the latest completed run of the live head when all these are true:

- The run is younger than 30 days, and it read the tip of the target.
- The target changed only in `.archfit.yaml` since the base of the event.

A run in progress is left alone. Otherwise the App tries an expected-head branch update of an eligible pull request from the same repository, or explains why it cannot. Only a fresh upload gives a new result.

### Sweep

Cloud Scheduler calls `POST /internal/sweep` on the worker at minute 0 of each hour (UTC).
The sweep is the recovery path for lost webhooks, changed protected refs, missed uninstalls, and work that a bad release dropped. It reconciles from GitHub state. It does not replay events.
It reconciles policy pushes and proposals, withdraws stale results, handles missing uploads and re-checks, and warns about or enforces expired exceptions. It never turns unreadable evidence into a pass.

An exception holds through its date, in UTC calendar days. The App opens an `archfit-expiry` issue from seven days before the date.
After the date, the sweep withdraws an old result and asks for a fresh run when it can. Otherwise it publishes the expired-exception failure.
An accepted default-branch result can also keep an `archfit-drift` issue. Unread evidence is not clean.

### Grant

An operator adds a task to the operator queue. The worker checks the operator token, then writes the account record and its entitlement in one transaction.
The task body is JSON `{"installation_id": <id>, "until": "<RFC 3339>"}`, with the header `X-Archfit-Operator: Bearer <operator token>`.

### Worker routing

Each caller of the worker has one route. Terraform pins it at the queue level (`uriOverride`, enforced):

| Caller          | Worker route              | Rate and retries                                               |
| --------------- | ------------------------- | -------------------------------------------------------------- |
| Webhook queue   | `POST /internal/webhooks` | 5/s, 10 at a time. Retries for 2 hours, backoff 10 s to 600 s. |
| Operator queue  | `POST /internal/grants`   | 1/s, 1 at a time. 5 attempts in 1 hour.                        |
| Cloud Scheduler | `POST /internal/sweep`    | Hourly. No body and no secret.                                 |

Each caller sends an OIDC token of the invoker service account, with the worker URL as its audience.
`ARCHFIT_WORKER_URL` is that URL with no trailing `/`. `ARCHFIT_INVOKER` is the e-mail of the invoker. The App refuses a worker request whose token has another audience or another e-mail.
A webhook task names the invoker in its own `oidcToken`, so the public service account needs `roles/iam.serviceAccountUser` on the invoker account.

## Trust rules

- GitHub authentication proves the workflow and the run, not the truth of the result. A digest binds bytes, not correctness.
- A passkey confirms an action with user verification. It does not prove that a person read or understood the request.
- No language model output decides the gate.
- A failure to prove authority or approved inputs never becomes a pass.
- The App warns about ruleset settings, but an administrator can change or bypass the rules. The branch ruleset must require `archfit/gate`, and must not let the App bypass it. A push ruleset for `.archfit.yaml`, where GitHub has one, needs the App's bypass. See [Configure the ruleset](user-guide.md#configure-the-ruleset).

The check conclusion of each status is in [Pull request and comment](user-guide.md#pull-request-and-comment). `AGENTS.md` names the two cases of `unknown` that are neutral.

## UI routes

The shell serves these routes. Repository pages need sign-in. Each page reads its data from an authorized API, not from the shell.
The repository prefix is `/r/{owner}/{repo}`, and its API prefix is `/api/repos/{owner}/{repo}`. `/repos` is an unknown page, not an alias.

| Page route                    | Data and actions                                                                                                                                              |
| ----------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `/`                           | The owner queue from `GET /api/owner-actions`, and the first-run state from `GET /api/repos`. Sign-in or admission state when needed.                         |
| `/repositories`               | The repository list from `GET /api/repos` and its settings probe.                                                                                             |
| `/admin`                      | Installation administration and first-passkey confirmations, for operators only.                                                                              |
| Prefix                        | Home reads `/home`. Before the first approval, the state is `advisory` when an advisory policy and the workflow are on the default branch, else `not_set_up`. |
| Prefix + `/policy`            | Reads `/policy`. `?edit=1` opens the YAML editor, which previews and submits through the `/policy/edit` endpoints.                                            |
| Prefix + `/requests/{number}` | Reads `/requests/{number}` and its previews. Owner answers use its answer endpoints.                                                                          |
| Prefix + `/pull/{number}`     | Reads `/pulls/{number}`. The page and the GitHub comment use the same feedback model.                                                                         |
| Prefix + `/passkeys`          | Reads and manages the passkeys of the user through the `/passkeys` endpoints.                                                                                 |
| Prefix + `/owner/{action}`    | Reads `/owner/{action}/view`, and submits the first-policy, workflow, confirm, or revert action.                                                              |

A page route does not prove that its API is available. A fresh upload, not a page load, gives a new result.
The [UI contract](../internal/control/ui/module.md) has the API details.

## State

- One Firestore database in Native mode holds all state, behind the `Store` seam. The store is partitioned by installation, and every key carries its tenant.
- Archfit 4 gate records use `v4/` keys: repositories, requests, approvals, proposals, policy pushes, pull records, and their indexes. Passkeys and short-lived challenges also use `v4/` keys. Repository names in keys are lower case.
- Values carry a schema tag and decode strictly. Archfit 4 gate records never read or write Archfit 3 keys.
- `CompareAndSwapAll` writes several keys of one tenant in one commit, each under a precondition on what it read. Related records and indexes change together.
- `CompareAndSwap` on one key commits under the document's `updateTime` precondition, or with `exists=false`. It holds across all instances.

The Firestore driver ([`store/firestore`](../internal/store/firestore/module.md)) uses the REST API over `net/http`, with the service account token from the metadata server.
Its layout is one collection, `kv`, with one document for each key. A document has `tenant` (integer) and `value` (bytes). The document ID is the tenant and the hex form of the key.

- The driver needs only the automatic single-field indexes on `tenant`. The uninstall and the sweep query it, so never exempt it.
- `value` is exempt from single-field indexes. No query reads it, and writes cost less.
- No TTL policy: the App stores no timestamp field. An expired publication lease stays as one small document for each head, until the next lease on that head or the uninstall.
- Daily backups keep 7 days. A restore makes a new database and never overwrites the live one.

During a rollout, two revisions run at the same time. Each change of a stored format must stay readable by the previous revision.
A rollback does not undo stored data or GitHub policy changes. The `v4/` key space keeps the older gate and the Archfit 4 gate apart.

## Concurrency

Retries, duplicates, and two services make races more likely than in one process.

- **Account state.** Account writes its record and the entitlement together, with one `CompareAndSwapAll` from the bytes it read. A concurrent writer makes the swap fail. Account reads again and applies its change on top, so a grant is never lost.
- **Publications of one head.** Each write to GitHub for one head (an upload, a sweep repair, the pending check, and the waiver notice) holds a lease in the store, keyed by installation and head SHA. The holder reads the check, compares the receipts, and writes. An older publication cannot overwrite a newer one, and a late pending check cannot replace a verdict. A store error writes nothing.
- **Lease timing.** A lease lasts 60 seconds. The holder stops its own work 10 seconds before that. A call that fails after it sent a request to GitHub keeps the lease until it expires. An upload reads its inputs again inside the lease, and writes nothing when they changed.

**Remaining limit.** A request that GitHub applies more than 10 seconds after the holder's deadline can land after another instance took over. The last write wins until the next sweep.
For this reason the pending gate check on webhooks is not created ([open decision 1](#open-decisions)). Branch protection already blocks a merge while a required check is missing, and GitHub shows it as "Expected".

## Failure handling

| Failure                                     | Behavior                                                                          |
| ------------------------------------------- | --------------------------------------------------------------------------------- |
| The worker answers 5xx, or is down          | The queue retries for about 2 hours. The sweep repairs what is still missing.     |
| The worker answers success without the work | The task is gone. The sweep repairs the gate and control state.                   |
| The platform refuses a dispatch (401, 403)  | The App never sees it. The alert `archfit task dispatches fail` catches it.       |
| The queue is down at intake                 | Intake answers `503` and logs an error. GitHub records a failed delivery.         |
| Firestore is down                           | Store calls fail. No lease, so nothing is published: uploads get `503`.           |
| GitHub API errors or rate limits            | The worker retries through the queue. The upload returns the error to the Action. |
| A webhook is lost before intake             | The sweep repairs the checks. GitHub keeps failed deliveries for 3 days.          |
| A bad release                               | [Roll back](operator-guide.md#roll-back-a-release).                               |

## Security model

| Asset, by impact                | Why it matters                                                                           |
| ------------------------------- | ---------------------------------------------------------------------------------------- |
| GitHub App private key          | It acts as the App on every installation: checks, comments, contents, and workflow runs. |
| Gate integrity                  | A wrong `success` lets a blocked change merge.                                           |
| Cloud owner and deploy identity | Together they control the runtime, the secrets, and the images.                          |
| Webhook secret                  | A forged webhook starts work. Inputs still come from GitHub, so it cannot pass a gate.   |
| Operator token                  | It grants or clears entitlements.                                                        |
| OAuth secret and cookie key     | Session forgery or theft for UI users.                                                   |
| Tenant state                    | Entitlements, records, and passkeys. No source and no reports.                           |
| Anthropic key                   | Spend on the provider account. The App budget counter caps managed use.                  |

| Boundary                  | Threat                                             | Control                                                                                     |
| ------------------------- | -------------------------------------------------- | ------------------------------------------------------------------------------------------- |
| Internet → public service | A forged webhook or upload                         | The webhook signature. The OIDC token, the envelope, and the revision binding of uploads.   |
| Internet → public service | A request flood, cost growth                       | Body caps, an instance cap, budget alerts, and the Cloud Run quota.                         |
| Internet → worker         | A direct call to internal routes                   | The worker is not reachable from the internet. See [Worker protection](#worker-protection). |
| Public service → queue    | A compromised public service queues harm           | The worker checks the webhook signature again. The public service cannot reach grants.      |
| Operator → grants         | An unauthorized grant                              | The operator queue only, the operator token, and the audit log.                             |
| CI → Google Cloud         | A deploy from a fork, a branch, or a stolen secret | Workload Identity Federation bound to one repository, `main`, and one workflow. No keys.    |
| Tenant → tenant           | One installation reads another one's state         | The tenant comes from a verified identity only. `store/storetest` tests tenant-scoped keys. |
| App → logs                | Secrets or content in logs                         | Logs hold IDs, digests, outcomes, and timings only.                                         |

- Each component has its own service account with only the roles it needs. No service account keys exist.
- The public service reads and writes state, reads its secrets, and adds tasks to the webhook queue. The worker reads and writes state and reads its secrets.
- The deploy identity pushes images and deploys revisions. It cannot change IAM. It reads the settings that the post-release check compares.
- Terraform owns every IAM binding and service setting. CI changes only images and traffic.
- Firestore has no IAM for each collection. Both runtime identities can read all tenants, so isolation is a property of the code and its tests.

### Worker protection

The worker serves grants, so four independent guards protect it:

1. **Network.** Internal ingress. Only Cloud Tasks and Cloud Scheduler of the same project reach it.
2. **Identity.** The invoker check is on. Only the invoker identity can call it.
3. **Routing.** Each queue sets its own target and identity (`uriOverride`, enforced). A task creator names only the queue, so the public service cannot aim a task at the grants route.
4. **Grants token.** The grants route also needs the operator token. Only the worker has it.

The deploy identity can change the ingress and the invoker check. So each release checks the worker exposure and the queue routing, and fails if either differs.
The public service turns its invoker check off and has no `allUsers` invoker grant. This also works with the "domain restricted sharing" policy of an organization.

### Secrets and data

- Secret Manager holds every secret. Each service mounts only the secrets of its role, as files, and each revision pins its versions.
- Values never enter Terraform state, environment variables, images, logs, or task payloads. The exception is the operator token in a grant task, until the task runs.
- For the beta, the App private key is in Secret Manager and in App memory. The move to Cloud KMS signing is local to `internal/github/auth`, which signs JWTs without a library.
- State and backups stay in `europe-west1`. An uninstall deletes the state of the tenant, and the sweep catches a missed uninstall. Backups keep deleted data for up to 7 days.
- Google-managed encryption at rest protects the state. Reports, checks, and comments stay on GitHub. Assist prompts go to Anthropic only after consent.

### Supply chain

- Every workflow pins each action by commit SHA.
- A release builds one image for each commit, and deploys it by digest.
- Dependabot proposes updates of the web dependencies in pull requests.

Known gaps:

- Tenant isolation in Firestore depends on code and tests, not on IAM.
- The App private key is in memory until KMS signing exists.
- Without a Google Cloud Organization, no central policy prevents service account key creation. The [project guardrails](operator-guide.md#project-guardrails) and the alert make up for it.
- The `Dockerfile` pins its base images by tag, not by digest. CI runs no vulnerability scan.

## Configuration

The App reads environment variables, not a `.env` file. Secret variables name files: they never hold the value. See [`.env.example`](../.env.example).

| Variable                                      | Meaning                                                                                                  |
| --------------------------------------------- | -------------------------------------------------------------------------------------------------------- |
| `ARCHFIT_ADDR`                                | Listen address. Default `:8080`.                                                                         |
| `ARCHFIT_BASE_URL`                            | Public URL and OIDC audience, with no trailing `/`. Production: `https://app.coupling.dev`.              |
| `ARCHFIT_GITHUB_APP_ID`                       | GitHub App ID.                                                                                           |
| `ARCHFIT_GITHUB_PRIVATE_KEY_FILE`             | File of the GitHub App private key.                                                                      |
| `ARCHFIT_GITHUB_WEBHOOK_SECRET_FILE`          | File of the webhook secret.                                                                              |
| `ARCHFIT_GITHUB_WEBHOOK_SECRET_PREVIOUS_FILE` | Optional. File of the previous webhook secret, only during a rotation. Both secrets are accepted.        |
| `ARCHFIT_GITHUB_OAUTH_CLIENT_ID`              | OAuth client ID. The `worker` role does not use it.                                                      |
| `ARCHFIT_GITHUB_OAUTH_SECRET_FILE`            | File of the OAuth client secret. The `worker` role does not read it.                                     |
| `ARCHFIT_COOKIE_KEY_FILE`                     | File of the 32-byte session cookie key. The `worker` role does not read it.                              |
| `ARCHFIT_OPERATOR_TOKEN_FILE`                 | File of the bearer token of the operator routes. The `public` role does not read it.                     |
| `ARCHFIT_STORE`                               | `memory` (default) or `firestore`.                                                                       |
| `ARCHFIT_FIRESTORE_PROJECT`                   | Google Cloud project ID. Required with `firestore`. A missing or invalid value stops the startup.        |
| `ARCHFIT_FIRESTORE_DATABASE`                  | Firestore database ID. Empty selects `(default)`, the only database in the free quota.                   |
| `FIRESTORE_EMULATOR_HOST`                     | Emulator `host:port`. Plain HTTP, no credentials, and one warning at startup. Never set it on Cloud Run. |
| `ARCHFIT_ROLE`                                | `all` (default), `public`, or `worker`.                                                                  |
| `ARCHFIT_QUEUE`                               | `inline` for the local `all` role (default). `public` needs `cloudtasks`. `worker` never queues.         |
| `ARCHFIT_TASKS_QUEUE`                         | `projects/<p>/locations/<l>/queues/<q>`, for `cloudtasks`.                                               |
| `ARCHFIT_WORKER_URL`                          | Worker service URL and token audience, with no trailing `/`. For `cloudtasks` and the `worker` role.     |
| `ARCHFIT_INVOKER`                             | Service account e-mail of the queue and Scheduler calls. For `cloudtasks` and the `worker` role.         |
| `ARCHFIT_APPROVED_ACCOUNTS`                   | Comma-separated logins served without operator admission. Default `alexei-led,vladikk,coupling-dev`.     |
| `ARCHFIT_OPERATORS`                           | Comma-separated GitHub user IDs of the operators. Default `1898375,1788671`.                             |
| `GOOGLE_CLOUD_PROJECT`                        | Optional. Project ID of the log trace field. Empty: log lines name no trace.                             |
| `K_REVISION`                                  | Set by Cloud Run. Written as `revision` on every log line.                                               |

The runtime stack sets these values for production. See [Settings](../infra/README.md#settings).

## Design choices

The App runs the existing Go binary, with drivers behind the existing seams. It uses managed services that cost nothing at beta scale, and adds a paid one only when its trigger fires.
The beta workload is about 10 repositories and a few thousand requests a month. The state is in kilobytes.

### Options

| Area             | Chosen                             | Not chosen, and why                                                                                                                                         |
| ---------------- | ---------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Compute          | Cloud Run, two services, one image | One service: no retries past GitHub's 10 s. GKE or VMs: fixed cost and patching.                                                                            |
| Webhook hand-off | Cloud Tasks                        | Pub/Sub: no named deduplication or rate limit for each queue. Synchronous: work lost after a disconnect.                                                    |
| State            | Firestore over REST                | Firestore SDK: many dependencies. Cloud Storage: no free tier in the EU. Memorystore or Cloud SQL: fixed cost.                                              |
| Custom domain    | Cloud Run domain mapping           | Load balancer: fixed monthly cost. Firebase Hosting: 60 s limit and cookie stripping.                                                                       |
| Analytics        | Log Analytics on retained logs     | BigQuery tables and a pipeline: more parts for the same questions.                                                                                          |
| Platform         | Google Cloud                       | Cloudflare Containers: a TypeScript Worker around the Go container, secrets only as environment variables, weaker alerts, and a higher floor at this scale. |

| Add this                          | When                                                                                       |
| --------------------------------- | ------------------------------------------------------------------------------------------ |
| Staging services and a second App | The first installation outside the owner and friends, or a release that breaks production. |
| Load balancer and Cloud Armor     | Leaving the beta, a need for edge rate limits or a WAF, or domain mapping problems.        |
| Cloud KMS signing for the App key | Before paying customers.                                                                   |
| Memorystore                       | GitHub rate limits bite, and conditional requests are not enough.                          |
| Cloud SQL                         | The App stores reports, or needs relational queries.                                       |
| Cloud Run jobs or a sandbox       | Managed discovery is turned on.                                                            |

At beta scale everything fits in the free tiers: about $0–1 a month. A warm public instance adds about $5–10. The main cost drivers are warm instances, a retry storm in the queue, and log volume.

### Open decisions

Each decision has a default. The design uses the default until the owner changes it.

| #   | Decision                                  | Default           | Other choice                                                          |
| --- | ----------------------------------------- | ----------------- | --------------------------------------------------------------------- |
| 1   | Create the pending gate check on webhooks | No                | Keep it. The lease leaves only a late write of a stalled holder.      |
| 2   | Region                                    | `europe-west1`    | `us-central1` at the same price. The Firestore location is permanent. |
| 3   | Warm public instance                      | No                | About $5–10 a month, no cold starts.                                  |
| 4   | Google Cloud Organization                 | None for the beta | Create one before a second admin joins, or before paying customers.   |
| 5   | Staging environment                       | None for the beta | See the trigger in [Options](#options).                               |

### Known limits

- A store outage stops all publication. Checks stay as they were until the store is back.
- The release canary gets no real webhooks or uploads.
- Cloud Run domain mapping is in Preview, with no SLA.
- Two instances for each service cap cost and throughput. This is on purpose for the beta.
