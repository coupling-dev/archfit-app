# Changelog

The engine, the Action, and the App share one version number.

## Unreleased

- The operator can see who installed, who is stuck and who went quiet: a refused upload now logs its installation, `archfit new installation` emails on a new installation, and `scripts/ops/beta-activity.sh` prints the weekly beta check (pull request 312).
- The owner review page and the workflow approval now read the policy at the merge base with the current target branch. Before, a branch that was behind could show target changes as its own (pull request 309).
- The infrastructure no longer manages an Anthropic key. The data stack needs one `tofu state rm` before the next apply (pull request 306).
- The operator guide no longer sends operators to the `archfit/state` check (pull request 308).
- The documentation was rewritten for each reader, with new figures and a short architecture page (pull requests 301 to 305).
- The pages say "beta" and name archfit@coupling.dev for the first-passkey token (pull request 300).
- The web dependencies are updated, and map labels keep their visible text (pull request 295).
- The documentation now has one owner page for the GitHub sequence, `docs/user-guide.md#install-and-set-up`, with a "Before you start" checklist. It states that the first passkey needs an email to the operator, and that its admin must also be an owner.
- The Home page, the Waiting page, and the version 2 policy message give the commands that work: `archfit setup`, then `archfit setup --publish`. The screenshots in `docs/images` are no longer committed.

## v0.10.5

- The App accepts engine `v0.10.5` and the matching Action commit (pull request 299).
