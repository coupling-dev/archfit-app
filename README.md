# Archfit App

**Architecture drift, caught at the pull request.**

[Archfit](https://github.com/coupling-dev/archfit) checks each change against the boundaries that your policy declares.
The Archfit App records owner decisions about that policy, and publishes the `archfit/gate` check.
When a change needs a new boundary, the author asks an owner. The App turns that question into a request, an owner answer with a passkey, and a reviewed policy change.
On GitHub the App is named **Archfit Review**.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/hero-dark.svg">
    <img src="docs/assets/hero-light.svg" alt="Five steps across three lanes: author, Archfit App, and owner. 1 The author sees archfit/gate fail, with the next step: ask an owner. 2 The author comments /archfit request with the reason. The App opens a request, and archfit/gate shows waiting. 3 The owner answers with a passkey, on the exact policy diff that the page shows. This is the only step that needs a passkey. 4 The App merges the policy pull request on archfit/policy. 5 The check runs again under the new policy, and archfit/gate gives pass. A GitHub review never approves a policy change. Each answer names the owner and the passkey." width="900">
  </picture>
</p>

> **Status:** beta. The hosted App needs an admitted account. The CLI and the Action work without one. See [Who the App serves](docs/user-guide.md#who-the-app-serves).

**[Set up the App](docs/user-guide.md#install-and-set-up)** · [Answer a request](docs/user-guide.md#answer-a-request) · [Read a check](docs/user-guide.md#pull-request-and-comment) · [All documentation](docs/README.md)

## The problem: a policy that anybody can change

A boundary check is only as strong as its policy. The engine does not let a pull request approve its own policy edit: a branch that edits `.archfit.yaml` gets `unknown`.
But the policy must change sometimes. Then anyone with merge rights can merge a separate policy pull request, and no record says who decided or why.
If owners decide in chat, nobody can find the decision a month later.

## What the App adds

| Without the App: the CLI or the Action alone               | With the App                                                                                                           |
| ---------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------- |
| The job fails on each status except `pass`.                | The `archfit/gate` check is advisory or required, and a comment says the next step.                                    |
| An author asks an owner outside the tool.                  | `/archfit request <why>` on the pull request opens a request, and the check is `waiting`.                              |
| An owner edits `.archfit.yaml` in a separate pull request. | An owner answers in the App. The App writes the change to the `archfit/policy` pull request and merges it.             |
| Anyone with merge rights can merge that pull request.      | The policy comes from the default branch. A change outside the flow makes checks `unknown` until an owner confirms it. |
| No record says who decided or why.                         | Each answer names the owner and the passkey, on the request issue and in the policy pull request.                      |

## How it works

The Archfit Action runs the engine in your GitHub Actions workflow and uploads the result. The App checks the upload against GitHub, publishes `archfit/gate` and one comment, and lets an owner answer each request with a passkey. The App then merges the policy change and checks the pull request again.
A passkey binds the owner's answer to the exact change that the page shows. A GitHub review never approves a policy change.

## Get started

Follow [Install and set up](docs/user-guide.md#install-and-set-up). It starts with a checklist: an admitted beta account, a repository admin who is listed in `owners`, and Archfit CLI 0.10.1 or later.
To get admitted, [request beta access](docs/user-guide.md#who-the-app-serves), then email [archfit@coupling.dev](mailto:archfit@coupling.dev) with the link to the issue. The operator needs this email to confirm your first passkey.

The path has five steps: install the App, open the setup pull request, merge it, approve the first policy with a passkey, and make the check required.
Without an account, use the [standalone workflow](https://github.com/coupling-dev/archfit-action/blob/main/docs/workflow.md#standalone-check) of the Action.

## What the App checks, and what it does not do

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/trust-chain-dark.svg">
    <img src="docs/assets/trust-chain-light.svg" alt="The Action uploads the result with a GitHub OIDC token. The App checks four things in order. 1 The run: the OIDC token names this repository and this workflow run. If this fails, the App refuses the upload and writes no check. 2 The workflow file matches the one on the default branch. 3 The engine release is in the App manifest. 4 The policy digest matches the policy on the default branch. If one of these three fails, archfit/gate is unknown, and the check names the next step. When all four hold, the App publishes archfit/gate and one comment. GitHub proves which workflow uploaded the result. The result itself is a claim of that workflow." width="900">
  </picture>
</p>

- **It does not run the engine.** The engine runs in your own workflow. The App reads the uploaded result.
- **It stores no source code and no reports.** It stores requests, approvals, and passkeys for each installation. Reports, checks, and comments stay on GitHub.
- **It does not trust the pull request's own files.** The policy and the workflow come from the default branch, and their digests must match.
- **It does not prove that a result is correct.** GitHub proves which workflow uploaded the result. The result itself is a claim of that workflow.
- **It never turns missing evidence into a pass.** A result that the App cannot verify is `unknown`, and it asks for action.
- **No language model decides a check.**

## Where it runs

The hosted App is at [app.coupling.dev](https://app.coupling.dev). It runs on Google Cloud in `europe-west1`.
The [operator guide](docs/operator-guide.md) covers admission, releases, and incidents. The [architecture](docs/architecture.md) explains how the App works inside.

[User guide](docs/user-guide.md) · [Operator guide](docs/operator-guide.md) · [Architecture](docs/architecture.md) · [Development](docs/development.md) · [Configuration](docs/configuration.md) · [Infrastructure](infra/README.md) · [License](LICENSE)
