# Archfit App documentation

## Start

- [Try Archfit on a first GitHub pull request](https://github.com/coupling-dev/archfit/blob/main/docs/user-guide.md#check-pull-requests-on-github).
- [Install the App and request admission](user-guide.md#install-and-set-up).
- [Register a passkey](user-guide.md#register-a-passkey).

## Use the App

- [Answer a request](user-guide.md#answer-a-request) and [read the current check](user-guide.md#pull-request-and-comment).
- [Edit policy YAML](user-guide.md#edit-the-policy-yaml) or [review an owner action](user-guide.md#owner-actions).
- [Require the App check](user-guide.md#configure-the-ruleset) or [remove the App](user-guide.md#remove-the-app-from-a-repository).
- [Use the merge queue](design/merge-queue.md).

## Reference and recovery

- [Troubleshoot the App](troubleshooting.md). Find a missing result, recover an owner action, or find out why a merge cannot proceed.
- [Configure the GitHub Actions workflow](https://github.com/coupling-dev/archfit-action#workflow).
- [Read the release manifest](../internal/wire/manifest/manifest4.json). This source file lists the producers that this revision accepts. Open **About** in the App for the serving revision.

## Operate the App

- [Admit an installation, confirm a first passkey, and manage permissions](operator-guide.md).
- [Release, observe, and roll back the App](design/cloud/operations.md).
- [Manage production infrastructure](../infra/README.md) or [respond to a security incident](design/cloud/security.md#incident-response).

## Contribute

- [App architecture](architecture.md), [module contracts](../internal/module.md), and [cloud architecture](design/cloud/architecture.md).
- [Run the App locally](tech-stack.md#run-the-app-locally) and [inspect UI test states](ui-state-fixtures.md).
- [Contributor instructions](../AGENTS.md) and [historical material](archive/README.md).
