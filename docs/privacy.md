# Privacy notice

Archfit is run by coupling.dev. Contact: [archfit@coupling.dev](mailto:archfit@coupling.dev).

This notice covers the Archfit Review App and the beta application form. The engine and the Action run in your own repository. They send nothing to us unless you install the App.

## What the App stores

The App keeps its data in Google Firestore in Belgium (`europe-west1`).

- **Your installation:** the installation ID, the account name, the repositories it covers, and whether an operator admitted it.
- **Your repositories:** the digest of the policy, the approvals of policy changes with the GitHub login, the GitHub ID, and the time of the owner, and the check state of each pull request head: the status and the reason codes.
- **Your passkeys:** the public key of each passkey, and when it was created and last used. The private key never leaves your device.
- **Your plan dates:** the date of the first private repository, and the end of any grant.

The App does not store your source code or the reports that your Action uploads. It reads a report, checks it, and publishes the check and one comment on your pull request. Your GitHub sign-in token lives only in an encrypted cookie in your browser, for at most 8 hours.

## What the logs hold

Google Cloud Logging keeps request and check lines for 30 days. A line holds the installation ID, the repository ID, the pull request number, and the result. It never holds source code, report content, tokens, or user names.

The App's pages load no analytics and no third-party scripts. The App sets cookies only to sign you in.

## Who can see it

The operators of coupling.dev can see it. Google Cloud runs the App for us. GitHub already shows the check and the comment on your pull request. We do not sell data, and we do not share it for advertising.

## Delete your data

Uninstall the App. The App then deletes the stored data of your installation. The hourly sweep deletes it if the App missed the uninstall event. Daily backups of the database are kept for 7 days, so the data leaves the backups within 7 more days. The logs expire after 30 days.

To delete earlier, or to see what we hold about you, email [archfit@coupling.dev](mailto:archfit@coupling.dev).

## The beta application form

The form is a Google Form. Google stores the answers in a Google Sheet that only the operators can open. The form asks for your name, your work email, your GitHub account or organization, the main language and the kind of your repository, how much of the code coding agents write, and a few lines about why you applied.

We use the answers to decide on admission, to plan the setup call, and to reply to you. We do not share them. We keep the application of an admitted team while it is in the beta and for 3 months after it leaves. We delete the application of a team that is not admitted after 3 months. You can ask us to delete yours at any time.

A bug that you report becomes a public GitHub issue, without your name unless you ask for it.

## Changes

We change this page in a pull request. The Git history shows each change.
