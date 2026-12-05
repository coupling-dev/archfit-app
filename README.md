# Archfit App

**Architecture decisions, made and recorded on the pull request.**

[Archfit](https://github.com/coupling-dev/archfit) checks each change against the boundaries that your policy declares.
When a change needs a new boundary, the author asks an owner. The Archfit App turns that question into a request, an owner answer with a passkey, and a reviewed policy change.
On GitHub the App is named **Archfit Review**.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/hero-dark.svg">
    <img src="docs/assets/hero-light.svg" alt="Seven steps across four lanes: author, workflow, Archfit App, and owner. The author pushes a change to the pull request. The Archfit Action runs the engine and uploads the result. The App publishes archfit/gate and one comment: fail. The author comments /archfit request with the reason. An owner answers in the App with a passkey. The App merges the policy pull request on archfit/policy. The workflow runs again under the new policy, and the check gives pass. A passkey binds each answer to the change that the page shows. A GitHub review never approves a policy change." width="900">
  </picture>
</p>

> **Status:** beta. The hosted App needs an admitted account. The CLI and the Action work without one. See [Who the App serves](docs/user-guide.md#who-the-app-serves).

**[Set up the App](docs/user-guide.md#install-and-set-up)** · [Answer a request](docs/user-guide.md#answer-a-request) · [Read a check](docs/user-guide.md#pull-request-and-comment) · [All documentation](docs/README.md)

## The problem: a policy that anybody can change

A boundary check is only as strong as its policy. If a pull request can edit `.archfit.yaml` and pass its own check, the boundaries mean nothing.
If owners decide in chat, nobody can find the decision a month later.

## What the App adds

| Without the App: the CLI or the Action alone      | With the App                                                                                                           |
| ------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------- |
| The job fails on each status except `pass`.       | The `archfit/gate` check is advisory or required, and a comment says the next step.                                    |
| An author asks an owner outside the tool.         | `/archfit request <why>` on the pull request opens a request, and the check is `waiting`.                              |
| An owner edits `.archfit.yaml` in a pull request. | An owner answers in the App. The App writes the change to the `archfit/policy` pull request and merges it.             |
| A policy edit passes its own check.               | The policy comes from the default branch. A change outside the flow makes checks `unknown` until an owner confirms it. |
| Nobody records who decided.                       | Each answer names the owner and the passkey, on the request issue and in the policy pull request.                      |

## How it works

1. The Archfit Action runs the engine in your GitHub Actions workflow and uploads the result.
2. The App checks the upload against GitHub: the run, the workflow file, the engine release, and the policy on the default branch.
3. The App publishes `archfit/gate` and one comment on the pull request.
4. An owner answers each request in the App with a passkey. The App merges the policy change and checks the pull request again.

A passkey binds the owner's answer to the exact change that the page shows. A GitHub review never approves a policy change.

## Get started

1. [Request beta access](docs/user-guide.md#who-the-app-serves) for the account that owns the repository.
2. Install [Archfit Review](https://github.com/apps/archfit-review/installations/new) on the repository.
3. Run `archfit setup --publish`, and merge the setup pull request. See the [Engine user guide](https://github.com/coupling-dev/archfit/blob/main/docs/user-guide.md#check-pull-requests-on-github).
4. [Register a passkey](docs/user-guide.md#register-a-passkey), and approve the first policy.

Then the App checks each pull request. To block a merge on a failing check, [make the check required](docs/user-guide.md#configure-the-ruleset).

## What the App does not do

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
