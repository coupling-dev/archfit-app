# Gate

**Path**: internal/gate/
**Submodules**: approvals, drift, expiry, feedback, ingest, inputs, markdown, proposals, records, requests, sweep

## Purpose

The facade owns the Archfit 4 fail-closed merge gate, change control and reconciliation.
It never imports control, app or an LLM. Provenance authenticates the sender; result contents remain claims.

## Entry points

- `UploadHandler` serves POST /v1/reports through envelope 2 only. Authentication/binding is in ingest;
  upload_result.go compares the policy digest, immutable protected target, workflow, engine identity and
  recorded approval authority before publishing a result. Invalid/unverifiable evidence becomes unknown.
  After a pull-request upload publishes, it files the request line held for that pull request (requests'
  `Release`); a failure there is logged and never changes the upload's answer.
- `HandleEvent` handles request comments/issues, closed pull requests and policy/workflow pushes.
  An opened/synchronized pull into the default branch retires spent proposal-head authority.
  A completed check suite on the policy branch, or an approving GitHub review of the App's own policy pull request
  (`archfit/policy` of this repository into the default branch), only retries its merge (`proposals.Advance`). A review
  is never an Archfit approval. Both events are optional: the sweep and a default-branch push retry without them.
  Legacy pending/fork, merge-group protected-settings and source-graph webhook rules are removed.
- Request views, previews and answers use requests/proposals. Approval records and policy proposals are
  separate from GitHub reviews; a push alone approves nothing.
- Owner actions provide first policy/workflow approval and confirm/revert outside-flow changes.
  The facade's owner/setup ports serve the control plane without exposing gate children.
- `Sweep` runs only sweep_result.go, over admitted installations and valid-policy/recorded repositories.

## Pull-request page form

`pullview.go` republishes `PullView`, `PullRecord`, `PullNext` and `PullBalance`.
`BuildPullView(result.Result) PullView` renders the feedback model as the status line,
the note under an unknown heading, ordered records, author and owner lines. Each waiting error names its request number;
`ShowNext` controls the next step already covered by the author line.
Callers establish the result's authority before rendering; the builder performs no
artifact retrieval or evidence verification. Control imports this facade, not feedback.
`pullview_test.go` compares the facade's JSON with the shared feedback goldens.

## Reconciliation and safety

The hourly pass repairs proven policy transitions and consumed-proposal handoffs, warns/enforces approved
exception expiry, refreshes stale accepted policy results, marks missing uploads unknown after the timeout,
refreshes ten-day waiting checks and retires closed pull indexes. Ambiguous history approves nothing.
Unverifiable refresh artifacts become unknown; transient authority failures retry.
Publication leases recheck live head, target, approval, request coverage and record authority.
A force-pushed-back head without a matching record is withdrawn using its live check receipt.

Admissions and entitlement contracts are republished from inputs. Summary is republished from sweep.
Envelope v1, legacy protected-settings resolution, baseline/labels digests, comparability decisions,
waiver rules, report repair issues and v3 sweep configuration are removed.

## Contracts and checks

Child module.md files own their contracts; wire contracts never double as domain/storage records.
The upload4, requests, answers, approvals, owner, drift and sweep4 test suites cover retained behavior.
`../imports_test.go` checks dependency direction and removed packages.

## Home read façade

`home.go` publishes `HomeViews.Home(context.Context, api.Repo) (HomeState, error)` and
`NewHome(gh, store, admissions) HomeViews`. It checks admission before reading repository data, reads the
default-branch tip and policy at that immutable commit, and compares its digest with the recorded approval.
A recorded outside-flow change or an unmatched digest is exposed as outside-flow state, never verified policy.

`HomeState` carries the target policy, open requests and their records, the latest stored drift's rule/module
pairs, evidence completeness, drift and expiry issue numbers, touched deny-rule pairs, and workflow pull numbers.
It does not publish storage keys. Requests come from the v4 request index, not labels. Pull errors count only
for a currently open, same-repository pull into the default branch whose head matches its stored result.
Workflow changes are read from those same open pulls; a workflow already approved at that head is omitted.
Read failures are returned, not turned into a clean answer. Independent reads overlap under one bound of four reads per request, and the first failure in serial order is the one returned. The setup state still belongs to `SetupViews`
and `control/onboarding`; Home does not implement onboarding again.

A missing or invalid target policy with recorded outside-flow state is returned without a map, so the owner can revert it. Proposed policy files are read at pull head only for workflow-action eligibility.

## Advisory first

`upload4.decide` gives each upload one status. Under an advisory policy (no `gate`, or `gate: advisory`) on the default
branch's tip an upload needs no approval: `first_approval` is not added, so a pass is success and a fail is neutral. A
required policy keeps `first_approval` until the first approval, and advisory history is never an approval. The
decision's `NeutralUnknown` makes an `unknown` neutral only when the report is verified and has no verdict yet: the
engine's own unknown, `first_policy` or `policy_changed` (`waitingReasons`), under an advisory policy on the tip. Every
other reason, and every `unknown` of a required policy or of a default branch with no valid policy, stays
`action_required`. A pull request into a default branch with no valid policy, no approval and no protected state is the
unguarded setup pull request: its one record says "No verdict yet: the default branch has no valid policy.", its check is neutral and nothing is read from its head files (`AGENTS.md`, "Fail closed").

The sweep keeps the advisory verdict of a policy no owner approved: it compares a stored result with the digest of the
policy on the tip, and a neutral unknown it finds under a required policy is replaced and run again.
**Stated limits** (advisory results never block a merge, and an approval removes both): while no owner approved the
policy, the sweep does not withdraw an earlier verdict when the default branch's policy is removed or becomes invalid,
and it does not run a result again when a dated exception expires.

## Pull read façade

`NewPullViews` reads a pull record, live request index and check state for the authorized repository. A current
App-generated publication receipt takes precedence over the artifact; pending, omitted or corrupt receipts
never produce a verdict. Otherwise the run artifact is fetched with a bound and its exact bytes are checked
against the stored digest before decoding. Missing artifacts, digest mismatches and publication pending
states remain distinct. `BuildPullView` is the only result-to-page form; only coverable required-policy or already-waiting engine
results are covered from the live request index. Advisory failures stay fail; a coverable advisory fail (pull record
`advisory`) names its requests in each next step, as its comment does (requests' `Name`). The pull head must match the
stored record.

A missing-upload receipt remains readable before the first pull record exists. References to outside-flow
issues are plain text, not request links; only the shared model's explicit request numbers become links.

## Owner action views

`OwnerActions.OwnerView` reads the M2 action binding and the policy/workflow blobs at immutable refs.
  For a pull request the reads run in two concurrent rounds: the approved policy, the pull request and the default branch
  head first; then the base, head and workflow files at the pull request's commits. Errors and binding checks keep their
  original order, so the same failure is reported whichever read finished first.
  A workflow approval whose head policy differs from the policy at `base.sha` shows the policy change from the pull
  request's merge base, the base `Change.Base` binds, not from `base.sha`: GitHub's `base.sha` is the target's tip at
  the last synchronization, so a diff from it shows the target's later policy changes as the pull request's. The merge
  base comes from the same GitHub compare as the binding (`inputs.FullPullRead`). A failed read, a missing merge base,
  a head that moved, or a policy at the merge base that is not the bound base is an error, never a diff from another base.
  Limit: this is the merge base of `base.sha` and the head, so a head that already contains target commits newer than
  `base.sha` is not covered, and the binding has the same limit.
Its view digest covers repository identity, refs, exact file bytes and SHA-256s, and rendered text.
First approval uses an empty approved baseline; the entire policy is shown as additions.
A revert includes the exact result with open answers re-applied, and binds the App proposal and
every ordered approval input. `ActionDigest` remains the unchanged M2 binding.
`OwnerActions.OwnerReview` verifies that view and reuses the approval service's existing eligibility
check without redeeming a passkey or writing. It refuses first/workflow heads already approved;
workflow authority comes from the digest-checked approved policy, never from proposed owners.

## Request page view

`RequestView` reads the request and exposes declared volatility, layers outer-first and structured deny/exception dependencies from one target-policy snapshot. When an answered request has an approval pointer, the facade reads the recorded answer; older records without it provide no answer detail. The view includes the request issue link, which remains the source for the owner and passkey. An open request whose repository has no first approval sets `FirstApproval`: no answer can be written yet. An answered request carries its policy pull request and whether it merged; once merged, `Rechecks` gives each open waiting pull request's status under the approved policy, or `running`/`push` until a result lands.

The pull reader validates the pull record and publication marker together with a no-change multi-key CAS
before admitting an artifact; split reads cannot pair an unpublished result with a later cleared marker.
The sweep recovers an upload-staged marker only after both its grace period and the completed workflow's
grace period, publishing unknown while atomically claiming that marker's token. A force-push-back withdrawal
reconciles a newer pending identity with the live check under the head lease instead of preserving an old pass.

## Repository state for pages

`NewRepoStates(store, admissions)` supplies the read-only `RepoStates` façade. `RepoState(ctx, repo)` checks
admission, then reads only `v4/repo` for that installation and repository. It returns the page state, not storage
types. No approval takes precedence over outside-flow; otherwise a complete stored state supplies expired, drift
or clean. Missing or partial evidence returns unknown, never clean; storage errors remain errors.
