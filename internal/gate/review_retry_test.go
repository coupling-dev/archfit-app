package gate

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/coupling-dev/archfit-app/internal/gate/proposals"
	"github.com/coupling-dev/archfit-app/internal/gate/records"
	"github.com/coupling-dev/archfit-app/internal/github/api"
	"github.com/coupling-dev/archfit-app/internal/github/webhook"
	"github.com/coupling-dev/archfit-app/internal/store"
	"github.com/coupling-dev/archfit-app/internal/wire/policy3"
)

const policyPull = 21

// waitingPolicyPull puts the App's open policy pull request on archfit/policy with one recorded edit. GitHub reports
// it in state mergeable, and accepts its merge.
func (w *world4) waitingPolicyPull(mergeNow bool, mergeable string) (head string) {
	w.t.Helper()
	next := []byte(policy4 + "# edited\n")
	head = w.sha()
	w.gh.heads[branchKey(shopName, proposals.Branch)] = head
	w.setFile(w.shop, head, policyPath, next)
	w.gh.compares[shopName+"|"+w.tip+"|"+head] = api.Comparison{Status: "ahead", Paths: []string{policyPath}}
	w.gh.pulls[pullKey(shopName, policyPull)] = api.Pull{Number: policyPull, State: "open", HeadRef: proposals.Branch,
		HeadSHA: head, HeadRepo: shopName, BaseRef: testBranch, MergeableState: mergeable}
	w.gh.mergeable = true
	err := records.EditPolicy(context.Background(), w.mem, store.Tenant(shopInstallation), shopName, "a1",
		records.Approval{Credential: "passkey-1", Owner: 1, Login: "olivia", At: w.now},
		records.Edit{File: next, Base: policy3.Digest([]byte(policy4)), Target: w.tip},
		records.Pin{Proposal: "p1", PullRequest: policyPull, HeadSHA: head, Digest: policy3.Digest(next), MergeNow: mergeNow})
	if err != nil {
		w.t.Fatal(err)
	}
	return head
}

// reviewDelivery is a pull_request_review delivery on the policy pull request, as webhook.Parse reads it. change
// edits the payload before it is parsed.
func (w *world4) reviewDelivery(action, state, head string, change func(pull map[string]any)) webhook.Event {
	w.t.Helper()
	repo := map[string]any{"full_name": shopName}
	pull := map[string]any{
		"number": policyPull,
		"head":   map[string]any{"ref": proposals.Branch, "sha": head, "repo": repo},
		"base":   map[string]any{"ref": testBranch, "repo": repo},
	}
	if change != nil {
		change(pull)
	}
	body, err := json.Marshal(map[string]any{
		"action":       action,
		"review":       map[string]any{"id": 80, "state": state, "user": map[string]any{"login": "olivia"}},
		"pull_request": pull,
		"repository":   map[string]any{"full_name": shopName, "default_branch": testBranch},
		"installation": map[string]any{"id": shopInstallation},
	})
	if err != nil {
		w.t.Fatal(err)
	}
	e, err := webhook.Parse("pull_request_review", "delivery-review", body)
	if err != nil {
		w.t.Fatal(err)
	}
	return e
}

func (w *world4) calledSince(from int, method string) (n int) {
	for _, c := range w.gh.calls[from:] {
		if c.method == method {
			n++
		}
	}
	return n
}

func (w *world4) rawRecord(key string) string {
	w.t.Helper()
	raw, err := w.mem.Get(context.Background(), store.Tenant(shopInstallation), key)
	if err != nil {
		w.t.Fatal(err)
	}
	return string(raw)
}

// TestAnApprovingReviewRetriesThePolicyMerge: a required review is the last thing the policy pull request waited for,
// so the App tries the merge at once, not at the next hourly sweep. A redelivery merges nothing twice, and the review
// writes no approval: the recorded answer and its proposal stay as they were.
func TestAnApprovingReviewRetriesThePolicyMerge(t *testing.T) {
	w := newWorld4(t)
	head := w.waitingPolicyPull(true, "clean")
	approvalKey, proposalKey := records.ApprovalKey(shopName, "a1"), records.ProposalKey(shopName, "p1")
	approval, proposal := w.rawRecord(approvalKey), w.rawRecord(proposalKey)
	e := w.reviewDelivery("submitted", "approved", head, nil)

	w.handle(e)
	if got := w.calledSince(0, "MergePull"); got != 1 {
		t.Fatalf("MergePull calls = %d, want 1", got)
	}
	if run, ok := w.latestGate(head); !ok || run.Conclusion != "success" || run.ExternalID != proposals.ExternalID("p1") {
		t.Errorf("archfit/gate = %+v, want the proposal's success", run)
	}
	w.handle(e)
	if got := w.calledSince(0, "MergePull"); got != 1 {
		t.Errorf("MergePull calls after a redelivery = %d, want 1", got)
	}
	if w.rawRecord(approvalKey) != approval || w.rawRecord(proposalKey) != proposal {
		t.Error("the review changed an Archfit record")
	}
}

// TestAnApprovingReviewIsNoArchfitApproval: GitHub reports the pull request mergeable and the review approves it, but
// no recorded Archfit answer lets the App merge: it merges nothing and sets no success.
func TestAnApprovingReviewIsNoArchfitApproval(t *testing.T) {
	tests := []struct {
		name  string
		setup func(w *world4) (head string)
	}{
		{"the owner chose to merge later", func(w *world4) string { return w.waitingPolicyPull(false, "clean") }},
		{"the approval no longer holds", func(w *world4) string {
			head := w.waitingPolicyPull(true, "clean")
			tn := store.Tenant(shopInstallation)
			var a records.Approval
			if err := records.Load(context.Background(), w.mem, tn, records.ApprovalKey(shopName, "a1"), &a); err != nil {
				w.t.Fatal(err)
			}
			a.State = records.StateVoid
			raw, err := records.Encode(&a)
			if err != nil {
				w.t.Fatal(err)
			}
			if err := w.mem.Put(context.Background(), tn, records.ApprovalKey(shopName, "a1"), raw); err != nil {
				w.t.Fatal(err)
			}
			return head
		}},
		{"the policy changed outside Archfit", func(w *world4) string {
			head := w.waitingPolicyPull(true, "clean")
			w.setFile(w.shop, testBranch, policyPath, []byte(policy4+"# direct push\n"))
			return head
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld4(t)
			head := tt.setup(w)
			approval := w.rawRecord(records.ApprovalKey(shopName, "a1"))
			w.handle(w.reviewDelivery("submitted", "approved", head, nil))
			if got := w.calledSince(0, "MergePull"); got != 0 {
				t.Errorf("MergePull calls = %d, want 0", got)
			}
			if run, ok := w.latestGate(head); ok && run.Conclusion == "success" {
				t.Errorf("the review set a success: %+v", run)
			}
			if got := w.rawRecord(records.ApprovalKey(shopName, "a1")); got != approval {
				t.Errorf("the review changed the approval: %s", got)
			}
		})
	}
}

// TestAReviewGitHubStillBlocksWaits: one approval of two leaves the pull request blocked, so nothing merges; the
// approving review that unblocks it does.
func TestAReviewGitHubStillBlocksWaits(t *testing.T) {
	w := newWorld4(t)
	head := w.waitingPolicyPull(true, "blocked")
	e := w.reviewDelivery("submitted", "approved", head, nil)
	w.handle(e)
	if got := w.calledSince(0, "MergePull"); got != 0 {
		t.Fatalf("MergePull calls while blocked = %d, want 0", got)
	}
	w.editPull(&pull{repo: w.shop, number: policyPull}, func(pl *api.Pull) { pl.MergeableState = "clean" })
	w.handle(e)
	if got := w.calledSince(0, "MergePull"); got != 1 {
		t.Errorf("MergePull calls = %d, want 1", got)
	}
}

// TestOtherReviewsRetryNothing: only an approving review submitted on the App's own policy pull request reads GitHub.
func TestOtherReviewsRetryNothing(t *testing.T) {
	set := func(side, key string, value any) func(map[string]any) {
		return func(pull map[string]any) { pull[side].(map[string]any)[key] = value }
	}
	tests := []struct {
		name          string
		action, state string
		change        func(pull map[string]any)
		refused       bool
	}{
		{name: "a comment", action: "submitted", state: "commented"},
		{name: "requested changes", action: "submitted", state: "changes_requested"},
		{name: "a dismissal", action: "dismissed", state: "dismissed"},
		{name: "an edit of an approval", action: "edited", state: "approved"},
		{name: "another pull request", action: "submitted", state: "approved",
			change: func(pull map[string]any) { pull["number"] = policyPull + 1 }},
		{name: "another branch", action: "submitted", state: "approved", change: set("head", "ref", "feature")},
		{name: "a fork's branch of the same name", action: "submitted", state: "approved",
			change: set("head", "repo", map[string]any{"full_name": "mallory/shop"})},
		{name: "a deleted fork", action: "submitted", state: "approved", change: set("head", "repo", nil)},
		{name: "into another branch", action: "submitted", state: "approved", change: set("base", "ref", "release")},
		{name: "an installation no operator admitted", action: "submitted", state: "approved", refused: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld4(t)
			head := w.waitingPolicyPull(true, "clean")
			w.admit.refused[shopInstallation] = tt.refused
			from := len(w.gh.calls)
			w.handle(w.reviewDelivery(tt.action, tt.state, head, tt.change))
			if got := w.gh.calls[from:]; len(got) != 0 {
				t.Errorf("GitHub calls = %v, want none", slices.Clone(got))
			}
		})
	}
}

// TestAReviewWithAnUnreadableProposalIsRetried: the delivery fails, so the queue sends it again.
func TestAReviewWithAnUnreadableProposalIsRetried(t *testing.T) {
	w := newWorld4(t)
	head := w.waitingPolicyPull(true, "clean")
	down := errors.New("store unreachable")
	w.store.down = down
	if err := w.gate.HandleEvent(context.Background(), w.reviewDelivery("submitted", "approved", head, nil)); !errors.Is(err, down) {
		t.Errorf("HandleEvent = %v, want the store's error", err)
	}
	if got := w.calledSince(0, "MergePull"); got != 0 {
		t.Errorf("MergePull calls = %d, want 0", got)
	}
}
