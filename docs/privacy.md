# Privacy notice

Archfit is run by coupling.dev. Contact: [archfit@coupling.dev](mailto:archfit@coupling.dev).

This notice covers the Archfit Review App and the beta application form.
The engine runs in your own repository and sends nothing to us.
The Action sends the result of its check to the App only when your workflow has an `endpoint`. A [standalone workflow](https://github.com/coupling-dev/archfit-action/blob/main/docs/workflow.md#standalone-check) has none.

## What the App receives

- **The result of a check.** The Action uploads it. It names the rules, the paths, and the modules of the findings, with numbers. It holds no source code.
- **GitHub webhooks.** They name your repositories, pull requests, commits, and the people who made them.
- **Files from your repository.** The App reads the policy file and the workflow file with the GitHub API.
- **Your sign-in.** You sign in with GitHub. The App receives your GitHub login, your user ID, and a sign-in token.

## What the App stores

The App keeps its data in Google Firestore in Belgium (`europe-west1`).

- **Your installation:** the installation ID, the account name, the repositories it covers, and whether an operator admitted it.
- **Your policy:** for each repository, the digest of the approved policy and the commit that brought it. The text of a policy change that the App proposes.
- **Your requests:** for each request about a finding, the rule, the path, the modules, the reason that its author wrote (at most 500 characters), the expiry date, and the pull requests that wait for it. The issue that the App opens on GitHub holds the same facts.
- **Your approvals:** who approved a change (GitHub login and ID), with which passkey, and when.
- **Your pull requests:** the head commit, the run ID, the digest of the result, the status of the check, and its reason codes.
- **Your passkeys:** the public key of each passkey, and when it was created and last used. The private key never leaves your device.
- **Your access dates:** when your access ends, if it ends, and the notice that the App shows about it.

The App does not store your source code. It does not store the uploaded result: it keeps the digest, the status, and the reason codes.
Your GitHub sign-in token lives only in an encrypted cookie in your browser, for at most 8 hours. The App does not keep it on the server.

## Cookies and scripts

The App sets two cookies, and both are for sign-in. `archfit_session` holds your sign-in for at most 8 hours. `archfit_oauth` protects the sign-in flow for 10 minutes. Both are encrypted.
The pages load no analytics and no third-party scripts.

## The queue and the logs

Each webhook waits in a Google Cloud Tasks queue until the worker handles it. The queue holds the whole webhook. It removes it when the worker answers. It retries a failed one for at most 2 hours, and then drops it.

Google Cloud Logging keeps request and check lines for 30 days. A line holds IDs (installation, repository, pull request, commit, and workflow run), the route, the result with its reason codes, and the time that the request took. It never holds source code, the content of a result, tokens, or user names.

## Who can see it

The operators of coupling.dev can see it. Google Cloud runs the App for us. GitHub already shows the check and the comment on your pull request. We do not sell data, and we do not share it for advertising. The App sends nothing to an AI provider.

## Delete your data

Uninstall the App. The App then deletes the stored data of your installation. The hourly sweep deletes it if the App missed the uninstall event.
Daily backups of the database are kept for 7 days, so the data leaves the backups within 7 more days. The logs expire after 30 days.

To delete earlier, or to see what we hold about you, email [archfit@coupling.dev](mailto:archfit@coupling.dev).

## The beta application form

The form is a Google Form. Google stores the answers in a Google Sheet that only the operators of the beta can open.
The form asks for your name, your work email, your GitHub account or organization, the main language and the kind of your repository, how much of the code coding agents write, and a few lines about why you applied.

We use the answers to decide on admission, to plan the setup call, and to reply to you. We do not share them.
We keep the application of an admitted team while it is in the beta and for 3 months after it leaves. We delete the application of a team that is not admitted after 3 months. You can ask us to delete yours at any time.

If you file a bug as a GitHub issue, the issue is public.

## Changes

We change this page in a pull request. The Git history shows each change.
