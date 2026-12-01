# Gate Requests

**Path**: internal/gate/requests/
**Parent**: internal/gate/ (Gate)
**Submodules**: none (leaf)

## Purpose

A worker asks an owner to change the policy with one line (design 10.3). This module turns that line into a request
issue, keeps the request, and derives the status `waiting` (design 7.1): a pull request whose errors are all covered
by open requests waits for the owners instead of failing. Without it the line is a comment nobody reads, and a worker
who asked still sees `fail`.

## Functional Responsibilities

- Take in a pull-request comment with a request line (`Service.Comment`):
  1. Parse it (`wire/request`); a comment without a request line is not a request. Only an open pull request into the
     default branch is judged; any other is ignored without a word.
     Only the App the workflow sends its results to answers. The App reads `.github/workflows/archfit.yaml` at the
     default branch's tip (trusted input, like the policy; a pull request cannot change it) and takes the Action
     step's `endpoint` input (`wire/workflow`). It answers when the endpoint is its base URL, byte for byte, as the
     upload's audience is. Another endpoint, an empty or missing one (the Action's default is check only: nothing is
     sent), no Action step or no workflow file: no reply, reaction `request_other_endpoint`, and an Info log with the
     workflow's endpoint and the App's URL. With two Apps on one repository only the one that gets the results
     answers. An endpoint that is an expression (`${{ … }}`) cannot be compared: the App answers and logs that.
  2. Authorize the author (M2 D21): the login that wrote the pull request, or a login with `write` or `admin`
     permission (`api.Collaborators`). Else one reply, `NoPermission`.
  3. Refuse a line that cannot be used (no reason, too long, a bad date) with its reply.
  4. Read the errors of the pull request's latest verified result (M2 D6): the pull record of its current head, the
     run's artifact `archfit-result`, whose SHA-256 must be the recorded payload digest. When the head has no result
     with a verdict yet (no record, a record of an older head, or `unknown`), the line is held (`hold`): it is kept at
     `records.HeldRequestKey` with the head, the author, the reason, the date and the App's date of the post, one
     per pull request (a later line replaces it: a later early line, or a line judged against the head's result, which
drops it), and one reply says it is filed when the check reports. A
     verdict whose artifact is gone or other bytes: one reply, ask again when the check has run.
  5. The errors that ask an owner are those whose next step is the `archfit request` command. None: one reply,
     `NothingToAsk` with the records of the other errors.
  6. Per request key, in record order: a deny rule of the default branch's policy that lists both modules answers it
     (design 6.3): the reply quotes its `instead`, no issue. A request in the index with the key (open, or answered and
     waiting for its proposal to merge): the pull request joins it.
     Else the App opens the issue (`wire/request`'s title and body, the pull request linked), labels it
     `archfit-request`, assigns the policy's owners, and stores the request with its index entry. One line opens at
     most `MaxNewPerComment` (10) requests; the reply says to ask again for the rest. When the store fails after the
     issue exists, the App reads the request back (`abandon`). If the store answers that there is none, the App closes
     the issue with a note that no request was stored. If the request is stored after all, the issue stays. If the store
     cannot answer, the issue stays open untouched. The App returns the store's error, and the retry opens one new
     issue. A failed close and a failed read are logged at error level with the repository and the issue. Not covered: a
     `CreateIssue` that GitHub completed but answered with an error, which leaves an issue with no known number.
  7. Derive the status again and publish it when open requests now cover every error: `waiting` in required mode
     (`Cover`); in advisory mode the check stays a neutral `fail` whose next steps name the requests (`Name`), and the
     recorded status stays `fail`. Then post one reply. The reply says the check shows `waiting` only in required
     mode.
  A pull request that joins is shown on the issue once: the body is rendered again and the issue gets one note until
  the request's `Listed` holds it. An upload joins in the store alone (`Wait`), so its pull request reaches the issue
  with its own request line, and a failed edit is done again on a retry.
- Take in an issue the CLI opened from a `can` answer (`Service.Filed`): parse it, require `write` or `admin`
  permission, take the key from the reported answer. A deny rule that answers it, or a request in the index with the
  key: one note and the issue is closed. Else the issue is the request, stored "as reported" (numbers unverified), labeled
  and assigned. Any other refusal: one reply, the issue stays.
- File a held line (`Release`, called by the gate after a pull-request upload publishes): when the pull request's
  current head is the held head and its pull record has a verdict (pass, fail or waiting), take the line in one swap
  (only the caller that deleted it files it) and judge it as a comment posted then: the same pull request, endpoint,
  permission and line checks and replies, with the App's date of the post. A pull request with a new head discards it
  with a reply, a pass discards it with a reply, a closed pull request discards it without one, and an `unknown` keeps
  it (also one that lands between the claim and the read). When filing fails the line is held again; a retried
  comment delivery judges the line against the result and drops the held copy, so it is not filed twice. `hold` releases once after it stores the line, so an upload that
  landed between the read and the hold does not leave it held.
- Derive `waiting` (`Cover`): a `fail` whose errors all ask an owner and whose keys are all in the request index is
  `waiting`; the status line names the requests (`archfit: waiting, request #431`) and each error's next step is
  `wait for an owner: #431`. Every other result stays as it is.
- Name the requests of an advisory fail (`Name`): the same coverage as `Cover`, but the status and status line stay
  `fail`; only each error's next step becomes `wait for an owner: #431`. It never returns `waiting`.
- On a verified upload the gate calls `OpenIndex`, `Cover` (required) or `Name` (advisory) and `Wait`: the pull request joins the requests that cover
  it, in the store only, so the upload stays within its deadline.
- Drop a closed pull request from the pull index and drop its held line (`PullClosed`).
- Show a request to its owner (`Service.View`, M2 task 17, design 10.4, 12.3, 19): the reason, the record with its
  balance, verified or "as reported", and from the policy at the default branch's tip the two modules (layer,
  volatility, subdomain, `depends_on`), whether the dependency is already allowed, and the earlier answers: the `deny`
  rules and the exceptions that name both modules, either way. Every answer in effect is a policy line; its request
  link comes with the `# request #N` line comment of task 19 (milestone 3 D8).
- Preview one answer to an open request (`Service.Preview`): the policy change as a unified diff of `Edit` against the
  tip's bytes, the tip's digest, whether the answer needs the passkey (`policy3.Loosens`), and the open pull requests
  (pull index) it touches: those waiting on the request, and, for approve and approve-until, those whose stored request
  keys it clears, with the count of errors it clears and leaves. An approve clears the request's key; an exception
  covers its rule and modules, so it also clears every other copy between the two modules and every other library of
  an `only` rule from the module. Approve-until needs a date after the App's date and at most 365 days ahead, the range
  of `--expires`; it takes the worker's date when the owner gives none and that date is still ahead. The diff carries
  the request comment the answer writes (`RequestComment`). The App runs no analysis.
- Map an answer to its policy edit, once (`ChangeOf`, `Edit`), for the preview and for the answer (task 19): approve on
  `graph` adds the dependency to `depends_on`; approve on any other rule adds an exception without a date;
  approve-until adds an exception with `expires` (`unowned`: from the path; an `only` rule: no `to`); reject adds a
  `deny` rule `request-<N>` with the owner's `instead`; a reject of a copy, of unowned code or of an `only` rule writes
  no line; declare-public and declare-model add the request's package to the `public` or `model` list of `to`
  (`policy3.AddSurface`). A comment, `RequestComment(431)` = `request #431`, ends the first line of the entry the edit
  writes: `Edit` passes it to the policy writer as its note (M2 task 19), which also turns a flow list into a block list.
- A surface request key includes its target package as well as its module edge; a missing package keeps the edge-only key. Old stored keys are unchanged. A different package or an edge-only coupling error does not join it.
- A surface request (engine 0.9.0; the surfaces design 6.9) is a coupling error past the declared surface of `to`. The
  request keeps that surface (`records.Surface`) from the first of its errors that has one, and from any verified
  result that joins it later; it never loses it (`mergeSurface`). The package it declares is only ever one a verified
  result names: a verified surface replaces one the CLI reported, a verified result without a surface drops the
  reported package, and two verified results naming different packages mark it contested: it never has a package again. Such a request is never approved as such: `ChangeOf` refuses approve
  and takes declare-public, declare-model (a model part needs a version 1 policy), approve-until and reject. A
  declaration needs the package past the surface: the verified result's `package` (`pastSurface`), or for a CLI issue
  the head `<pkg> is past the surface` of its `can` record. A request without one is refused a declaration (fail
  closed). The stored lists are bounded, and a package past the bound is dropped, not cut.

Not provided: the answers (task 19), the pages (task 24).

## Subdomain Classification

Core: the request is how a worker asks instead of copying code. Volatility: high during milestone 2.

## Encapsulated Knowledge

- Which errors ask (the next step's command), how errors group by request key, and in which order.
- When a request joins, when it opens an issue, when a deny rule answers it. A deny rule is matched by module name;
  **stated limit**: a rule written with path globs is not matched, and the request opens normally.
- The texts of the replies and notes. None repeats a worker's text outside a fence; owner text (`instead`) is in a
  `text` block, module and rule names are in code spans, so no `@name` or link in them notifies or links. Every
  comment goes through `inert`: line ends become LF and a line that would start with `/archfit request` starts with a
  space, so the App never reads its own comment as a request, whatever engine or owner text it quotes.
- The caps: a record at most 30,000 bytes (the issue body stays below GitHub's 65,536 characters and the stored
  request below 64 KiB), at most 10 assignees, at most 10 new requests per line.
- The artifact name `archfit-result` (M2 D6), which the Action uploads (archfit-action task 10).
- Advisory mode: `Cover` is applied only in required mode. `waiting` is `in_progress`, which blocks a merge, and an
  advisory policy never blocks; a request still opens, and `Name` shows it in the check.

## Public Contract

```go
const ArtifactName = "archfit-result"
const MaxNewPerComment = 10

type GitHub interface { /* File, BranchHead, Pull, Artifact, CreateComment, CreateIssue, UpdateIssueBody, CloseIssue,
    SetAssigneesAndLabels, CollaboratorPermission */ }
type Service struct{ /* unexported */ }
func New(gh GitHub, s store.Store, p feedback.Publisher4, appURL string) *Service

type Comment struct { Repo api.Repo; Pull int; Author, Body string; Today time.Time }
type Issue struct { Repo api.Repo; Number int; Author, Body string; Today time.Time }
func IsRequest(body string) bool
func (s *Service) Comment(ctx context.Context, c Comment) (reaction string, err error)
func (s *Service) Filed(ctx context.Context, i Issue) (reaction string, err error)

func Asks(e result.Error) bool
func Key(e result.Error) (string, error)
func Cover(r result.Result, open *records.Index) (shown result.Result, ids []int)
func Name(r result.Result, open *records.Index) (shown result.Result, ids []int) // advisory: stays fail
func (s *Service) Release(ctx context.Context, r api.Repo, pull int) (reaction string, err error)
func OpenIndex(ctx context.Context, s store.Store, r api.Repo) (*records.Index, error)
func Wait(ctx context.Context, s store.Store, r api.Repo, pull int, ids []int) error
func PullClosed(ctx context.Context, s store.Store, r api.Repo, pull int) error

type Answer struct { Kind policy3.Answer; Until, Instead string } // approve, approve-until, reject, declare-public, declare-model
type Change struct { Request int; Kind policy3.Answer; Rule, Path, From, To, Until, Instead, Glob string } // JSON, kept by an approval
type View struct { /* Number, State, Reason, Rule, Path, From, To, Expires, Record, Numbers, Policy, Layers (outer-first), Modules, Allowed, Earlier, Dependencies, Surface, PolicyVersion */ }
type Dependency struct { Kind, Rule, From, To, Expires string } // structured map lines
type Module struct { Name, Layer, Volatility, Subdomain string; DependsOn []string }
type Earlier struct { Kind /* EarlierDeny, EarlierException */, Rule, From, To, Why, Instead, Expires string }
type Preview struct { Answer Answer; Change Change; Diff, PolicyDigest string; Loosens bool; Pulls []PullEffect }
type PullEffect struct { Number int; Status string; Waits bool; Clears, Left int }
var ErrNoRequest, ErrClosedRequest, ErrAnswer, ErrNoPolicy, ErrByHand error
func (s *Service) View(ctx context.Context, r api.Repo, number int) (View, error)
func (s *Service) Preview(ctx context.Context, r api.Repo, number int, a Answer, today time.Time) (Preview, error)
func ChangeOf(number int, req records.Request, a Answer, today time.Time) (Change, error)
func Edit(file []byte, c Change, comment string) ([]byte, error)
func RequestComment(number int) string
func Diff(path string, old, edited []byte) string
```

Reactions: `none`, `request_ignored`, `request_other_endpoint`, `request_refused`, `request_asked`, `request_answered`, `request_filed`, `request_held`. An error
is a failed read or write: the gate returns it so the delivery is retried. A retry joins the requests already open
without a second note; a reply may be posted again.

## Integrations

- **gate** (parent): builds the `Service` with the gate's `Publisher4` and the App's base URL, so a waiting check takes the head's lease
  that uploads take; calls `Comment` on `PullCommented` with a request line, `Filed` on `IssueOpened`, `PullClosed`
  on `PullClosed`, and `OpenIndex`, `Cover` (required) or `Name` (advisory) and `Wait` from the envelope 2 upload
  (`upload_result.go`), then `Release` after the upload publishes a pull request's result.
- **gate/records**: the request, its index and the pull record. **gate/feedback**: `Publisher4`, `ErrStaleInputs`.
- **wire/request**: the grammar, the key, the issue, the rejections. **wire/result**: the result and its record.
  **wire/policy3**: owners, gate mode, deny rules. **wire/envelope**: the payload digest. **wire/workflow**: the
  workflow's Action endpoint. **wire/manifest**: the Action's repository.
- **github/api**: the roles of `GitHub`.

## Constraints and Invariants

- A request and its index entry change in one swap; a pull request joins with another. An open request is in the
  index under its key, once. So is an answered request whose approval joined a proposal, until that proposal is
  consumed (`gate/records` `Answer` and `Consume`, M2 task 20): its key still covers a failing pull request, which
  waits on it and joins its `Waiting` (the re-check after the consume reads it), and a new request line, or a CLI
  issue, for the key opens no second issue. A request that no longer covers its key takes no pull request.
- The App publishes `waiting` only from a result whose digest matches the pull record, and only while the pull record
  is still the one read: head, run, attempt, payload digest and status (`Publication4.Current`). A newer upload, or
  the same run decided again (say `unknown` after a policy changed), makes it stale and the newest record is read
  again.
  The upload path in turn re-reads the open requests inside the head's lease, so a `fail` decided before a request
  opened is stale and the Action's retry decides again.
- Assignment and labels are notifications, never authority: a failure there does not stop the request and is logged
  as `requests triage failed` with identifiers only.
- **Stated limit**: when storing a new request fails after its issue was opened, a retried delivery opens a second
  issue for the key.
- **Stated limit**: only an upload of the pull request releases a held line, and the sweep does not. A line whose
  filing fails (a failed read or write, or the upload's deadline) stays held until the next upload of that head (a
  re-run); a new head or the pull request's close discards it.

## Test Specification

- `TestWaitJoinsARequestWhileItCoversItsKey`: an answered request whose proposal is open takes the pull request; one
  answered without a proposal and one whose proposal was consumed take none.
- `TestNameKeepsTheFailAndNamesTheRequests`: a covered fail keeps its status and status line; partial or no coverage
  changes nothing.
- `TestCover`, `TestCoverMatchesTheWaitingGolden`, `TestRequestNames`: every status, partial coverage, a fix-the-code
  error whose key is open, two requests, the status line and record of `wire/result`'s `waiting.txt`.
- `TestNoCommentOfTheAppIsARequest` (owner and engine text with LF, CRLF and a bare CR before the command),
  `TestTheReplySaysWaitingOnlyWhenTheCheckCanWait`, `TestSameRecordComparesTheStatus`.
- `TestEveryTextUsesNoNotUsedWordAndIsNoRequest`, `TestOwnerAndWorkerTextCannotMentionOrLink`,
  `TestTheIssueBodyStaysUnderGitHubsLimit`, `TestDeniedMatchesModulesOnly`, `TestGroupsKeepRecordOrderAndSkipErrorsWithoutAKey`.
- In `internal/gate` (`requests_test.go`), over the fake GitHub and the memory Store: a line opens an issue and sets
  waiting; a second pull request joins; a deny rule already answers; each refusal (no permission, a deny-mode error, no
  result yet, no reason, a past date) gets one reply; an artifact that is not the uploaded bytes, one that is gone and
  a result of an older head are no verified result; waiting is not published over a record decided again; a failed
  triage is logged and the request still counts; a writer who did not write the pull request may ask; a comment
  without a line writes nothing; ten requests per line; a new push stays waiting and a new error fails; advisory
  never waits; an upload decided before a request is stale; a CLI issue as reported, then confirmed by a pull request;
  a CLI issue closed or refused; a closed pull request leaves the pull index.
- In `internal/gate` (`held_request_test.go`): an early line is held with one reply and filed when the fail of its head
  lands (waiting in required mode), once; a new head or a pass discards it with a reply; an older head's record and an
  `unknown` keep it until a fail of the head; two releases file it once; a closed pull request drops it; an advisory
  check names the filed request, stays a neutral fail, and keeps naming it after a new push.
- In `preview_test.go`, over a fake GitHub and the memory Store: a verified and an "as reported" request; a request with
  earlier answers, one already allowed, and none without a policy; the diff of approve, approve until the worker's date
  and another, and reject with `instead`; each refusal, including a date not ahead or too far and a worker's date now
  past; the pull requests an approve and a reject touch, and what an exception for a copy, an `only` rule and another
  rule clears; `Edit` for each answer of each rule; the comment on the written entry (LF, CRLF, no final newline);
  `Diff` cases. In `internal/gate`
  (`preview_test.go`): the view and the preview after a real request line and two uploads, and an installation not
  admitted.

A waiting republication rechecks the pull record and publication marker inside the feedback lease. An upload-staged,
superseded or App-generated publication for that run or a newer one prevents the old artifact from replacing
it; a request may still be filed, but the existing withdrawal stays authoritative until a new upload.

A pending request republication of the same head, run/attempt and payload is retryable. Its source is
`request`; upload-staged or generated-withdrawal markers are not treated as request retries.
