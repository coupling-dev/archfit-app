package gate

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"time"

	"github.com/coupling-dev/archfit-app/internal/gate/feedback"
	"github.com/coupling-dev/archfit-app/internal/gate/ingest"
	"github.com/coupling-dev/archfit-app/internal/gate/inputs"
	"github.com/coupling-dev/archfit-app/internal/gate/proposals"
	"github.com/coupling-dev/archfit-app/internal/gate/records"
	asks "github.com/coupling-dev/archfit-app/internal/gate/requests"
	"github.com/coupling-dev/archfit-app/internal/gate/weekly"
	"github.com/coupling-dev/archfit-app/internal/github/api"
	"github.com/coupling-dev/archfit-app/internal/store"
	"github.com/coupling-dev/archfit-app/internal/wire/envelope"
	"github.com/coupling-dev/archfit-app/internal/wire/manifest"
	"github.com/coupling-dev/archfit-app/internal/wire/policy3"
	"github.com/coupling-dev/archfit-app/internal/wire/result"
)

// weeklyWriteBudget bounds the optional write; leave the same amount for the upload response.
const weeklyWriteBudget = 100 * time.Millisecond

// policyPath is the policy file; the one on the default branch is the approved policy (design 9.1).
const policyPath = ".archfit.yaml"

// gateRequired is the policy's gate value that makes a fail block; absent or "advisory" shows a fail as neutral.
const gateRequired = "required"

// summaryUnknown is the engine's status line of an unknown result, used for the App's own records.
const summaryUnknown = "archfit: unknown, no verdict"

// The reason codes of the records the App adds to an envelope 2 upload. Each makes the status unknown. The first
// one is the reason of the upload's answer.
const (
	reasonEnvelopeMismatch = "envelope_mismatch"
	reasonUnsupportedEvent = "unsupported_event"
	reasonFork             = "fork"
	reasonResultInvalid    = "result_invalid"
	reasonUnknownEngine    = "unknown_engine"
	reasonFirstPolicy      = "first_policy"
	reasonFirstApproval    = "first_approval"    // a policy no owner approved yet: no change control yet
	reasonOutsideFlow      = "outside_flow"      // the policy on the default branch changed with no recorded approval
	reasonPolicyUnapproved = "policy_unapproved" // the tip's policy is not the approved one, and no judgement says why
	reasonTargetOffBranch  = "target_not_on_branch"
	reasonPolicyNotTarget  = "policy_not_target"
	reasonPolicyChanged    = "policy_changed"
	reasonWorkflowChanged  = "workflow_changed"
	reasonWorkflowBehind   = "workflow_behind" // the run read an older workflow than the branch has; the pull request did not change it
)

// The compare statuses that put target_sha on the default branch: the tip itself, or behind it.
const (
	compareIdentical = "identical"
	compareAhead     = "ahead"
)

var commitSHA = regexp.MustCompile(`^[0-9a-f]{40}$`)

// actionUse is one whole `uses:` line of the Action: its ref (group 3) and a version comment such as `# v0.9.0`, which
// Dependabot rewrites with the ref. Only these two parts are ignored when files are compared; the repository stays in
// the compared text, so a move to another repository is not a pin bump and needs an owner. A ref, a comment or a line
// end outside these narrow forms (any other character, a quote that does not close, a CR, NEL or U+2028) does not
// match, so its line stays in the comparison as written.
var actionUse = regexp.MustCompile(`(?m)^([ \t]*(?:-[ \t]+)?uses:[ \t]*(["']?)` + regexp.QuoteMeta(manifest.ActionRepository) + `@)` +
	`([0-9A-Za-z._/-]+)(["']?)(?:[ \t]+#[ \t]*[0-9A-Za-z._+-]*)?[ \t]*$`)

// upload4 is the envelope 2 path of POST /v1/reports: the trusted inputs, the status the App gives the result, the
// pull record of M2 D6, and the check and comment that show it (M2 task 15).
type upload4 struct {
	receiver  ingest.Receiver4
	repos     api.Repos
	commits   api.Commits
	store     store.Store
	publisher feedback.Publisher4
	// The manifest 4 approvals; tests replace them, because the shipped manifest approves nothing yet.
	engineApproved func(manifest.Identity) bool
	actionApproved func(commit string) bool
}

func newUpload4(rc ingest.Receiver4, repos api.Repos, commits api.Commits, s store.Store, p feedback.Publisher4) *upload4 {
	return &upload4{receiver: rc, repos: repos, commits: commits, store: s, publisher: p,
		engineApproved: manifest.EngineApproved, actionApproved: manifest.ActionApproved}
}

// decision4 is the status the App gives one envelope 2 upload: the result's own status, or unknown with the App's
// records when any rule failed.
type decision4 struct {
	Status   result.Status
	Reasons  []reason4 // in rule order
	Advisory bool      // the default branch's policy has no gate: required, so a fail does not block
	// NeutralUnknown shows an unknown as neutral: the report is verified and there is no verdict yet (the engine's own
	// unknown, or reasons that only wait for a policy), under an advisory policy on the tip or on the unguarded setup
	// pull request. An unverifiable upload, a required policy's unknown and one without a valid policy stay action_required.
	NeutralUnknown bool
	Tip            string // the default branch's head every rule read; the decision holds while it is the head
	NoPolicy       bool   // the default branch has no valid policy: it cannot be confirmed, only reverted
	// Setup is the setup pull request whose only reason is the expected first-policy wait. Any other reason (an unsupported
	// event, a mismatched envelope) keeps it false, so a result the App could not use never reads as ready to merge.
	Setup bool
	// Coverable is a fail of a pull request that the App accepted as it is: open requests decide whether it is
	// waiting (required mode) or names them (advisory mode, where it stays a fail). Covered are those requests;
	// Waiting is the result shown then.
	Coverable   bool
	StagedToken string
	StagedAt    time.Time
	Covered     []int
	Waiting     *result.Result
}

// reason4 is one record the App adds, with its stable code.
type reason4 struct {
	Code   string
	Record result.Unknown
}

// answer4 is the 200 body of an envelope 2 upload: "accepted", not "passed".
type answer4 struct {
	Status result.Status `json:"status"`
	Reason string        `json:"reason,omitempty"`
}

// serveReports accepts only envelope 2.
func (g *Gate) serveReports(w http.ResponseWriter, req *http.Request) {
	g.serveUpload4(w, req)
}

func (g *Gate) serveUpload4(w http.ResponseWriter, req *http.Request) {
	start := g.now()
	ctx, cancel := context.WithTimeout(req.Context(), uploadDeadline)
	defer cancel()

	u, err := g.v4.receiver.ReceiveV2(ctx, req)
	var d decision4
	if err == nil {
		d, err = g.v4.decide(ctx, u)
	}
	if err == nil {
		d, err = g.v4.cover(ctx, u, d)
	}
	publish := d.publishes()
	if err == nil && publish {
		// The App's policy pull request gets archfit/gate from the App alone (M2 D13).
		var own bool
		own, err = proposals.IsProposalPull(ctx, g.v4.store, u.Binding.Repo, u.Binding.PullRequest)
		publish = !own
	}
	if err == nil {
		d.StagedToken = rand.Text()
		d.StagedAt = g.now()
		err = g.v4.storePull(ctx, u, d, publish)
	}
	if err == nil && publish {
		err = g.v4.publish(ctx, u, d)
	}
	if err == nil {
		err = g.driftPushed(ctx, u, d)
	}
	if err == nil && publish && u.Binding.PullRequest != 0 {
		g.releaseHeld(ctx, u)
	}

	deadline, _ := ctx.Deadline()
	if err == nil && ctx.Err() == nil && time.Until(deadline) >= 2*weeklyWriteBudget && u.Binding.PullRequest != 0 && len(d.Reasons) == 0 && u.Result != nil {
		category := "checked"
		switch u.Result.Status {
		case result.StatusPass:
			category = "pass"
		case result.StatusFail:
			if slices.ContainsFunc(u.Result.Errors, asks.Asks) {
				category = "owner"
			}
		}
		b := u.Binding
		statsCtx, statsCancel := context.WithTimeout(ctx, weeklyWriteBudget)
		defer statsCancel()
		if statsErr := weekly.Record(statsCtx, g.v4.store, store.Tenant(b.Repo.InstallationID), b.Repo.FullName, b.PullRequest, b.RunID, b.RunAttempt, d.StagedAt, category); statsErr != nil {
			slog.WarnContext(ctx, "weekly summary unavailable", "error", statsErr)
		}
	}

	status, body := http.StatusOK, any(nil)
	var rejection *Rejection
	switch {
	case err == nil:
		a := answer4{Status: d.Status}
		if len(d.Reasons) > 0 {
			a.Reason = d.Reasons[0].Code
		}
		body = a
	case errors.As(err, &rejection):
		status, body = rejection.Status, refused{Error: rejection.Code}
		if rejection.Code == "installation_not_approved" {
			body = refused{Error: rejection.Code, Message: BetaAccessMessage}
		}
	case errors.Is(err, api.ErrRateLimited):
		status, body = http.StatusServiceUnavailable, refused{Error: codeRateLimited}
		w.Header().Set("Retry-After", strconv.Itoa(retryAfterSeconds))
	default:
		status, body = http.StatusServiceUnavailable, refused{Error: codeUnavailable}
	}
	logUpload4(ctx, u, d, installationID(u, err), status, g.now().Sub(start))

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	// The status is out; a client that went away is not worth a log line.
	_ = json.NewEncoder(w).Encode(body)
}

// decide applies the rules of design 9.1 and 9.2 to a bound upload. Every input is read from GitHub at the default
// branch's tip now, never taken from the envelope alone. An error is a failed read: nothing is decided.
func (v *upload4) decide(ctx context.Context, u ingest.Upload4) (decision4, error) {
	b, env := u.Binding, u.Envelope
	ref, branch := b.Repo.RepoRef, b.Repo.DefaultBranch
	var reasons []reason4
	add := func(code string, rec result.Unknown) { reasons = append(reasons, reason4{Code: code, Record: rec}) }

	for _, p := range u.Problems {
		code, rec := problemRecord(p, branch)
		add(code, rec)
	}
	if !v.engineApproved(manifest.Identity{EngineVersion: env.EngineVersion, ImageDigest: env.ImageDigest, Platform: env.Platform}) {
		add(reasonUnknownEngine, result.Unknown{Cause: "tool", What: "the engine image is not one the App lists",
			Next: result.Next{Kind: "fix", Text: "pin archfit-action to a commit the App lists"}})
	}

	tip, err := v.repos.BranchHead(ctx, ref, branch)
	if err != nil {
		return decision4{}, fmt.Errorf("gate: read the default branch head: %w", err)
	}
	tipPolicy, found, err := v.file(ctx, ref, tip, policyPath)
	if err != nil {
		return decision4{}, err
	}
	state, err := v.repoState(ctx, b.Repo)
	if err != nil {
		return decision4{}, err
	}
	approval, err := v.ownerApproval(ctx, b, state)
	if err != nil {
		return decision4{}, err
	}
	policy, err := policy3.Decode(tipPolicy)
	advisory := policy.Gate != gateRequired
	validTip := found && err == nil
	guarded := state.ApprovedDigest != "" || state.OutsideFlow != nil
	setup := false
	switch {
	case !validTip && !guarded:
		// No policy is in force: this pull request brings the first one, which an administrator approves (task 23).
		// Until then the App adjudicates nothing from the head and the check is neutral (AGENTS.md, "Fail closed").
		if approval == nil || approval.Kind != records.ProposalFirst || approval.ExpectedDigest != env.PolicyDigest {
			add(reasonFirstPolicy, firstPolicyRecord(branch, b.PullRequest))
			setup = b.PullRequest != 0
		}
	case !validTip:
		// Change control started, and the default branch has no valid policy: a change no approval made.
		checkState(state, b.Repo, advisory && validTip, add)
		if state.OutsideFlow == nil {
			add(reasonPolicyUnapproved, result.Unknown{Path: policyPath, Cause: "policy",
				What: "changed on " + branch + " and has no recorded approval yet",
				Why:  "only owners change the policy",
				Next: result.Next{Kind: "wait", Text: "the check runs again"}})
		}
	default:
		checkState(state, b.Repo, advisory, add)
		if err := v.checkPolicy(ctx, ref, branch, tip, tipPolicy, env, add); err != nil {
			return decision4{}, err
		}
		// The tip's policy is the approved one: a push no judgement has reached yet (late, or lost until the sweep of
		// task 22) gives no verdict either.
		if state.OutsideFlow == nil && state.ApprovedDigest != "" && policy3.Digest(tipPolicy) != state.ApprovedDigest {
			add(reasonPolicyUnapproved, result.Unknown{Path: policyPath, Cause: "policy",
				What: "changed on " + branch + " and has no recorded approval yet",
				Why:  "only owners change the policy",
				Next: result.Next{Kind: "wait", Text: "the check runs again"}})
		}
	}
	// The setup pull request reads nothing from its run: not even a failed read of its workflow may stop its check.
	if !setup {
		if err := v.checkWorkflow(ctx, ref, branch, tip, b, env.MergeBaseSHA, approval, add); err != nil {
			return decision4{}, err
		}
	}

	// The App does not adjudicate head files. Keep all upload problems: only the first-policy wait by itself is neutral.
	setupResult := setup && b.PullHeadRef == "archfit/setup" && !b.Fork && len(u.Problems) == 0 && u.Result != nil && len(reasons) == 1 && reasons[0].Code == reasonFirstPolicy
	neutral := (setup || validTip && advisory) && waitsOnly(reasons)
	if len(reasons) > 0 || u.Result == nil {
		return decision4{Status: result.StatusUnknown, Reasons: reasons, Advisory: advisory, NeutralUnknown: neutral, Tip: tip, NoPolicy: !validTip,
			Setup: setupResult}, nil
	}
	return decision4{Status: u.Result.Status, Advisory: advisory, NeutralUnknown: neutral, Tip: tip}, nil
}

// cover derives the status waiting (design 7.1, M2 task 16): a fail whose errors all ask an owner and are all in open
// requests is waiting, and the pull request joins those requests in the store. Only a pull request into the default
// branch is covered. In advisory mode the fail stays a fail, because waiting is in progress, which blocks a merge, and
// advisory mode never blocks: its next steps name the requests instead (gate/requests' Name).
func (v *upload4) cover(ctx context.Context, u ingest.Upload4, d decision4) (decision4, error) {
	b := u.Binding
	d.Coverable = b.PullRequest != 0 && len(d.Reasons) == 0 && u.Result != nil && d.Status == result.StatusFail
	if !d.Coverable {
		return d, nil
	}
	ids, shown, err := v.covered(ctx, u, d.Advisory)
	if err != nil || len(ids) == 0 {
		return d, err
	}
	if err := asks.Wait(ctx, v.store, b.Repo, b.PullRequest, ids); err != nil {
		return decision4{}, err
	}
	d.Covered, d.Waiting = ids, &shown
	if !d.Advisory {
		d.Status = result.StatusWaiting
	}
	return d, nil
}

// covered reads the requests that cover their key (gate/requests' OpenIndex) and derives the result's status from
// them: Cover in required mode, Name in advisory mode.
func (v *upload4) covered(ctx context.Context, u ingest.Upload4, advisory bool) ([]int, result.Result, error) {
	open, err := asks.OpenIndex(ctx, v.store, u.Binding.Repo)
	if err != nil {
		return nil, result.Result{}, err
	}
	cover := asks.Cover
	if advisory {
		cover = asks.Name
	}
	shown, ids := cover(*u.Result, open)
	return ids, shown, nil
}

// repoState reads the repository's record (M2 task 20); a repository with none has the zero record.
func (v *upload4) repoState(ctx context.Context, r api.Repo) (records.Repo, error) {
	var state records.Repo
	err := records.Load(ctx, v.store, store.Tenant(r.InstallationID), records.RepoKey(r.FullName), &state)
	if err != nil && !errors.Is(err, records.ErrNoRecord) {
		return records.Repo{}, fmt.Errorf("gate: read the repository record: %w", err)
	}
	return state, nil
}

// waitingReasons are the App's reasons of a verified report that cannot be judged yet: there is no policy yet, or the
// policy moved since the run. Every other reason says the upload cannot be verified or the policy cannot be trusted
// (the binding, the identity, the digest or the target, the workflow, the engine, a change outside the flow), and
// such a report is never neutral.
var waitingReasons = []string{reasonFirstPolicy, reasonPolicyChanged}

// waitsOnly reports whether every reason is one that only waits; no reason at all is the engine's own unknown.
func waitsOnly(reasons []reason4) bool {
	return !slices.ContainsFunc(reasons, func(r reason4) bool { return !slices.Contains(waitingReasons, r.Code) })
}

// firstPolicyRecord is the record of a default branch with no valid policy. The setup pull request says what to do;
// a push has no pull request to merge.
func firstPolicyRecord(branch string, pull int) result.Unknown {
	if pull != 0 {
		return result.Unknown{Path: policyPath, Cause: "policy",
			What: "No verdict yet: the default branch has no valid policy.",
			Next: result.Next{Kind: "wait", Text: "review Files changed on this pull request"}}
	}
	return result.Unknown{Path: policyPath, Cause: "policy",
		What: branch + " has no valid policy yet",
		Why:  "an administrator approves the first policy",
		Next: result.Next{Kind: "wait", Text: "an administrator approves the first policy in the App"}}
}

// checkState applies the repository's state: a policy no owner approved yet, or one changed outside the flow, gives no
// verdict. Change control starts with the first approval (task 23), and a policy changed outside the flow stays unknown
// until an owner confirms or reverts it. An advisory policy on the tip needs no first approval: its verdict is shown
// without one, and a required policy keeps the rule. This is the one place where advisory history is not an approval.
func checkState(state records.Repo, r api.Repo, advisory bool, add func(string, result.Unknown)) {
	switch {
	case state.OutsideFlow != nil:
		next := "an owner confirms or reverts it in the App"
		if state.OutsideFlow.Issue != 0 {
			next += ": #" + strconv.Itoa(state.OutsideFlow.Issue)
		}
		add(reasonOutsideFlow, result.Unknown{Path: policyPath, Cause: "policy",
			What: "changed on " + r.DefaultBranch + " with no recorded approval",
			Why:  "only owners change the policy",
			Next: result.Next{Kind: "wait", Text: next}})
	case state.ApprovedDigest == "" && !advisory:
		add(reasonFirstApproval, result.Unknown{Path: policyPath, Cause: "policy",
			What: "has no recorded approval on " + r.DefaultBranch,
			Why:  "an administrator approves the first policy",
			Next: result.Next{Kind: "wait", Text: "an administrator approves the policy in the App"}})
	}
}

// checkPolicy requires target_sha on the default branch and the policy digest of the run to be the digest at
// target_sha and at the tip.
func (v *upload4) checkPolicy(ctx context.Context, ref api.RepoRef, branch, tip string, tipPolicy []byte,
	env envelope.EnvelopeV2, add func(string, result.Unknown),
) error {
	target := tipPolicy
	if env.TargetSHA != tip {
		onBranch, err := v.onBranch(ctx, ref, env.TargetSHA, tip)
		if err != nil {
			return err
		}
		if !onBranch {
			add(reasonTargetOffBranch, result.Unknown{Cause: "base",
				What: "the run read the policy from a commit that is not on " + branch,
				Next: result.Next{Kind: "fix", Text: "run the Archfit check again"}})
			return nil
		}
		if target, _, err = v.file(ctx, ref, env.TargetSHA, policyPath); err != nil {
			return err
		}
	}
	switch {
	case target == nil || env.PolicyDigest != policy3.Digest(target):
		add(reasonPolicyNotTarget, result.Unknown{Path: policyPath, Cause: "policy",
			What: "the run did not use the policy on " + branch,
			Why:  "only owners change the policy",
			Next: result.Next{Kind: "restore", Text: "git checkout origin/" + branch + " -- " + policyPath}})
	case policy3.Digest(target) != policy3.Digest(tipPolicy):
		add(reasonPolicyChanged, result.Unknown{Path: policyPath, Cause: "policy",
			What: "changed on " + branch + " since this run",
			Next: result.Next{Kind: "wait", Text: "the check runs again"}})
	}
	return nil
}

// onBranch reports whether commit is tip or behind it. A commit GitHub does not know, or one it cannot compare, is
// not on the branch.
func (v *upload4) onBranch(ctx context.Context, ref api.RepoRef, commit, tip string) (bool, error) {
	c, err := v.commits.Compare(ctx, ref, commit, tip)
	switch {
	case api.Permanent(err):
		return false, nil
	case err != nil:
		return false, fmt.Errorf("gate: compare target with the default branch: %w", err)
	}
	return c.Status == compareIdentical || c.Status == compareAhead, nil
}

// checkWorkflow requires the workflow file the run executed to be the default branch's, or to differ only in the
// Action's ref, moved to commits manifest 4 lists, or to be the file an owner approved for this head (approval, M2 task
// 23). A pull request runs its own workflow file, so a changed one could upload a forged pass (design 9.2).
func (v *upload4) checkWorkflow(ctx context.Context, ref api.RepoRef, branch, tip string, b ingest.Binding4, mergeBase string, approval *records.Proposal,
	add func(string, result.Unknown),
) error {
	same := false
	// An empty ref would read the default branch: only a commit SHA names the file the run executed.
	runSHA := b.RunSHA
	if commitSHA.MatchString(runSHA) {
		run, runBlob, runFound, err := v.fileBlob(ctx, ref, runSHA, ingest.WorkflowPath)
		if err != nil {
			return err
		}
		target, tipBlob, tipFound, err := v.fileBlob(ctx, ref, tip, ingest.WorkflowPath)
		if err != nil {
			return err
		}
		// Equal blob ids prove equal files only when there are ids: an empty one proves nothing (M2 review M1).
		same = runFound && tipFound && (runBlob != "" && runBlob == tipBlob || v.refOnly(run, target)) ||
			runFound && approval != nil && approval.WorkflowDigest == records.FileDigest(run)
	}
	if !same {
		if v.workflowUntouched(ctx, ref, b.HeadSHA, mergeBase) {
			add(reasonWorkflowBehind, result.Unknown{Path: ingest.WorkflowPath, Cause: "tool",
				What: "differs from " + branch + ", which has changed it since this branch started",
				Why:  "a pull request runs its own workflow file",
				Next: result.Next{Kind: "fix", Text: "update the branch"}})
			return nil
		}
		add(reasonWorkflowChanged, result.Unknown{Path: ingest.WorkflowPath, Cause: "tool",
			What: "differs from " + branch,
			Why:  "a pull request runs its own workflow file",
			Next: result.Next{Kind: "fix", Text: "update the branch; if the pull request changes the workflow, an owner approves it in the App"}})
	}
	return nil
}

// workflowUntouched reports whether the pull request's head has the workflow file of its merge base: the branch did not
// change it, so it is behind the default branch and an owner has nothing to approve. It only picks the words of the
// feedback and never the status: a read that fails, an unknown input, or a merge base equal to the head (nothing to
// compare) says false, which keeps the owner path. The merge base is self-reported, so a forged one can only pick the
// other words.
func (v *upload4) workflowUntouched(ctx context.Context, ref api.RepoRef, head, mergeBase string) bool {
	if !commitSHA.MatchString(head) || !commitSHA.MatchString(mergeBase) || head == mergeBase {
		return false
	}
	_, headBlob, headFound, err := v.fileBlob(ctx, ref, head, ingest.WorkflowPath)
	if err != nil {
		return false
	}
	_, baseBlob, baseFound, err := v.fileBlob(ctx, ref, mergeBase, ingest.WorkflowPath)
	return err == nil && headFound && baseFound && headBlob != "" && headBlob == baseBlob
}

// refOnly reports whether run differs from target only in the Action's refs and their version comments, and every
// ref of run is a commit manifest 4 lists: a pin bump, which needs no owner.
func (v *upload4) refOnly(run, target []byte) bool {
	uses := actionUse.FindAllSubmatch(run, -1)
	if len(uses) == 0 {
		return false
	}
	for _, m := range uses {
		if !bytes.Equal(m[2], m[4]) || !v.actionApproved(string(m[3])) {
			return false
		}
	}
	strip := func(b []byte) []byte { return actionUse.ReplaceAll(b, []byte("${1}${4}")) }
	return bytes.Equal(strip(run), strip(target))
}

func (v *upload4) file(ctx context.Context, ref api.RepoRef, at, path string) ([]byte, bool, error) {
	content, _, found, err := v.fileBlob(ctx, ref, at, path)
	return content, found, err
}

// fileBlob reads path at a commit; a missing file is found == false, not an error.
func (v *upload4) fileBlob(ctx context.Context, ref api.RepoRef, at, path string) ([]byte, string, bool, error) {
	content, blob, err := v.repos.File(ctx, ref, at, path)
	switch {
	case errors.Is(err, api.ErrNotFound):
		return nil, "", false, nil
	case err != nil:
		return nil, "", false, fmt.Errorf("gate: read %s: %w", path, err)
	}
	return content, blob, true, nil
}

// ownerApproval is the open proposal of an owner's approval of the upload's pull request as it is (M2 task 23): a
// first or a workflow approval pinned to this head, or nil. A later push to the pull request needs a new one. A first
// approval counts only while the repository has no approved policy and is not outside the flow (state): once change
// control started, another onboarding pull request's approval admits nothing.
func (v *upload4) ownerApproval(ctx context.Context, b ingest.Binding4, state records.Repo) (*records.Proposal, error) {
	if b.PullRequest == 0 {
		return nil, nil
	}
	t, name := store.Tenant(b.Repo.InstallationID), b.Repo.FullName
	index := records.Index{Schema: records.SchemaProposalIndex}
	if err := records.Load(ctx, v.store, t, records.ProposalIndexKey(name), &index); err != nil && !errors.Is(err, records.ErrNoRecord) {
		return nil, fmt.Errorf("gate: read the proposal index: %w", err)
	}
	id, ok := index.Lookup(records.PullEntry(b.PullRequest))
	if !ok {
		return nil, nil
	}
	var p records.Proposal
	if err := records.Load(ctx, v.store, t, records.ProposalKey(name, id), &p); err != nil {
		return nil, fmt.Errorf("gate: read proposal %s: %w", id, err)
	}
	guarded := state.ApprovedDigest != "" || state.OutsideFlow != nil
	if p.State != records.StateOpen || p.Kind == "" || p.HeadSHA != b.HeadSHA || p.Kind == records.ProposalFirst && guarded {
		return nil, nil
	}
	return &p, nil
}

// problemRecord is the App's record of an ingest Problem.
func problemRecord(p ingest.Problem, branch string) (string, result.Unknown) {
	switch p {
	case ingest.ProblemUnsupportedEvent:
		return reasonUnsupportedEvent, result.Unknown{Cause: "base",
			What: "only pull requests into " + branch + ", pushes to it and its merge queue are checked",
			Next: result.Next{Kind: "fix", Text: "open the pull request against " + branch}}
	case ingest.ProblemFork:
		return reasonFork, result.Unknown{Cause: "tool", What: "a run from a fork is not trusted",
			Next: result.Next{Kind: "fix", Text: "push the branch to this repository"}}
	case ingest.ProblemReportInvalid:
		return reasonResultInvalid, result.Unknown{Cause: "tool", What: "the result cannot be read",
			Next: result.Next{Kind: "fix", Text: "pin archfit-action to a commit the App lists"}}
	}
	return reasonEnvelopeMismatch, result.Unknown{Cause: "tool", What: "the upload does not match the run GitHub reports",
		Next: result.Next{Kind: "fix", Text: "run the Archfit check again"}}
}

// storePull keeps the pull record of a pull request upload (M2 D6) with its index entry, in one swap. A record of a
// newer run or attempt stays: GitHub's run ids grow, so a late upload of an older head never replaces a newer one.
// The error keys are kept only for a result the App accepted as it is.
func (v *upload4) storePull(ctx context.Context, u ingest.Upload4, d decision4, publish bool) error {
	b := u.Binding
	if b.PullRequest == 0 {
		return nil
	}
	rec := records.Pull{HeadSHA: b.HeadSHA, RunID: b.RunID, RunAttempt: b.RunAttempt,
		PayloadDigest: u.Envelope.PayloadDigest, Status: string(d.Status), Coverable: d.Coverable,
		Advisory: d.Coverable && d.Advisory}
	if len(d.Reasons) == 1 && d.Reasons[0].Code == reasonPolicyChanged {
		rec.Reason = reasonPolicyChanged
	} else if d.Setup {
		rec.Reason = reasonFirstPolicy
	}
	if len(d.Reasons) == 0 && u.Result != nil {
		rec.PolicyDigest = u.Envelope.PolicyDigest
		rec.Date = u.Result.Date
		for _, e := range u.Result.Errors {
			key, err := asks.Key(e)
			if err != nil {
				key = ""
			}
			rec.Errors, rec.RequestKeys = append(rec.Errors, e.Key), append(rec.RequestKeys, key)
		}
	}
	name, entry := b.Repo.FullName, records.PullEntry(b.PullRequest)
	keys := []string{records.PullKey(name, b.PullRequest), records.PullIndexKey(name), records.PublicationKey(name, b.PullRequest, b.HeadSHA)}
	return store.Update(ctx, v.store, store.Tenant(b.Repo.InstallationID), keys, func(cur [][]byte) ([][]byte, error) {
		if cur[0] != nil {
			var old records.Pull
			if err := records.Decode(cur[0], &old); err != nil {
				return nil, err
			}
			if old.RunID > rec.RunID || old.RunID == rec.RunID && old.RunAttempt > rec.RunAttempt {
				return cur, nil
			}
			rec.Rechecks = old.Rechecks
		}
		if cur[2] != nil {
			var prior records.Publication
			if err := records.Decode(cur[2], &prior); err != nil {
				return nil, err
			}
			if prior.RunID > rec.RunID || prior.RunID == rec.RunID && prior.RunAttempt > rec.RunAttempt {
				return cur, nil
			}
		}
		index := records.Index{Schema: records.SchemaPullIndex}
		if cur[1] != nil {
			if err := records.Decode(cur[1], &index); err != nil {
				return nil, err
			}
		}
		index.Remove(entry)
		if err := index.Add(entry, b.HeadSHA); err != nil {
			return nil, err
		}
		pull, err := records.Encode(&rec)
		if err != nil {
			return nil, err
		}
		idx, err := records.Encode(&index)
		if err != nil {
			return nil, err
		}
		pending, err := records.Encode(&records.Publication{HeadSHA: b.HeadSHA, RunID: b.RunID, RunAttempt: b.RunAttempt, Pending: publish, Staged: publish, Unpublished: !publish, Source: "upload", Token: d.StagedToken, StagedAt: d.StagedAt, Digest: u.Envelope.PayloadDigest})
		if err != nil {
			return nil, err
		}
		return [][]byte{pull, idx, pending}, nil
	})

}

// publishes reports whether the upload writes the head's check and comment. Only an upload bound to the default
// branch does: an open pull request into it, a push to it, or its merge group. A pull request into another base, a
// push to another branch, or a run the App cannot tie to its pull request writes nothing, so the head keeps the check
// it has: none or a pending one, which blocks a merge, or the result of the newest judged run of the same commit. A
// run of another base has a higher run id than the pull request into the default branch on the same commit, and a
// re-run keeps the lower id: were it to write, that pull request could not get its own result back until a new push.
func (d decision4) publishes() bool {
	for _, r := range d.Reasons {
		if r.Code == reasonUnsupportedEvent || r.Code == reasonEnvelopeMismatch {
			return false
		}
	}
	return true
}

// shown is the result the check and the comment show: the App's own records when a rule failed, so nothing of a result
// the App did not accept is shown; else the engine's result with the status the App gave it.
func (d decision4) shown(r *result.Result) result.Result {
	if d.Waiting != nil {
		return *d.Waiting
	}
	if len(d.Reasons) > 0 || r == nil {
		s := result.Result{Status: result.StatusUnknown, Summary: summaryUnknown}
		for _, x := range d.Reasons {
			s.Unknown = append(s.Unknown, x.Record)
		}
		return s
	}
	s := *r
	s.Status = d.Status
	return s
}

// The owner pages (docs/user-guide.md, "Owner actions") that resolve a reason, by its action name.
const (
	labelConfirm  = "Confirm the policy"
	labelRevert   = "Revert the policy"
	labelWorkflow = "Review the workflow change"
	labelFirst    = feedback.LabelFirst
)

// ownerPage is the App page that resolves the first reason that waits for a person, or none. A reason that only
// waits for the check to run again, or asks the author to push, has no page.
func (d decision4) ownerPage(b ingest.Binding4) feedback.OwnerPage {
	pull := strconv.Itoa(b.PullRequest)
	for _, r := range d.Reasons {
		switch {
		case r.Code == reasonOutsideFlow && d.NoPolicy:
			return feedback.OwnerPage{Label: labelRevert, Path: "/owner/revert", Role: "owner"}
		case r.Code == reasonOutsideFlow:
			return feedback.OwnerPage{Label: labelConfirm, Path: "/owner/confirm", Role: "owner"}
		case r.Code == reasonWorkflowChanged && b.PullRequest > 0:
			return feedback.OwnerPage{Label: labelWorkflow, Path: "/owner/workflow?pull=" + pull, Role: "owner"}
		case r.Code == reasonFirstPolicy && b.PullRequest > 0:
			// The setup pull request waits for its merge, not for a person: its check is never a passkey wait.
			return feedback.OwnerPage{}
		case r.Code == reasonFirstPolicy, r.Code == reasonFirstApproval:
			return feedback.OwnerPage{Label: labelFirst, Path: "/owner/first", Role: "administrator"}
		}
	}
	return feedback.OwnerPage{}
}

// publish writes the check of the upload's head and, for a pull request, its comment. Inside the head's lease it reads
// the default branch's head again: when it moved, the decision may be stale, nothing is written and the upload answers
// 503, so the Action's retry decides from the new head. An upload of the same run decided earlier then never replaces
// one decided later. A coverable fail also reads the open requests again: a request line that opened or joined one
// since the decision makes it stale the same way, so a fail never lands after the waiting, or the named requests,
// that request set.
func (v *upload4) publish(ctx context.Context, u ingest.Upload4, d decision4) error {
	b := u.Binding
	return v.publisher.Publish4(ctx, feedback.Publication4{
		Target: inputs.Target{Repo: b.Repo, PullRequest: b.PullRequest, HeadSHA: b.HeadSHA, BaseRef: b.Repo.DefaultBranch},
		Source: "upload", Generated: len(d.Reasons) > 0 || u.Result == nil, StagedToken: d.StagedToken,
		RunID:      b.RunID,
		RunAttempt: b.RunAttempt,
		Digest:     u.Envelope.PayloadDigest,
		Advisory:   d.Advisory, NeutralUnknown: d.NeutralUnknown, Setup: d.Setup, SetupBranch: b.PullHeadRef == "archfit/setup" && !b.Fork,
		Result:    d.shown(u.Result),
		OwnerPage: d.ownerPage(b),
		Current: func(ctx context.Context) (bool, error) {
			tip, err := v.repos.BranchHead(ctx, b.Repo.RepoRef, b.Repo.DefaultBranch)
			if err != nil {
				return false, fmt.Errorf("gate: read the default branch head: %w", err)
			}
			if tip != d.Tip || !d.Coverable {
				return tip == d.Tip, nil
			}
			ids, _, err := v.covered(ctx, u, d.Advisory)
			return slices.Equal(ids, d.Covered), err
		},
	})
}

// installationID is the installation an upload belongs to: the bound repository's, or for a refusal the one the
// rejection resolved. 0 means no installation is known, as when the App is not installed on the repository.
func installationID(u ingest.Upload4, err error) int64 {
	var rej *Rejection
	if errors.As(err, &rej) && rej.InstallationID != 0 {
		return rej.InstallationID
	}
	return u.Binding.Repo.InstallationID
}

func logUpload4(ctx context.Context, u ingest.Upload4, d decision4, installation int64, status int, elapsed time.Duration) {
	codes := make([]string, len(d.Reasons))
	for i, r := range d.Reasons {
		codes[i] = r.Code
	}
	b := u.Binding
	slog.Default().InfoContext(ctx, "gate upload",
		"envelope", 2, "installation_id", installation, "repository_id", b.Repo.ID,
		"pr", b.PullRequest, "head_sha", b.HeadSHA, "run_id", b.RunID, "run_attempt", b.RunAttempt,
		"digest", u.Envelope.PayloadDigest, "status", string(d.Status), "reasons", codes,
		"http_status", status, "duration_ms", elapsed.Milliseconds())
}
