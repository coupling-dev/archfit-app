# Archfit App documentation

Start with the path for your role. Each page owns its facts, and the other pages link to it.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/docs-map-dark.svg">
    <img src="assets/docs-map-light.svg" alt="Three readers each follow a path through the pages. An admin, owner, or author who uses the App reads Install and set up, Answer a request, and Troubleshooting in the user guide. An operator reads the operator guide, then the infrastructure runbook, then the configuration reference. A contributor reads the architecture, then development, then the module contracts. The engine user guide owns the CLI, the policy file, and the statuses. The Action README owns the workflow inputs." width="900">
  </picture>
</p>

## Use the App

| Page                                                               | Read it to                                                                               |
| ------------------------------------------------------------------ | ---------------------------------------------------------------------------------------- |
| [Install and set up](user-guide.md#install-and-set-up)             | Get beta access, install the App, approve the first policy, and make the check required. |
| [Register a passkey](user-guide.md#register-a-passkey)             | Get the operator token for your first passkey, and manage your passkeys.                 |
| [Answer a request](user-guide.md#answer-a-request)                 | Review a request, choose an answer, and follow the policy pull request.                  |
| [Pull request and comment](user-guide.md#pull-request-and-comment) | Read the `archfit/gate` check and the comment, and ask an owner.                         |
| [Owner actions](user-guide.md#owner-actions)                       | Confirm or revert a policy that changed outside the App, and approve a workflow change.  |
| [Troubleshooting](user-guide.md#troubleshooting)                   | Find a missing result, recover a setup check, or unblock a policy pull request.          |

The [Engine user guide](https://github.com/coupling-dev/archfit/blob/main/docs/user-guide.md) owns the CLI, the policy file, and the statuses.
The [Action workflow reference](https://github.com/coupling-dev/archfit-action#workflow) owns the workflow inputs.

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
| [Contributor instructions](../AGENTS.md)  | Follow the repository rules for changes.                                             |
