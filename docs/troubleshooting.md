# Troubleshoot the App

Use the check and run for the current pull request commit. A result for an earlier commit does not apply.

| What you see | What to do |
| --- | --- |
| The App awaits admission | [Request access for the installation](user-guide.md#who-the-app-serves). A new workflow run does not grant admission. |
| An Actions job finished, but the App has no result | Open the job summary for the current commit. For a setup pull request, use [setup recovery](#recover-a-setup-result). |
| The setup check says to review the proposed files | [Review the setup pull request](user-guide.md#install-and-set-up). An initial setup can have no policy verdict. |
| The check is unknown or the upload cannot be verified | Read **Next**. See [check states](user-guide.md#pull-request-and-comment). Do not treat a missing verdict as a pass. |
| The owner page says the files moved | Reload the change. [Review the new diff](user-guide.md#owner-actions) before you confirm it. |
| The policy pull request cannot merge | Open the policy pull request. Review the required checks and reviews. See [how an answer takes effect](user-guide.md#answer-a-request). |
| A required check stays pending after uninstall | [Remove the check requirement](user-guide.md#remove-the-app-from-a-repository) from each applicable ruleset. |
| GitHub rebuilt a merge group | Use the [merge queue recovery guide](design/merge-queue.md#recovery). |

For operator actions such as installation admission and token revocation, use the [operator guide](operator-guide.md).

## Recover a setup result

If the workflow ran before you installed the App, a green job can have no App result.
With write access, open the Archfit run for the current commit.
Select **Re-run all jobs**.
If there is no run or GitHub no longer offers a rerun, push a new commit to the setup branch.
Read the App comment for that commit.
