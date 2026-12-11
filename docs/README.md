# Archfit App documentation

**Architecture drift, caught at the pull request.**
The Archfit App records owner decisions about the policy and publishes the `archfit/gate` check.

Start with the path for your role. Each page owns its facts, and the other pages link to it.

## Use the App

| Page                                                               | Read it to                                                                               |
| ------------------------------------------------------------------ | ---------------------------------------------------------------------------------------- |
| [Install and set up](user-guide.md#install-and-set-up)             | Get beta access, install the App, approve the first policy, and make the check required. |
| [Register a passkey](user-guide.md#register-a-passkey)             | Get the operator token for your first passkey, and manage your passkeys.                 |
| [Answer a request](user-guide.md#answer-a-request)                 | Review a request, choose an answer, and follow the policy pull request.                  |
| [Pull request and comment](user-guide.md#pull-request-and-comment) | Read the `archfit/gate` check and the comment, and ask an owner.                         |
| [Owner actions](user-guide.md#owner-actions)                       | Confirm or revert a policy that changed outside the App, and approve a workflow change.  |
| [Troubleshooting](user-guide.md#troubleshooting)                   | Find a missing result, recover a setup check, or unblock a policy pull request.          |
| [Privacy notice](privacy.md)                                       | See what the App stores, where, and for how long, and how to delete it.                  |

The [Engine user guide](https://github.com/coupling-dev/archfit/blob/main/docs/user-guide.md) owns the CLI, the policy file, and the statuses.
The [Action workflow reference](https://github.com/coupling-dev/archfit-action/blob/main/docs/workflow.md#inputs) owns the workflow inputs.

## Operate the App

| Page                                 | Read it to                                                                                             |
| ------------------------------------ | ------------------------------------------------------------------------------------------------------ |
| [Operator guide](operator-guide.md)  | Admit accounts, confirm a first passkey, release, roll back, watch alerts, and respond to an incident. |
| [Infrastructure](../infra/README.md) | Plan and apply the OpenTofu stacks, and do the first deployment.                                       |
| [Configuration](configuration.md)    | Look up the roles, the environment variables, and the settings of a worker call.                       |

## Change the App

| Page                                      | Read it to                                                                           |
| ----------------------------------------- | ------------------------------------------------------------------------------------ |
| [Architecture](architecture.md)           | Learn the components, the flows, the trust rules, the state, and the security model. |
| [Development](development.md)             | Build, run, and test the App locally. Capture the UI states. Check the docs.         |
| [Module contracts](../internal/module.md) | Read the contract of each package under `internal/`.                                 |
| [Changelog](../CHANGELOG.md)              | See what changed in each release.                                                    |
| [Contributor instructions](../AGENTS.md)  | Follow the repository rules for changes.                                             |
