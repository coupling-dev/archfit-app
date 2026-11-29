# Archfit App

The [Archfit App](https://app.coupling.dev) publishes a check and a comment on a feature pull request. A policy owner reviews the code and answers requests.
The App carries approved changes in a policy pull request and attempts a recheck after merge.

## Repository owners

- To install the CLI and try a feature pull request, use [Try it on your pull request](https://github.com/coupling-dev/archfit/blob/main/docs/try-it-on-your-pull-request.md).
- For workflow inputs and uploads, use the [Archfit Action README](https://github.com/coupling-dev/archfit-action/blob/main/README.md).
- From a GitHub request issue, follow the [policy owner guide](docs/user-guide.md#answer-a-request).
- To enable beta access or require the check, see [App setup](docs/user-guide.md#install-and-set-up) and [ruleset settings](docs/user-guide.md#configure-the-ruleset).

## Developers

- [Architecture](docs/architecture.md) and [tech stack](docs/tech-stack.md).
- [Design documents](docs/README.md) and [accepted inputs](internal/module.md#accepted-inputs).
- [Operator guide](docs/operator-guide.md) for admission, permissions, passkeys, and rollback.

Enable the Git hooks once in each clone:

```sh
git config core.hooksPath scripts/git-hooks
```

Run the full local check before you push:

```sh
make all           # format, lint, test, build
make test          # race tests
make lint          # golangci-lint
make build         # .bin/reporter
make run           # start the service on the configured address
make deploy-check  # shellcheck, actionlint, and the release script tests (scripts/deploy)
```

Export the variables in [`.env.example`](.env.example) before `make run`. The App reads environment variables, not a
`.env` file. Each secret variable names a file with a `*_FILE` suffix. See the
[configuration table](docs/architecture.md#configuration).

Check a running local service:

```sh
curl -s localhost:8080/health
```

## Repositories

The three repositories have separate roles:

| Repository                                                         | Role                                               |
| ------------------------------------------------------------------ | -------------------------------------------------- |
| [`archfit`](https://github.com/coupling-dev/archfit)               | Engine, CLI, images, and report schemas            |
| [`archfit-action`](https://github.com/coupling-dev/archfit-action) | Runs the engine in CI and uploads the report       |
| `archfit-app`                                                      | Approved policy, report intake, gate, and feedback |
