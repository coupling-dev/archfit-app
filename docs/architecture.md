# Architecture

The Archfit App is a GitHub App. It receives engine results, publishes pull request feedback, and controls changes to the repository policy.
The engine runs in the customer's GitHub Actions workflow. The App uses GitHub and its own store as authorities. An uploaded result stays a claim of the workflow that sent it.

This page explains how the parts fit, and why. It is for contributors. Owners use the [user guide](user-guide.md), and operators use the [operator guide](operator-guide.md). [Configuration](configuration.md) gives each setting.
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

Both Cloud Run services run the same image. The role of a process selects its routes and its secrets:

- **`public`** serves GitHub, the browser, and the uploads. It never serves `/internal/*`.
- **`worker`** does the webhook work, the grants, and the sweep. It never serves the UI or the upload.
- **`all`** serves every route in one process, with inline webhook work. It is for local runs and tests only.

Each role reads only its own secrets. [Roles](configuration.md#roles) lists the routes and the secrets of each role. The page routes of the web app are in [Development](development.md#ui-routes).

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
Invalid payloads, mismatches, unsupported events, and forks become `unknown`, never neutral or skipped. Stale attempts and moved heads are refused. An HTTP 200 answer means that the App accepted the upload, not that the check passed.
The [ingest contract](../internal/gate/ingest/module.md) gives the binding of merge groups and stale attempts. The [result contract](../internal/wire/result/module.md) gives the results that the App reads.

### Webhook

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/architecture-webhook-dark.svg">
    <img src="assets/architecture-webhook-light.svg" alt="Six steps across four lanes. 1 GitHub sends a signed webhook, and closes the connection after 10 seconds. 2 The public service checks the signature and queues two tasks. 3 It answers 202 to GitHub, or 503 when a task cannot be queued. 4 The webhook queue holds the gate task and the control task, named by the delivery ID. 5 The worker checks the signature again and does the work. 6 The worker writes the check run and the comment on GitHub. A 5xx answer makes the queue retry for about 2 hours, and the hourly sweep repairs what is still missing." width="900">
  </picture>
</p>

GitHub closes a webhook connection after 10 s and does not redeliver by itself. So intake only verifies and queues, and the worker does the work.

- A task carries GitHub's own body and headers. The worker checks the signature again, so the queue is not trusted, and the two services share no App-defined contract.
- The gate half and the control half are separate tasks. A control failure never blocks or repeats gate work.
- A task name is the delivery ID and the half. Cloud Tasks refuses a name for up to 24 hours after the task ran, so a redelivery inside that window is a duplicate.
- Intake answers `202` only when both tasks are in the queue. If an enqueue fails, intake answers `503`. No inline fallback runs.
- A transient error answers 5xx, and the queue retries for about 2 hours. A permanent error answers success and is logged.

The [Cloud Tasks contract](../internal/queue/cloudtasks/module.md) gives the task format and its limits.

### Requests and answers

An author or a collaborator with write or admin permission comments `/archfit request <reason>`.
The App reads the current pull record, and the `archfit-result` artifact that matches its recorded digest. It creates or joins a request for each eligible error. A matching deny rule answers instead.
In required mode, a failed result becomes `waiting` only when open requests cover all its errors.

Only the App whose base URL is the `endpoint` input of the workflow on the default branch answers. So two Apps on one repository never both answer.
A workflow without an `endpoint` gets no answer. An `endpoint` written as an expression cannot be compared, and the App answers.

Each answer that loosens the policy needs a passkey assertion, bound to the request, the answer, and the digest of the change. Reject needs none.
The answers join on the `archfit/policy` pull request. The App checks its head, its files, and its digest before it sets the check and tries the merge. A recorded answer does not prove that GitHub merged the proposal.
[Answer a request](user-guide.md#answer-a-request) gives each answer and its policy change, as [policy3](../internal/wire/policy3/answer.go) defines it.

### Approvals and re-check

An administrator's first approval starts change control. Later owner approvals are recorded for one change, and used once when the matching proposal merges.
A policy push outside this flow puts the repository outside the flow, and opens an issue. Checks are `unknown` until an owner confirms or reverts the policy.
A workflow change also needs an owner approval, except a change of only the Action ref to an accepted release. See [Owner actions](user-guide.md#owner-actions).

After a proposal merges, the App refreshes the affected pull requests. It asks for a re-run of the latest completed run of the live head only when both these are true:

- The run is younger than 30 days, and it read the tip of the target.
- The target changed only in `.archfit.yaml` since the base of the event.

A run in progress is left alone. Otherwise the App tries an expected-head branch update of an eligible pull request from the same repository, or explains why it cannot. Only a fresh upload gives a new result.

### Sweep

Cloud Scheduler calls `POST /internal/sweep` on the worker each hour. The sweep is the recovery path for lost webhooks, changed protected refs, missed uninstalls, and work that a bad release dropped.
It reconciles from GitHub state, and does not replay events. It never turns unreadable evidence into a pass.
It reconciles policy pushes and proposals, withdraws stale results, handles missing uploads and re-checks, and enforces expired exceptions. It also opens and closes the expiry and drift issues. See [Expiry and drift](user-guide.md#expiry-and-drift).

### Grants and worker calls

An operator grants access through the operator queue, never through the public service. The worker checks the operator token, then writes the account record and its entitlement in one transaction.
[Routine work](operator-guide.md#routine-work) gives the grant task.

Each caller of the worker has one route, and Terraform pins it at the queue. [Worker protection](#worker-protection) gives the guards, and [Worker calls](configuration.md#worker-calls) gives the identity settings.

## Trust rules

- GitHub authentication proves the workflow and the run, not the truth of the result. A digest binds bytes, not correctness.
- A passkey confirms an action with user verification. It does not prove that a person read or understood the request.
- No language model output decides the gate.
- A failure to prove authority or approved inputs never becomes a pass.
- The App warns about ruleset settings, but an administrator can change or bypass the rules. The branch ruleset must require `archfit/gate`, and must not let the App bypass it. A push ruleset for `.archfit.yaml`, where GitHub has one, needs the App's bypass. See [Configure the ruleset](user-guide.md#configure-the-ruleset).

The check conclusion of each status is in [Pull request and comment](user-guide.md#pull-request-and-comment). `AGENTS.md` names the two cases of `unknown` that are neutral.

## State

- One Firestore database in Native mode holds all state, behind the `Store` seam. The store is partitioned by installation, and every key carries its tenant.
- Archfit 4 gate records use `v4/` keys: repositories, requests, approvals, proposals, policy pushes, pull records, and their indexes. Passkeys and short-lived challenges also use `v4/` keys. Repository names in keys are lower case.
- Values carry a schema tag and decode strictly. Archfit 4 gate records never read or write Archfit 3 keys.
- `CompareAndSwapAll` writes several keys of one tenant in one commit, each under a precondition on what it read. Related records and indexes change together.
- `CompareAndSwap` on one key commits under the document's `updateTime` precondition, or with `exists=false`. It holds across all instances.

The Firestore driver uses the REST API over `net/http`, with the service account token from the metadata server. The [driver contract](../internal/store/firestore/module.md) gives its document layout and its indexes.

During a rollout, two revisions run at the same time. Each change of a stored format must stay readable by the previous revision.
A rollback does not undo stored data or GitHub policy changes. The `v4/` key space keeps the older gate and the Archfit 4 gate apart.

## Concurrency

Retries, duplicates, and two services make races more likely than in one process.

- **Account state.** Account writes its record and the entitlement together, with one `CompareAndSwapAll` from the bytes it read. A concurrent writer makes the swap fail. Account reads again and applies its change on top, so a grant is never lost.
- **Publications of one head.** Each write to GitHub for one head (an upload, a sweep repair, the pending check, and the waiver notice) holds a lease in the store, keyed by installation and head SHA. The holder reads the check, compares the receipts, and writes. An older publication cannot overwrite a newer one, and a late pending check cannot replace a verdict. A store error writes nothing.
- **Lease timing.** A lease lasts 60 seconds. The holder stops its own work 10 seconds before that. A call that fails after it sent a request to GitHub keeps the lease until it expires. An upload reads its inputs again inside the lease, and writes nothing when they changed.
- **Setup rechecks.** A setup recheck holds a 10-minute lease for each pull request. A busy lease returns a retryable error, and the queue retries.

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
- State and backups stay in `europe-west1`. An uninstall deletes the state of the tenant, and the sweep catches a missed uninstall. Daily backups keep deleted data for up to 7 days.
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
