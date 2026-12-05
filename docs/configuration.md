# Configuration

This page gives each setting of the App: the roles of a process, the environment variables, and what a worker call needs.
It is for anyone who runs the App: a contributor on a workstation, or an operator in production.
The production values are in [Settings](../infra/README.md#settings). The template for a local run is [`.env.example`](../.env.example).

## How the App reads settings

The App reads environment variables, not a `.env` file. A secret variable ends in `_FILE` and names a file. It never holds the value.
In production, each secret is a file at `/secrets/<secret>/value`. A missing or invalid required value stops the startup.

## Roles

Both Cloud Run services run the same image. `ARCHFIT_ROLE` selects the routes and the secrets of a process:

| Role            | Routes                                                                                                             | Secrets                                                          |
| --------------- | ------------------------------------------------------------------------------------------------------------------ | ---------------------------------------------------------------- |
| `public`        | `/health`, `/ready`, `POST /webhooks/github`, `POST /v1/reports`, OAuth, the UI and its APIs. Never `/internal/*`. | App key, webhook secret, OAuth secret, cookie key, Anthropic key |
| `worker`        | `POST /internal/webhooks`, `POST /internal/grants`, `POST /internal/sweep`. Never the UI or the upload.            | App key, webhook secret, operator token                          |
| `all` (default) | Every route in one process, with inline webhook work. Local runs and tests only.                                   | All                                                              |

A role never reads a secret outside its row, even when the variable is set. A missing secret of its own row stops the startup.

## Environment variables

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
| `ARCHFIT_ROLE`                                | `all` (default), `public`, or `worker`. See [Roles](#roles).                                             |
| `ARCHFIT_QUEUE`                               | `inline` for the local `all` role (default). `public` needs `cloudtasks`. `worker` never queues.         |
| `ARCHFIT_TASKS_QUEUE`                         | `projects/<p>/locations/<l>/queues/<q>`, for `cloudtasks`.                                               |
| `ARCHFIT_WORKER_URL`                          | Worker service URL and token audience, with no trailing `/`. For `cloudtasks` and the `worker` role.     |
| `ARCHFIT_INVOKER`                             | Service account e-mail of the queue and Scheduler calls. For `cloudtasks` and the `worker` role.         |
| `ARCHFIT_APPROVED_ACCOUNTS`                   | Comma-separated logins served without operator admission. Default `alexei-led,vladikk,coupling-dev`.     |
| `ARCHFIT_OPERATORS`                           | Comma-separated GitHub user IDs of the operators. Default `1898375,1788671`.                             |
| `GOOGLE_CLOUD_PROJECT`                        | Optional. Project ID of the log trace field. Empty: log lines name no trace.                             |
| `K_REVISION`                                  | Set by Cloud Run. Written as `revision` on every log line.                                               |

## Worker calls

The webhook queue, the operator queue, and Cloud Scheduler call the worker. Each one sends an OIDC token of the invoker service account, with the worker URL as its audience.

- `ARCHFIT_WORKER_URL` is that URL, and `ARCHFIT_INVOKER` is the e-mail of the invoker. The worker refuses a token with another audience or another e-mail.
- A webhook task names the invoker in its own `oidcToken`. So the public service account needs `roles/iam.serviceAccountUser` on the invoker account. The data stack grants it.
- Terraform pins the worker route of each queue (`uriOverride`, enforced). [Settings](../infra/README.md#settings) gives the rate and the retries of each queue.
