# Development

This page is for contributors. It covers the toolchain, local runs, tests, the UI state fixtures, and the documentation checks.
The repository rules are in [`AGENTS.md`](../AGENTS.md). The [module contracts](../internal/module.md) define the behavior of each package.

## Toolchain

The rule is simple, reliable, and predictable code, with the standard library first.

- Go, at the version in `go.mod`. One package for each module folder under `internal/`.
- A static binary, built with `CGO_ENABLED=0`, in a distroless image that runs as a non-root user.
- The standard library first: `net/http` with `ServeMux` patterns, `log/slog` JSON lines on stdout, and the standard crypto for JWTs, JWKS, HMAC, AES-GCM cookies, and digests.
- `go:embed` holds the schemas, the locked manifest, the templates, and the web app.
- Format and lint: `gofmt -s`, `goimports -local github.com/coupling-dev/archfit-app`, and `golangci-lint` with its defaults.

### Dependencies

The App imports two third-party modules:

- `go.yaml.in/yaml/v3`: strict policy decoding, policy edits by node position, and Action call extraction.
- `github.com/go-webauthn/webauthn`: passkey registration and assertion, in `control/passkey` only.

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

- Plain `if` statements with `t.Errorf` or `t.Fatalf`. No assertion library.
- One module: `go test -race ./internal/<path>/...` and `golangci-lint run ./internal/<path>/`.
- GitHub and OIDC: `httptest` servers behind the real clients. Firestore: an `httptest` fake of the REST subset, and the emulator in CI.
- The clock is an injected `func() time.Time`. Tests do not sleep.
- The store is `store.NewMemory()`. Each driver runs `store/storetest`.
- Passkeys: a software authenticator and the W3C WebAuthn level 3 test vectors. Never a real key.
- Fuzz tests cover envelope 2 and the request line. Root tests check the allowed imports with `go list -deps`.

## Conventions

- Import a module by its full path, and only the packages that its contract lists under Integrations.
- Use sentinel errors with `errors.Is` and `errors.As`. Wrap errors with `%w`. Do not panic outside `main`.
- Put `context.Context` first in every I/O function. Give every outbound call a deadline.
- Pass dependencies to constructors. Do not use package state or `init` side effects.
- Keep wire types, domain types, and storage types separate.
- Read secrets from `*_FILE` variables. Never log a secret.
- Keep generated and vendored files in `testdata/`. The web build goes to `internal/control/ui/spa/` and is not committed.

## Web app

- Svelte 5 and TypeScript, built by Vite into `internal/control/ui/spa`, and embedded in the binary.
- One stylesheet with light and dark themes: `web/src/app.css`.
- The Home map is an HTML status matrix, with an optional SVG diagram laid out by ELK (`elkjs`, EPL-2.0) in a worker.
- The build writes the licence of each bundled npm package to `/licenses.txt`.
- Checks: `svelte-check`, ESLint, Vitest, a bundle budget, and a Playwright smoke test with axe under the production CSP.

Node builds and checks the web app only. Go builds and tests run without it: without a web build, the App embeds a notice page.
The versions are pinned in `web/package-lock.json`. The smoke test serves the build on `E2E_PORT`, or on a free port, so two worktrees can run checks at once.
The CSP allows no inline style, no inline script, no eval, no other origin, and no worker except a same-origin file (`worker-src 'self'`, for the map layout). The one exception is the per-response nonce in `style-src`, for the style element of CodeMirror.

### UI routes

The repository pages are under `/r/{owner}/{repo}`, and each reads its data from an authorized API, not from the shell. A page route does not prove that its API is available.
The [UI contract](../internal/control/ui/module.md#page-routes) lists each route and its API.

### UI state fixtures

The browser suite captures each UI state at 390×844 and 1280×900, from checked-in API fixtures. These are local contract fixtures, not screenshots of production.

```sh
npm --prefix web run build
npm --prefix web run docs:shots
```

The cases in [`state-fixtures.ts`](../web/e2e/state-fixtures.ts) reuse the API fixtures and test variants. They add no production facts or API fields.
Each case uses the production build and CSP, a fixed browser clock, axe checks in both themes, body-width checks, and text goldens.
The read-only helper aborts each method other than GET, HEAD, and OPTIONS before dispatch, and each case asserts that it wrote nothing. No passkey ceremony runs.

The [UI contract](../internal/control/ui/module.md#ui-state-fixtures) lists each captured state and what the browser checks.

The screenshots go to `web/tmp/shots/`, which Git ignores. They are capture output, not test input: the tests compare the text and JSON goldens in `web/e2e/goldens/`.
The light and dark colour goldens in [`token-colours.spec.ts`](../web/e2e/token-colours.spec.ts) cover the body, header, brand, primary action, flow cards, verdict colours, and footer.
To capture one fixture, give the spec and the test name, for example `npm --prefix web run docs:shots -- e2e/request.spec.ts -g 'request: decision approve at 390'`.

`docs/images/` holds only the images that a page embeds. The user guide shows `docs/images/readme-policy-decision.png`, a crop of `web/tmp/shots/request-approve-390.png` from that fixture. Crop it to the policy diff, the predicted results, and the passkey button.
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
