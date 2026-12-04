# Archfit App

**Review and record architecture decisions on GitHub.**

A pull request can add a dependency that the repository policy does not allow.
The App shows which rule failed. A policy owner can allow the dependency, set an expiry date for an exception, or reject the request.

**[Answer a request](docs/user-guide.md#answer-a-request)** · [Install and configure the App](docs/user-guide.md#install-and-set-up) · [All documentation](docs/README.md)

## One answer, a separate policy pull request

[![Example policy diff and its predicted effect on two feature pull requests.](docs/images/readme-policy-decision.png)](docs/images/request-approve-1280.png)

This example comes from a UI test. It shows a proposed policy change, not a new check result.
The App puts an approved change in a separate policy pull request. After it merges, the App tries to check the feature pull request again.

## Try the App

Start with the [first pull request walkthrough](https://github.com/coupling-dev/archfit/blob/main/docs/user-guide.md#check-pull-requests-on-github).
The hosted App requires [admission](docs/user-guide.md#who-the-app-serves).
You can use the [CLI](https://github.com/coupling-dev/archfit) or the [standalone Action](https://github.com/coupling-dev/archfit-action#workflow) without the App.

[App architecture](docs/architecture.md) · [Operator guide](docs/operator-guide.md) · [License](LICENSE)
