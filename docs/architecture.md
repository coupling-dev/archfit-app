# Architecture

The Archfit App does two jobs. It decides the `archfit/gate` check of each pull request, and it lets the policy of a repository change only through its owners.
The engine runs in the customer's GitHub Actions workflow, not in the App. The App receives the result, and decides what the result proves.

This page is for contributors. The [user guide](user-guide.md) shows what owners and authors see, the [operator guide](operator-guide.md) shows how to run the App, and the [module contracts](../internal/module.md) describe the code.

## Where the App fits

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/system-dark.svg">
    <img src="assets/system-light.svg" alt="Archfit runs in four places and reads one policy. 1, on your machine, the CLI runs archfit can and archfit check, and it gives exit code 0 for pass, 1 for fail, or 2 for unknown. 2, in pull request CI, the Archfit Action runs the same check and needs no account. 3, the Archfit App shows the archfit/gate check, advisory or required, and needs a beta account. 4, an owner answers a request with a passkey, and the App merges the archfit/policy pull request, only when a rule must move. All four read .archfit.yaml on the default branch. A change to the policy reaches it only through the policy pull request. This copy marks the Archfit App and the owner answers, the part that the App repository holds." width="900">
  </picture>
</p>

The engine and the Action run in the customer's repository. The App holds the third and fourth parts: the `archfit/gate` check and the owner answers.

## System context

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/architecture-context-dark.svg">
    <img src="assets/architecture-context-light.svg" alt="The components of the hosted App, and how each caller proves who it is. GitHub sends webhooks with the webhook signature, and report uploads with an Actions OIDC token, to the public service. Browsers reach the UI there after OAuth sign-in, and an owner approval needs a passkey. The public service puts each webhook into the webhook queue as two tasks. An operator adds grants through the operator queue, and Cloud Scheduler calls the hourly sweep. The worker has internal ingress only, and each call to it carries an OIDC token of the invoker account. Both services call the GitHub API with an installation token. Each service reaches Firestore, Secret Manager, and Cloud Logging with its own service account, and no keys. The state holds no source code and no reports." width="900">
  </picture>
</p>

Two Cloud Run services run the same image. GitHub closes a webhook connection after 10 s, so the public service only checks a webhook and puts it in a queue.
The worker does the slow and privileged work. Only the queues and Cloud Scheduler can call it. [Roles](configuration.md#roles) gives the settings of each service.

## Trust rules

The design on this page follows from these rules:

- **A result is a claim.** GitHub proves which workflow run uploaded it, and a digest binds its bytes. Nothing proves that the analysis is correct.
- **The inputs come from the default branch.** The App reads the policy, its approved state, and the workflow from GitHub, at the tip of the default branch. A file in the pull request changes nothing.
- **Missing evidence is never a pass.** When the App cannot prove an input or an authority, the check is `unknown`.
- **Only an owner's passkey changes the policy.** The passkey binds the answer to the exact change. A GitHub review never approves a policy change.
- **No language model decides a check.**

An administrator can still change or bypass the branch rules. The App warns about the ruleset, but cannot prevent this.

## Decide a check

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/trust-chain-dark.svg">
    <img src="assets/trust-chain-light.svg" alt="The Action uploads the result with a GitHub OIDC token. The App checks four things in order. 1 The run: the OIDC token names this repository and this workflow run. If this fails, the App refuses the upload and writes no check. 2 The workflow file matches the one on the default branch. 3 The engine release is in the App manifest. 4 The policy digest matches the policy on the default branch. If one of these three fails, archfit/gate is unknown, and the check names the next step. When all four hold, the App publishes archfit/gate and one comment. GitHub proves which workflow uploaded the result. The result itself is a claim of that workflow." width="900">
  </picture>
</p>

The Action waits for the verdict, so the upload is synchronous, with a 55 s deadline.
A refused upload gets an HTTP error (400, 401, 403, 409, 429, or 503), and no check is written. The HTTP 200 answer means accepted, not passed.
An envelope that disagrees with GitHub, a fork, and an invalid result also give `unknown`.
[Pull request and comment](user-guide.md#pull-request-and-comment) shows each status as the author sees it. The [ingest contract](../internal/gate/ingest/module.md) gives the exact checks of each stage.

## Change the policy

### Requests and answers

1. An author comments `/archfit request <reason>`. The App reads the errors from the result that it accepted for the head, not from the comment. It opens one request for each error that a request can cover.
2. In required mode, a failed check becomes `waiting` when open requests cover all its errors.
3. An owner answers in the App. An answer that allows more needs a passkey, which signs the request, the answer, and the digest of the policy change.
4. The App writes the answers to the `archfit/policy` pull request. Before it merges, it checks that the head, the files, and the digest did not change.

Only one App answers on a repository: the App at the `endpoint` input of the workflow on the default branch. [Answer a request](user-guide.md#answer-a-request) shows the owner's side.

### Check again after a merge

A merged policy does not change a check by itself. Only a new upload gives a new result. So the App checks each affected pull request again, with the first step that applies:

1. A run of the head is queued or running: wait for its upload.
2. The latest run of the head reads the policy from the target tip, and is younger than 30 days. Since its base, the target changed only in `.archfit.yaml`: run it again. The re-run checks the same code, so only the policy is new.
3. The pull request comes from the same repository: update its branch.
4. Otherwise: tell the author why no check can run.

### Changes outside the flow

An administrator's first approval turns change control on. After that, a push can still change `.archfit.yaml` without an owner's answer. Then the repository leaves the flow, and each check is `unknown` until an owner confirms or reverts the change.
A change of the workflow also needs an owner approval. [Owner actions](user-guide.md#owner-actions) shows both.

## Background work

### Webhooks

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/architecture-webhook-dark.svg">
    <img src="assets/architecture-webhook-light.svg" alt="Six steps across four lanes. 1 GitHub sends a signed webhook, and closes the connection after 10 seconds. 2 The public service checks the signature and queues two tasks. 3 It answers 202 to GitHub, or 503 when a task cannot be queued. 4 The webhook queue holds the gate task and the control task, named by the delivery ID. 5 The worker checks the signature again and does the work. 6 The worker writes the check run and the comment on GitHub. A 5xx answer makes the queue retry for about 2 hours, and the hourly sweep repairs what is still missing." width="900">
  </picture>
</p>

- The worker checks the signature again, because a task in the queue proves nothing. A forged webhook can start work, but it cannot pass a check: the inputs still come from GitHub.
- Each delivery becomes two tasks: gate and control. A failure of the control task never blocks or repeats the gate work.
- The task name is the delivery ID, so Cloud Tasks drops a repeated delivery for 24 hours. Pub/Sub has no named deduplication, so the App uses Cloud Tasks.
- The worker logs a permanent error and answers success, so the queue does not try it again.

### Hourly sweep

Cloud Scheduler calls the sweep on the worker each hour. The sweep reads the current state from GitHub, and repairs what events missed: lost webhooks, changed protected refs, missed uninstalls, and missing or stale results. It never replays events.
The sweep also does the timed work: it enforces expired exceptions, and opens and closes the issues of [Expiry and drift](user-guide.md#expiry-and-drift).

## State and races

One Firestore database holds all state. Retries, repeated deliveries, and two services make races normal, so four rules keep the state correct:

- **Each key belongs to one installation.** The installation comes only from a verified identity. Code and tests enforce this isolation, not IAM: both services can read all installations.
- **Each write is a compare-and-swap.** A write succeeds only when the data that the writer read did not change. The loser reads again and applies its change on top, so a grant is never lost.
- **One writer publishes the check of a head.** A 60 s lease, for each installation and head SHA, covers each publication. The holder reads the check and the inputs again before it writes, so an older run never overwrites a newer one.
- **A stored format stays readable by the previous revision.** Two revisions run during a release. A rollback does not undo stored data, or policy changes on GitHub.

GitHub can still apply a write after its lease expired. Then the last write wins until the next sweep. For this reason the App does not create a pending check when a webhook arrives.
The [driver contract](../internal/store/firestore/module.md) gives the document layout.

## Failures

The App retries first, then repairs, and never publishes what it cannot prove:

- The queue tries a failed task again for about 2 hours. Then the sweep repairs what is still wrong.
- When the worker answers success without the work, the task is gone. The sweep repairs the result.
- When the queue is down at intake, the public service answers `503`. GitHub keeps the failed delivery for 3 days, and an operator can send it again.
- When Firestore is down, the App takes no lease and publishes nothing. Uploads get `503`, and the checks stay as they were.

[Alerts](operator-guide.md#alerts) tells an operator which failure happened.

## Security

### Worker protection

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/architecture-worker-dark.svg">
    <img src="assets/architecture-worker-light.svg" alt="Four guards protect the worker, because it serves grants. 1 Network: the worker has internal ingress, so a request from the internet is refused. 2 Identity: the caller needs an OIDC token of the invoker account. 3 Routing: each queue has one fixed route. The public service creates tasks in the webhook queue, and they reach only /internal/webhooks, where the worker checks the webhook signature again. The operator creates tasks in the operator queue, and they reach only /internal/grants, where 4 the worker also needs the operator token. Cloud Scheduler reaches only /internal/sweep. A task creator names only the queue, so the public service cannot aim a task at /internal/grants. Each release checks guards 1 to 3, and fails if one changed." width="900">
  </picture>
</p>

The deploy identity can change the ingress and the invoker check. So each release checks guards 1 to 3 after it deploys. [Worker calls](configuration.md#worker-calls) gives the identity settings.

### Secrets and data

- **The App private key is the most valuable secret.** It acts as the App on every installation. It is in Secret Manager and in App memory. Cloud KMS signing replaces it before paying customers.
- **Each service mounts only the secrets of its role**, as files at pinned versions. Secret values never go into Terraform state, environment variables, images, logs, or task payloads. The one exception is the operator token in a grant task, until the task runs.
- **Terraform owns every IAM binding.** CI deploys through Workload Identity, bound to one repository, `main`, and one workflow, with no keys. CI changes only images and traffic.
- **Body caps, an instance cap, and budget alerts** limit the cost of a request flood.
- **Builds are pinned.** Each workflow pins its actions by commit SHA, and a release deploys one image by digest. The `Dockerfile` pins its base images by tag only, and CI runs no vulnerability scan.
- **State and backups stay in `europe-west1`.** An uninstall deletes the state of the installation. Daily backups keep deleted data for up to 7 days.

[Service choices](../infra/README.md#service-choices) gives why the App uses these services, what to add later, and the open decisions.
