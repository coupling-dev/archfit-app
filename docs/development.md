# Development

This page is for contributors. It covers the toolchain, local runs, tests, the UI state fixtures, and the documentation checks.
The repository rules are in [`AGENTS.md`](../AGENTS.md). The [module contracts](../internal/module.md) define the behavior of each package.

## Toolchain

The rule is simple, reliable, and predictable code, with the standard library first.

| Item            | Choice                                                                                                         |
| --------------- | -------------------------------------------------------------------------------------------------------------- |
| Language        | Go, at the version in `go.mod`. Module path `github.com/coupling-dev/archfit-app`.                             |
| Packages        | One Go package for each module folder under `internal/`.                                                       |
| Entry point     | `cmd/reporter` calls the logger, `app.Load`, and `app.Run`.                                                    |
| Build           | A static binary with `CGO_ENABLED=0`. The `Dockerfile` builds a distroless image that runs as a non-root user. |
| Format and lint | `gofmt -s`, `goimports -local github.com/coupling-dev/archfit-app`, and `golangci-lint` with its defaults.     |
| HTTP            | `net/http` with `ServeMux` patterns.                                                                           |
| Logging         | `log/slog`, JSON to stdout. Logs hold IDs, digests, outcomes, and timings.                                     |
| Crypto          | The standard library for RS256 JWTs, JWKS, HMAC-SHA256, AES-GCM cookies, and SHA-256 digests.                  |
| Embedded data   | `go:embed` holds the schemas, the locked manifest, the templates, and the web app.                             |
| Infrastructure  | OpenTofu 1.8 or later. See [`infra/`](../infra/README.md).                                                     |

### Dependencies

The App imports two third-party modules:

| Module                                    | Used in                         | Job                                                                                |
| ----------------------------------------- | ------------------------------- | ---------------------------------------------------------------------------------- |
| `go.yaml.in/yaml/v3` v3.0.x               | `wire/policy3`, `wire/workflow` | Strict policy decoding, policy edits by node position, and Action call extraction. |
| `github.com/go-webauthn/webauthn` v0.18.2 | `control/passkey` only          | WebAuthn registration and assertion for passkeys.                                  |

A hand-written WebAuthn, CBOR, and COSE verifier would be security code that the App owns forever, so the App uses go-webauthn.
Its own imports enter the build only through `control/passkey`, and `internal/imports_test.go` fails if any other package imports them.
The App has no GitHub SDK, JWT library, JSON Schema library, assertion library, or LLM SDK. The GitHub, OIDC, Firestore, and metadata-server clients use `net/http`.

## Run the App locally

Turn on the Git hooks once in each clone:

```sh
git config core.hooksPath scripts/git-hooks
```

| Command             | What it does                                                                                                 |
| ------------------- | ------------------------------------------------------------------------------------------------------------ |
| `make all`          | Names, format, lint, web and docs checks (when Node is installed), tests, and build. Run it before you push. |
| `make test`         | Race tests with coverage.                                                                                    |
| `make lint`         | `golangci-lint`.                                                                                             |
| `make build`        | Builds `.bin/reporter`.                                                                                      |
| `make run`          | Starts the App on the configured address.                                                                    |
| `make web`          | Builds the web app into `internal/control/ui/spa`. Run it before `make build` to embed the UI.               |
| `make web-check`    | Type checks, tests, builds, size-checks, and smoke-tests the web app.                                        |
| `make docs`         | Checks the documentation. See [Documentation](#documentation).                                               |
| `make deploy-check` | Runs `shellcheck`, `actionlint`, and the release script tests.                                               |
| `make names`        | Checks for old project names.                                                                                |

Export the variables of [`.env.example`](../.env.example) before `make run`. Each secret variable ends in `_FILE` and names a file. [Configuration](configuration.md) gives each variable.
Then check the service:

```sh
curl -s localhost:8080/health
```

Local runs use one process with every route (`ARCHFIT_ROLE=all`), the memory store, and inline webhook work.
To use the Firestore emulator, set `ARCHFIT_STORE=firestore` and `FIRESTORE_EMULATOR_HOST`. Local webhook tests need a separate development GitHub App and a tunnel. The production App never points at a tunnel.

## Tests

The tests use the standard `testing` package, with table-driven cases and `t.Run`.

| Area            | Choice                                                                                                  |
| --------------- | ------------------------------------------------------------------------------------------------------- |
| Assertions      | Plain `if` statements with `t.Errorf` or `t.Fatalf`. Small local helpers compare structs.               |
| One module      | `go test -race ./internal/<path>/...` and `golangci-lint run ./internal/<path>/`.                       |
| GitHub and OIDC | `net/http/httptest` servers behind the real clients. Consumers use hand-written role fakes.             |
| Clock           | An injected `func() time.Time`. Tests do not sleep.                                                     |
| Store           | `store.NewMemory()`. Failure cases use a failing wrapper. Each driver runs `store/storetest`.           |
| Firestore       | An `httptest` fake of the REST subset. CI also runs the driver and `gate/records` against the emulator. |
| Fixtures        | `internal/wire/testdata/` with `.expect.json` files.                                                    |
| Import rules    | Root tests run `go list -deps` against the allowed import matrix.                                       |
| Passkeys        | A software authenticator and the W3C WebAuthn level 3 test vectors. Never a real key.                   |
| Fuzzing         | `testing.F` covers envelope 2 and the request line.                                                     |

## Conventions

- Import a module by its full path, and only the packages that its contract lists under Integrations.
- Use sentinel errors with `errors.Is` and `errors.As`. Wrap errors with `%w`. Do not panic outside `main`.
- Put `context.Context` first in every I/O function. Give every outbound call a deadline.
- Pass dependencies to constructors. Do not use package state or `init` side effects.
- Keep wire types, domain types, and storage types separate.
- Read secrets from `*_FILE` variables. Never log a secret.
- Keep generated and vendored files in `testdata/`. The web build goes to `internal/control/ui/spa/` and is not committed.

## Web app

| Item      | Choice                                                                                                                               |
| --------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| Rendering | Svelte 5 and TypeScript, built by Vite into `internal/control/ui/spa` and embedded in the binary. An error page uses the same shell. |
| Styles    | One stylesheet with light and dark themes: `web/src/app.css`.                                                                        |
| Home map  | An HTML status matrix by default. An optional SVG diagram with ELK layout (`elkjs`, EPL-2.0) in a worker.                            |
| Licences  | The build writes the licence of each bundled npm package to `assets/licenses-<hash>.txt`, served as `/licenses.txt`.                 |
| Tests     | `svelte-check`, ESLint, Vitest, a bundle budget, and a Playwright smoke test with axe under the production CSP.                      |

Node builds and checks the web app only. Go builds and tests run without it: without a web build, the App embeds a notice page.
The versions are pinned in `web/package-lock.json`. The smoke test serves the build on `E2E_PORT`, or on a free port, so two worktrees can run checks at once.
The CSP allows no inline style, no inline script, no eval, no other origin, and no worker except a same-origin file (`worker-src 'self'`, for the map layout). The one exception is the per-response nonce in `style-src`, for the style element of CodeMirror.

### UI routes

The shell serves these routes. Repository pages need sign-in. Each page reads its data from an authorized API, not from the shell.
The repository prefix is `/r/{owner}/{repo}`, and its API prefix is `/api/repos/{owner}/{repo}`. `/repos` is an unknown page, not an alias.

| Page route                    | Data and actions                                                                                                                                              |
| ----------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `/`                           | The owner queue from `GET /api/owner-actions`, and the first-run state from `GET /api/repos`. Sign-in or admission state when needed.                         |
| `/repositories`               | The repository list from `GET /api/repos` and its settings probe.                                                                                             |
| `/admin`                      | Installation administration and first-passkey confirmations, for operators only.                                                                              |
| Prefix                        | Home reads `/home`. Before the first approval, the state is `advisory` when an advisory policy and the workflow are on the default branch, else `not_set_up`. |
| Prefix + `/policy`            | Reads `/policy`. `?edit=1` opens the YAML editor, which previews and submits through the `/policy/edit` endpoints.                                            |
| Prefix + `/requests/{number}` | Reads `/requests/{number}` and its previews. Owner answers use its answer endpoints.                                                                          |
| Prefix + `/pull/{number}`     | Reads `/pulls/{number}`. The page and the GitHub comment use the same feedback model.                                                                         |
| Prefix + `/passkeys`          | Reads and manages the passkeys of the user through the `/passkeys` endpoints.                                                                                 |
| Prefix + `/owner/{action}`    | Reads `/owner/{action}/view`, and submits the first-policy, workflow, confirm, or revert action.                                                              |

A page route does not prove that its API is available. A fresh upload, not a page load, gives a new result.
The [UI contract](../internal/control/ui/module.md) has the API details.

### UI state fixtures

The browser suite captures each UI state at 390×844 and 1280×900, from checked-in API fixtures. These are local contract fixtures, not screenshots of production.

```sh
npm --prefix web run build
npm --prefix web run docs:shots
```

The cases in [`state-fixtures.ts`](../web/e2e/state-fixtures.ts) reuse the API fixtures and test variants. They add no production facts or API fields.
Each case uses the production build and CSP, a fixed browser clock, axe checks in both themes, body-width checks, and text goldens.
The read-only helper aborts each method other than GET, HEAD, and OPTIONS before dispatch, and each case asserts that it wrote nothing. No passkey ceremony runs.

| State                | Source                                                                               | What the browser checks                                              |
| -------------------- | ------------------------------------------------------------------------------------ | -------------------------------------------------------------------- |
| Waiting installation | The `fixtures.ts` 403 with `waiting: octo`                                           | The account name, no repository tabs, no sign-in action.             |
| Empty list           | `internal/control/ui/testdata/repos/no-repositories.json`                            | The empty message, no invented repository.                           |
| Missing report       | `internal/control/ui/testdata/pull/no-result.json`                                   | A pull request with no result: not a pass, not a missing repository. |
| Expired session      | The session 401, also from the parallel pull read                                    | The sign-in link keeps the pull request URL. No repository tabs.     |
| Closed request       | `request/open.json` with `state: closed`                                             | A read-only request with no answer buttons.                          |
| Denied role          | `pull/unknown-workflow-viewer.json`                                                  | The owner role named, with no owner action link.                     |
| Unknown ruleset      | `home/not-set-up.json` with the `home.spec.ts` rule matrix                           | Unknown still needs an admin check. Progress stays at 2 of 4.        |
| Stale owner action   | The 409 `owner_not_due` sentence of `internal/control/ui/wording.go`                 | The action title, one reason, one **Open the repository** button.    |
| Long names           | `policy/pumba.json` with the long module and layer names of `policy-reading.spec.ts` | Module details wrap at both widths.                                  |

The screenshots go to `docs/images/<area>/<state>-<width>.png`. The light and dark colour goldens in [`token-colours.spec.ts`](../web/e2e/token-colours.spec.ts) cover the body, header, brand, primary action, flow cards, verdict colours, and footer.
To capture one fixture, give the spec and the test name, for example `npm --prefix web run docs:shots -- e2e/request.spec.ts -g 'request: decision approve at 390'`.

The user guide shows `docs/images/readme-policy-decision.png`, a crop of `docs/images/request-approve-390.png` from that fixture. Crop it to the policy diff, the predicted results, and the passkey button.
Look at the crop before you replace the image. Its position can change when the page layout changes.

## Documentation

Each page has one reader. The [user guide](user-guide.md) is for admins, owners, and authors, and the [operator guide](operator-guide.md) is for operators.
This page and the [architecture](architecture.md) are for contributors. [`infra/README.md`](../infra/README.md) is for the OpenTofu stacks.
Each fact has one owner page, and the other pages link to it. The engine repository owns the CLI, the policy file, and the statuses. Link to it rather than repeat it.

The figures in `docs/assets/` are generated SVG files, with a light and a dark variant. Their code is in [`scripts/docs/figures/`](../scripts/docs/figures/), on the vendored figure kit of the engine.

```sh
npm --prefix scripts/docs ci
npm --prefix scripts/docs run figures   # rebuild docs/assets after a figure change
make docs                               # links, anchors, Markdown style, figures, and alt texts
```

`make docs` fails in these cases:

- A link or an anchor is broken.
- A page has a Mermaid block.
- A committed figure differs from its code.
- An SVG file in `docs/assets/` has no figure code, or no page shows a figure.
- The `alt` text of a figure differs from the description of the figure.
- A page loses an anchor that the App or a sibling repository links to.

In CI, a pull request that changes only docs runs the Docs job, and skips the build and test jobs. A push to `main` that changes only docs runs no CI and no release.
The doc paths are `docs/`, `scripts/docs/`, each `README.md` and `module.md`, `AGENTS.md`, `CLAUDE.md`, and `.markdownlint.yaml`.

To embed a figure, copy this form, and use the figure's `desc` as the `alt` text:

<!-- prettier-ignore -->
```html
<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/NAME-dark.svg">
    <img src="assets/NAME-light.svg" alt="<the figure desc, exactly>" width="900">
  </picture>
</p>
```
