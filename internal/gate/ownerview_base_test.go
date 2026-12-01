package gate

import (
	"errors"
	"strings"
	"testing"

	"github.com/coupling-dev/archfit-app/internal/gate/approvals"
	"github.com/coupling-dev/archfit-app/internal/github/api"
	"github.com/coupling-dev/archfit-app/internal/wire/policy3"
)

const (
	targetChange = "# changed on the target\n"
	pullChange   = "# changed by the pull request\n"
)

// behindWorld is a pull request, cut from the approved commit, that changes the policy and the workflow. The default
// branch changed the policy after the cut, so the pull request is behind it. GitHub's base.sha is moved by the test.
type behindWorld struct {
	*world4
	pull      *pull
	mergeBase string // the commit the branch started from: the pull request's own base
	tip       string // the default branch tip, with the policy change the branch does not have
}

func newBehindWorld(t *testing.T) *behindWorld {
	t.Helper()
	w := newWorld4(t)
	w.guarded4(policy4)
	b := &behindWorld{world4: w, mergeBase: w.tip}
	b.pull = w.openPull(w.shop, 7)
	w.setFile(w.shop, b.pull.head, policyPath, []byte(policy4+pullChange))
	w.setFile(w.shop, b.pull.head, approvals.WorkflowPath, workflow4(actionBumped, " # v4.0.1"))
	b.setBase(b.mergeBase)
	b.tip = w.tip4(policy4+targetChange, api.Commit{SHA: w.sha()})
	return b
}

// setBase makes sha the pull request's base.sha and the commit GitHub's compare names as its merge base.
func (b *behindWorld) setBase(sha string) {
	b.editPull(b.pull, func(p *api.Pull) { p.BaseSHA, p.MergeBaseSHA = sha, b.mergeBase })
}

func (b *behindWorld) view() (OwnerView, error) {
	return b.gate.OwnerView(b.t.Context(), Target{Repo: b.shop}, OwnerAction{Kind: OwnerWorkflow, Pull: 7})
}

func policyDiff(t *testing.T, v OwnerView) string {
	t.Helper()
	for _, d := range v.Diffs {
		if d.Path == policyPath {
			return d.Text
		}
	}
	t.Fatalf("no policy diff in %+v", v.Diffs)
	return ""
}

// The owner sees the change the pull request makes to the policy, from the commit its branch started from. Whatever
// base.sha says, the policy the target changed since must not show as the pull request's change, either way round.
func TestOwnerViewDiffsThePolicyFromTheMergeBase(t *testing.T) {
	for _, tc := range []struct {
		name string
		base func(*behindWorld) string // GitHub's base.sha
	}{
		{"base.sha is the current tip", func(b *behindWorld) string { return b.tip }},
		{"base.sha is an older commit", func(b *behindWorld) string {
			old := b.sha()
			b.setFile(b.shop, old, policyPath, []byte(policy4+"# an older policy\n"))
			return old
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newBehindWorld(t)
			b.setBase(tc.base(b))
			v, err := b.view()
			if err != nil {
				t.Fatal(err)
			}
			diff := policyDiff(t, v)
			if !strings.Contains(diff, "+"+strings.TrimSpace(pullChange)) {
				t.Errorf("the pull request's own change is missing:\n%s", diff)
			}
			for _, other := range []string{"target", "older"} {
				if strings.Contains(diff, other) {
					t.Errorf("the diff shows a policy that is not the pull request's change:\n%s", diff)
				}
			}
			if v.Base != b.mergeBase {
				t.Errorf("Base = %s, want the merge base %s", v.Base, b.mergeBase)
			}
			for _, f := range v.Files {
				if f.Role == "base" && (f.Ref != b.mergeBase || f.Digest != policy3.Digest([]byte(policy4))) {
					t.Errorf("base file = %+v, want the policy at the merge base", f)
				}
			}
		})
	}
}

// The page binds what it shows: base.sha is not the pull request's merge base, and the base the view displays is the
// one the approval is bound to, by commit and by the digest of its policy.
func TestOwnerViewBaseIsTheBaseOfTheBoundChange(t *testing.T) {
	b := newBehindWorld(t)
	b.setBase(b.tip)
	v, err := b.view()
	if err != nil {
		t.Fatal(err)
	}
	c, err := b.gate.approvals.Bind(t.Context(), b.shop, approvals.Action{Kind: OwnerWorkflow, Pull: 7})
	if err != nil {
		t.Fatal(err)
	}
	if v.ActionDigest != c.Digest() {
		t.Fatalf("action digest = %s, want the bound change's %s", v.ActionDigest, c.Digest())
	}
	if atTip := policy3.Digest([]byte(policy4 + targetChange)); c.Base == atTip {
		t.Fatalf("the bound base %s is the policy at base.sha: the test cannot tell the two bases apart", c.Base)
	}
	if want := policy3.Digest([]byte(policy4)); c.Base != want {
		t.Fatalf("bound base = %s, want the policy at the merge base %s", c.Base, want)
	}
	if v.Base != b.mergeBase {
		t.Errorf("view base = %s, want the merge base %s, not base.sha %s", v.Base, b.mergeBase, b.tip)
	}
	var shown []string
	for _, f := range v.Files {
		if f.Role == "base" {
			shown = append(shown, f.Digest)
		}
	}
	if len(shown) != 1 || shown[0] != c.Base {
		t.Errorf("digests of the base files in the view = %v, want [%s], the bound base", shown, c.Base)
	}
}

// A pull request whose policy equals the policy at base.sha leaves the policy as it is on merge: nothing to show.
func TestOwnerViewShowsNoPolicyChangeWhenTheHeadHasTheBasePolicy(t *testing.T) {
	b := newBehindWorld(t)
	b.setFile(b.shop, b.pull.head, policyPath, []byte(policy4+targetChange))
	b.setBase(b.tip)
	v, err := b.view()
	if err != nil {
		t.Fatal(err)
	}
	if diff := policyDiff(t, v); diff != "" {
		t.Errorf("diff of a policy the target already has:\n%s", diff)
	}
}

// No diff is shown when its base cannot be established; the page gets the error and its one next step (retry or reload).
func TestOwnerViewRefusesADiffWithoutAnEstablishedBase(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*behindWorld)
		want   error
	}{
		{"GitHub cannot compare", func(b *behindWorld) { b.gh.fail["Pull"] = api.ErrRateLimited }, api.ErrRateLimited},
		{"no merge base", func(b *behindWorld) {
			b.editPull(b.pull, func(p *api.Pull) { p.MergeBaseSHA = "" })
		}, nil},
		{"the merge base changes between the reads", func(b *behindWorld) {
			other := b.sha()
			b.setFile(b.shop, other, policyPath, []byte(policy4+"# another base\n"))
			reads := 0
			b.gh.onPull = func() {
				reads++
				if reads > fullReads {
					b.gh.pulls[pullKey(shopName, 7)] = withMergeBase(b.gh.pulls[pullKey(shopName, 7)], other)
				}
			}
		}, ErrOwnerMoved},
		{"the head moves between the reads", func(b *behindWorld) {
			reads := 0
			b.gh.onPull = func() {
				reads++
				if reads > fullReads {
					p := b.gh.pulls[pullKey(shopName, 7)]
					p.HeadSHA = b.sha()
					b.gh.pulls[pullKey(shopName, 7)] = p
				}
			}
		}, ErrOwnerMoved},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newBehindWorld(t)
			b.setBase(b.tip)
			tc.mutate(b)
			v, err := b.view()
			if err == nil || tc.want != nil && !errors.Is(err, tc.want) {
				t.Fatalf("view = %+v, err = %v, want an error %v", v, err, tc.want)
			}
			if len(v.Diffs) != 0 {
				t.Errorf("a refused view shows a diff: %+v", v.Diffs)
			}
		})
	}
}

// fullReads is the number of reads of the pull request that come before the two reads with the merge base: the binding's
// and the view's summary. Whichever of the two reads with the merge base comes last sees the change.
const fullReads = 3

func withMergeBase(p api.Pull, sha string) api.Pull {
	p.MergeBaseSHA = sha
	return p
}

// Within one review request the binding and the view read the pull request and its merge base once each.
func TestOwnerViewSharesTheMergeBaseReadWithTheBinding(t *testing.T) {
	b := newBehindWorld(t)
	b.setBase(b.tip)
	b.gh.calls = nil
	if _, err := b.gate.OwnerView(WithReviewReads(t.Context()), Target{Repo: b.shop}, OwnerAction{Kind: OwnerWorkflow, Pull: 7}); err != nil {
		t.Fatal(err)
	}
	reads := 0
	for _, c := range b.gh.calls {
		if c.method == "Pull" {
			reads++
		}
	}
	// The summary and the read with the merge base. The fake counts both as Pull.
	if reads != 2 {
		t.Errorf("Pull reads = %d, want 2", reads)
	}
}
