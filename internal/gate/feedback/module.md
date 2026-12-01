# Gate feedback

**Path**: internal/gate/feedback/
**Parent**: [gate](../module.md)

## Contract

`New4` provides `Publisher4.Publish4` and `Withdraw4`. A `Publication4` writes archfit/gate on
its head and one pull request comment, using the engine result's status and records. It writes no
archfit/state check. Pass is success; fail is failure (neutral only in advisory mode); waiting is
in_progress; unknown or an unrecognized status is action_required, except where `Publication4.NeutralUnknown` is set
(the App sets it for a verified report with no verdict yet under an advisory policy, and for the unguarded setup pull
request), which makes it neutral with the same records. An advisory check titles a pass or fail `<status>, advisory`
and ends its summary with `Advisory: this check does not block the merge.`; a fail adds how to make it required.

The composed publisher's `OwnerCheck` callback resolves an exact owner approval (`gate/approvals`) inside the same lease.
When present, its owner-approved success, title, summary and `approval:<id>` external ID replace only the
check output, not the engine result. The PR comment and publication receipt retain run diagnostics, including
blocked reruns. A lookup error prevents publication. `WriteOwnerCheck` uses that head lease for the initial
recorded approval too, so uploads and owner actions cannot write over each other out of order.

`Publication4.OwnerPage` names the App page that resolves a pending owner step. When set (and the head has no
owner approval), the check title says who the check waits for, the check summary and the comment start with
`**Next:** [action](url) (role, passkey)` (`NextLine`), the summary adds a short table, and the check's
`details_url` is that page; otherwise it is the pull page. Status markers (pass, fail, waiting, unknown) head the
title and the comment heading. None of this changes a status or a conclusion.

On a pull request, the check's `output.text` is one hidden line, `<!-- archfit-story v1 {json} -->` (task 8.22), which
`archfit status` reads: the six steps of the story (`change`, `check`, `ask`, `answer`, `policy`, `recheck`, each
`done`, `current`, `failed`, `later` or `not-needed`), the request, the person it waits for (`waiting_for`) and the
`next` text. The view decides the steps; `StoryReader` (the gate's) adds the request's state, the App's policy pull
request that carries the answer (and whether it waits for an owner: its last answer did not ask to merge now), and the
policy's first owner who is a person: a login GitHub reports as a `User` (`GET /users/{login}`), never a team, an
organization or a placeholder. A failed read leaves those out and the check is written anyway. The encoded line stays
under 1 KiB: `next` is shortened, rune by rune, until the line after JSON escaping fits, and that escaping keeps `-->`
out of it. A push or merge group check has no story line, and neither has an owner-approved head, whose check is the
owner's verdict.

After an answer, the `next` text and the comment promise only what the App does. A required GitHub review of the policy
pull request is a person's step; the App tries the merge again at the latest in its next hourly sweep. A pull request
that waits for an owner is not merged by the App. A re-check that does not come (a fork) needs a branch update.

Every publication holds the installation/head Store lease. `Current` rechecks live authority
inside that lease; false returns `ErrStaleInputs` without writing. `Withdraw4` accepts only unknown
and can take the live check receipt when the caller lacks a matching pull record.
Uncertain writes keep the lease until expiry; a known-unwritten call releases it. Work deadlines
end before lease expiry and releases cannot delete another holder's lease.

An engine-derived check's external ID is `v2:<run>:<attempt>:<digest>`. Historical v1 external IDs and comment head markers
are read only to prevent overwriting newer existing publications; this is not an envelope v1 upload path or an Archfit 3 renderer.
`Receipt` retains only run and attempt for ordering and re-checks.
Annotations are batched; newer runs and comments belonging to another current head are not overwritten.
Producer text is bounded and made inert for Markdown/annotations.

The shared result model also supplies `BuildPage(result.Result) Page`: status, status line, the unknown note,
ordered `Record` values, author and owner lines. The comment renders those same page records.
Each record retains its next step; `ShowNext` is false when the author line already names it.
The author line names at most ten requests. Later requests keep their next-step lines.
A fix step with a note or an additional option remains visible in both forms.
`Request` binds an error's wait step to its issue number, including an expired exception.
Records omit upload-only metadata. Page strings remain untrusted text, not HTML.
The builder renders the App's judged result; it does not verify evidence or grant authority.
External callers use the gate facade's `BuildPullView`, never this child package.

Archfit 3 report rendering, comparability reasons, baseline/labels receipts, waiver warnings,
repair issues and legacy publisher methods are removed.

## Checks

`view_test.go` uses one fixture set for comment, check title, summary, annotations and page JSON
in `testdata/golden_result/`, with wording checks on every form. It covers design 8.1 and the three
12.5 comments byte for byte. The non-uploadable `can` example contributes its text record to a
fail fixture. `page_test.go` and `page_bounds_test.go` check request binding, next-step display,
text bounds and isolation from the source result. `publish_result_test.go` and
`withdraw_result_test.go` cover status mapping, ordering, batching and authority races.
`lease_test.go` exercises the retained lease failures, cancellation, takeover and release behavior through v4.

## Publication receipts

For a pull request, publication invalidates its old receipt with a pending marker inside the head lease.
A confirmed receipt is written only after both GitHub writes succeed and neither was skipped. It contains
only an App-generated result; successful engine results clear the marker and remain in the artifact. A
receipt failure is logged, leaving the marker pending rather than retrying GitHub. Run/attempt ordering and
a pending token prevent older or superseded writers from confirming another publication. Oversize result
bodies are omitted, not truncated. Upload also stages a pending marker atomically with the pull record,
so lease acquisition failure cannot expose a result that was not published.

An upload deliberately excluded from publication (such as the App's policy proposal or an unsupported
event) records an `unpublished` marker instead of a pending marker; its engine result never becomes a verdict.

An upload's pending marker has a token made before the atomic pull-record swap. Its publisher must claim that
exact token; a queued writer cannot replace another upload staged for the same run and attempt. An ordinary
request publication cannot claim an upload-staged marker; an authoritative App-generated withdrawal can
supersede it so an abandoned upload cannot preserve an old success. When the shared-head check or pull comment is intentionally
skipped because a newer publication exists, feedback records a superseded marker, not a perpetual pending state.

Pending request publications retain source `request` and their payload digest. A matching request retry may
resume that pending write after its authority check; it cannot resume a withdrawal or an upload-staged marker.

A withdrawal without a matching pull record adopts a newer pending marker's identity and exact token under
the lease. This lets it withdraw an old success after a force-push back without claiming a concurrently
replaced upload. Upload staging carries a fixed-clock timestamp for the sweep's bounded abandoned-write recovery.
