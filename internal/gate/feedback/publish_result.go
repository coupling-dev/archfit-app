package feedback

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strconv"
	"strings"

	"github.com/coupling-dev/archfit-app/internal/gate/records"
	"github.com/coupling-dev/archfit-app/internal/github/api"
	"github.com/coupling-dev/archfit-app/internal/store"
	"github.com/coupling-dev/archfit-app/internal/wire/result"
)

// The conclusions of archfit/gate for an Archfit 4 result (design 11.6).
const (
	conclusionSuccess        = "success"
	conclusionFailure        = "failure"
	conclusionNeutral        = "neutral"
	conclusionActionRequired = "action_required"
)

// receiptV2 starts the GitHub check's ordering receipt: "v2:<run_id>:<attempt>:<payload_digest>".
// Pending markers and App-generated result receipts are kept separately in the Store.
const receiptV2 = "v2"

// checkState is the check run status and conclusion of a status (design 11.6, appendix D.2): pass is a success; fail
// a failure, or neutral in advisory mode; waiting is in_progress, which shows as pending and blocks a merge; unknown is
// neutral only where neutralUnknown says so (an advisory policy, the setup pull request), else it, and any status the
// App does not know, asks for action, which also blocks.
func checkState(s result.Status, advisory, neutralUnknown bool) (status, conclusion string) {
	switch s {
	case result.StatusPass:
		return statusCompleted, conclusionSuccess
	case result.StatusFail:
		if advisory {
			return statusCompleted, conclusionNeutral
		}
		return statusCompleted, conclusionFailure
	case result.StatusWaiting:
		return statusInProgress, ""
	case result.StatusUnknown:
		if neutralUnknown {
			return statusCompleted, conclusionNeutral
		}
	}
	return statusCompleted, conclusionActionRequired
}

// advisoryLine is the line a check shows when its conclusion cannot block a merge: a pass or fail of an advisory
// policy, or an unknown that is neutral. A fail also says how to make the check required. A required policy shows none.
func (p Publication4) advisoryLine(appURL string) string {
	const line = "Advisory: this check does not block the merge."
	switch {
	case p.Result.Status == result.StatusFail && p.Advisory:
		if page := OwnerLink(appURL, p.Target.Repo.FullName, ""); page != "" {
			return line + " To make it required, open the setup page: " + page
		}
		return line
	case p.Result.Status == result.StatusPass && p.Advisory, p.Result.Status == result.StatusUnknown && p.NeutralUnknown:
		return line
	}
	return ""
}

func externalID4(p Publication4) string {
	return fmt.Sprintf("%s:%d:%d:%s", receiptV2, p.RunID, p.RunAttempt, p.Digest)
}

// newer4 reports whether a check run holds the publication of a newer run, or a newer attempt of the same run, than
// p, an Archfit 4 or a v1 one. A waiting run is in_progress and still counts: its external_id is its receipt.
func newer4(c api.CheckRun, p Publication4) bool {
	_, runID, attempt, ok := externalRun(c.ExternalID)
	return ok && newerRun(runID, attempt, Receipt{RunID: p.RunID, RunAttempt: p.RunAttempt})
}

// reusable4 reports whether an update in place leaves the run showing exactly run. GitHub appends the annotations of
// every request and never removes one: an update sends none, so the run must already hold run's (the same receipt and
// count; one receipt names one result, whose annotations are rendered deterministically) or neither has any. A
// completed run is never set back to in_progress: a waiting result gets a new run.
func reusable4(existing, run api.CheckRun) bool {
	if existing.Status == statusCompleted && run.Status != statusCompleted {
		return false
	}
	if existing.AnnotationCount == 0 && len(run.Annotations) == 0 {
		return true
	}
	return existing.ExternalID == run.ExternalID && existing.AnnotationCount == len(run.Annotations)
}

// Publish4 writes p inside the head's lease, unless p.Current says its status was decided from inputs that are no
// longer current.
func (s *serialized) Publish4(ctx context.Context, p Publication4) error {
	return s.hold(ctx, p.Target, func(ctx context.Context) error { return s.current4(ctx, p, false) })
}

// Withdraw4 resolves a missing record's publication identity from the live check under the same lease.
func (s *serialized) Withdraw4(ctx context.Context, p Publication4) error {
	if p.Result.Status != result.StatusUnknown {
		return errors.New("feedback: a withdrawal must be unknown")
	}
	return s.hold(ctx, p.Target, func(ctx context.Context) error { return s.current4(ctx, p, true) })
}

func (s *serialized) current4(ctx context.Context, p Publication4, withdraw bool) error {
	if p.Current != nil {
		ok, err := p.Current(ctx)
		if err != nil {
			return fmt.Errorf("feedback: read the inputs again: %w: %w", errUnwritten, err)
		}
		if !ok {
			return ErrStaleInputs
		}
	}
	if s.ownerCheck != nil && p.Target.PullRequest > 0 {
		check, err := s.ownerCheck(ctx, p.Target.Repo, p.Target.PullRequest, p.Target.HeadSHA)
		if err != nil {
			return fmt.Errorf("feedback: read owner approval: %w: %w", errUnwritten, err)
		}
		p.ownerCheck = check
	}
	if withdraw {
		existing, found, err := s.next.latestRun(ctx, p.Target.Repo.RepoRef, p.Target.HeadSHA, gateCheck)
		if err != nil {
			return err
		}
		if _, run, attempt, ok := externalRun(existing.ExternalID); found && ok {
			p.RunID, p.RunAttempt = run, attempt
			p.Digest = strings.SplitN(existing.ExternalID, ":", 4)[3]
		}
		var marker records.Publication
		err = records.Load(ctx, s.store, store.Tenant(p.Target.Repo.InstallationID), records.PublicationKey(p.Target.Repo.FullName, p.Target.PullRequest, p.Target.HeadSHA), &marker)
		if err != nil && !errors.Is(err, records.ErrNoRecord) {
			return err
		}
		if err == nil && marker.Pending && (marker.RunID > p.RunID || marker.RunID == p.RunID && marker.RunAttempt >= p.RunAttempt) {
			p.RunID, p.RunAttempt, p.StagedToken = marker.RunID, marker.RunAttempt, marker.Token
			if marker.Digest != "" {
				p.Digest = marker.Digest
			}
		}
	}
	if p.Target.PullRequest != 0 {
		p.token = rand.Text()
		newer, err := s.newerPublication(ctx, p)
		if err != nil {
			return fmt.Errorf("feedback: read publication: %w: %w", errUnwritten, err)
		}
		if newer {
			return nil
		}
		if err := s.markPending(ctx, p); err != nil {
			if errors.Is(err, errPublicationChanged) {
				return ErrStaleInputs
			}
			return fmt.Errorf("feedback: mark publication pending: %w: %w", errUnwritten, err)
		}
	}
	written, superseded, err := s.next.publish4(ctx, p)
	if err != nil || (!written && !superseded) || p.Target.PullRequest == 0 {
		return err
	}
	if err := s.finishPublication(ctx, p, superseded); err != nil {
		slog.Default().WarnContext(ctx, "feedback publication receipt not saved", "repo_id", p.Target.Repo.ID, "pull", p.Target.PullRequest, "failed", true)
	}
	return nil
}

func (s *publisher) publish4(ctx context.Context, p Publication4) (written, superseded bool, err error) {
	start := s.now()
	gate, comment := actionNone, actionNone
	status, conclusion := checkState(p.Result.Status, p.Advisory, p.NeutralUnknown)
	if p.ownerCheck != nil {
		status, conclusion = p.ownerCheck.Status, p.ownerCheck.Conclusion
	}
	defer func() {
		slog.Default().InfoContext(ctx, "feedback published",
			"envelope", 2, "repo_id", p.Target.Repo.ID, "pull", p.Target.PullRequest, "head_sha", p.Target.HeadSHA,
			"run_id", p.RunID, "attempt", p.RunAttempt, "digest", p.Digest,
			"status", string(p.Result.Status), "conclusion", conclusion,
			"gate", gate, "comment", comment, "failed", err != nil, "elapsed", s.now().Sub(start))
	}()

	v := newView(p.Result)
	v.advisory = p.advisoryLine(s.appURL)
	v.setup = p.Setup
	if v.setup {
		v.setupURL = fmt.Sprintf("https://github.com/%s/pull/%d/files", p.Target.Repo.FullName, p.Target.PullRequest)
	}
	if p.ownerCheck == nil { // an approved head waits for nobody
		v = v.withNext(p.OwnerPage, s.appURL, p.Target.Repo.FullName, p.Target.HeadSHA)
	}
	details := s.pullLink(p.Target)
	if v.next != nil {
		details = v.next.url
	}
	// The story is read before the check is built: a request that waits on the first approval changes its summary too.
	if p.Target.PullRequest > 0 {
		facts := s.storyFacts(ctx, p, v)
		st := storyOf(v, facts)
		v.story = &st
		if facts != nil {
			v.policyPull, v.policyHeld = facts.PolicyPull, facts.PolicyHeld
			v.firstApproval = facts.FirstApproval && st.Request > 0 && st.Steps.Ask == stepCurrent
		}
		if st.Request > 0 {
			v.requestURL = OwnerLink(s.appURL, p.Target.Repo.FullName, "/requests/"+strconv.Itoa(st.Request))
		}
		if v.policyHeld {
			v.policyURL = OwnerLink(s.appURL, p.Target.Repo.FullName, "/policy")
		}
		if v.firstApproval {
			v.firstPolicyURL = OwnerLink(s.appURL, p.Target.Repo.FullName, "/owner/first?return="+url.QueryEscape(strings.TrimPrefix(v.requestURL, s.appURL)))
		}
	}
	run := api.CheckRun{
		Name:        gateCheck,
		HeadSHA:     p.Target.HeadSHA,
		ExternalID:  externalID4(p),
		DetailsURL:  details,
		Status:      status,
		Conclusion:  conclusion,
		Title:       v.title(),
		Summary:     v.summary(),
		Annotations: v.annotations(),
		StartedAt:   start,
	}
	if v.story != nil {
		run.Text = boundedStoryLine(*v.story)
	}
	if p.ownerCheck != nil {
		run = *p.ownerCheck
		run.StartedAt, run.DetailsURL = start, s.pullLink(p.Target)
	}
	if gate, err = s.writeCheck4(ctx, p, run); err != nil || p.Target.PullRequest == 0 {
		return false, false, err
	}
	comment, err = s.writeComment4(ctx, p, v)
	if err == nil && gate != actionSkippedNewer && p.SetupBranch && (comment == actionCreated || comment == actionUpdated || comment == actionUnchanged) {
		// Only after this head's current result is written: a stale or skipped publication never retires the rerun comment.
		if rerr := s.retireSetupRecheck(ctx, p.Target); rerr != nil {
			return false, false, fmt.Errorf("feedback: retire setup rerun notice: %w", rerr)
		}
	}
	superseded = gate == actionSkippedNewer || comment == actionSkippedNewer || comment == actionSkippedOldHead
	return err == nil && !superseded, err == nil && superseded, err
}

// writeCheck4 updates the latest archfit/gate run in place when reusable4 allows it, else creates a run with the
// annotations in batches, and writes nothing over a newer publication.
func (s *publisher) writeCheck4(ctx context.Context, p Publication4, run api.CheckRun) (string, error) {
	r := p.Target.Repo.RepoRef
	existing, found, err := s.latestRun(ctx, r, run.HeadSHA, gateCheck)
	if err != nil {
		return actionNone, err
	}
	superseded := func(c api.CheckRun) bool { return newer4(c, p) }
	switch {
	case found && superseded(existing):
		return actionSkippedNewer, nil
	case found && !p.Fresh && reusable4(existing, run):
		run.ID, run.Annotations = existing.ID, nil
		return actionUpdated, s.checks.UpdateCheckRun(ctx, r, run)
	}
	_, err = s.createRun(ctx, r, run, superseded)
	return actionCreated, err
}

// writeComment4 writes the pull request's one comment in place: its markers, then the view's comment. It skips a head
// that is no longer the pull request's and a comment that holds a newer run of the same head.
func (s *publisher) writeComment4(ctx context.Context, p Publication4, v view) (string, error) {
	t := p.Target
	pull, err := s.pulls.Pull(ctx, t.Repo.RepoRef, t.PullRequest)
	if err != nil {
		return actionNone, err
	}
	if pull.HeadSHA != t.HeadSHA {
		return actionSkippedOldHead, nil
	}
	existing, found, err := s.findComment(ctx, t)
	if err != nil {
		return actionNone, err
	}
	receipt := Receipt{RunID: p.RunID, RunAttempt: p.RunAttempt}
	markers := commentMarker + "\n" + headMarker(t.HeadSHA, receipt) + "\n"
	if p.Source == "upload" || (p.Source == "request" && found && strings.HasPrefix(existing.Body, markers+uploadMarker+"\n")) {
		markers += uploadMarker + "\n"
	}
	body := markers + v.comment(maxBody-len(markers))
	if !found {
		_, err = s.comments.CreateComment(ctx, t.Repo.RepoRef, t.PullRequest, body)
		return actionCreated, err
	}
	if head, runID, attempt, ok := parseHead(existing.Body); ok && head == t.HeadSHA && newerRun(runID, attempt, receipt) {
		return actionSkippedNewer, nil
	}
	if body == existing.Body {
		return actionUnchanged, nil
	}
	return actionUpdated, s.comments.UpdateComment(ctx, t.Repo.RepoRef, existing.ID, body)
}
