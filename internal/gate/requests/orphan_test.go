package requests

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/coupling-dev/archfit-app/internal/gate/records"
	"github.com/coupling-dev/archfit-app/internal/github/api"
	"github.com/coupling-dev/archfit-app/internal/store"
	"github.com/coupling-dev/archfit-app/internal/wire/policy3"
	"github.com/coupling-dev/archfit-app/internal/wire/request"
	"github.com/coupling-dev/archfit-app/internal/wire/result"
)

// flakyStore fails the atomic swap that stores a request while fail is set; with committed it applies the swap first,
// like a store that fails after it committed.
type flakyStore struct {
	store.Store
	fail      bool
	committed bool
}

func (s *flakyStore) CompareAndSwapAll(ctx context.Context, t store.Tenant, swaps []store.Swap) (bool, error) {
	if s.fail {
		if s.committed {
			if _, err := s.Store.CompareAndSwapAll(ctx, t, swaps); err != nil {
				return false, err
			}
		}
		return false, errors.New("store unavailable")
	}
	return s.Store.CompareAndSwapAll(ctx, t, swaps)
}

// unreadableStore fails every read after its swap failed, like a store that is down when the App checks whether a
// request was stored.
type unreadableStore struct {
	*flakyStore
	swapped bool
}

func (s *unreadableStore) CompareAndSwapAll(ctx context.Context, t store.Tenant, swaps []store.Swap) (bool, error) {
	s.swapped = true
	return s.flakyStore.CompareAndSwapAll(ctx, t, swaps)
}

func (s *unreadableStore) Get(ctx context.Context, t store.Tenant, key string) ([]byte, error) {
	if s.swapped {
		return nil, errors.New("store unreadable")
	}
	return s.flakyStore.Get(ctx, t, key)
}

// issueBoard is a GitHub that tracks which issues stay open and what the App says on them.
type issueBoard struct {
	*linkGitHub
	open       map[int]bool
	notes      map[int][]string
	failClose  bool
	closeCalls int
}

func newIssueBoard(w *previewWorld) *issueBoard {
	return &issueBoard{linkGitHub: &linkGitHub{filedGitHub: &filedGitHub{previewGH: w.gh}}, open: map[int]bool{}, notes: map[int][]string{}}
}

func (b *issueBoard) CreateIssue(ctx context.Context, r api.RepoRef, i api.NewIssue) (api.Issue, error) {
	issue, err := b.linkGitHub.CreateIssue(ctx, r, i)
	b.open[issue.Number] = true
	return issue, err
}

func (b *issueBoard) CreateComment(_ context.Context, _ api.RepoRef, id int, body string) (api.Comment, error) {
	b.notes[id] = append(b.notes[id], body)
	return api.Comment{}, nil
}

func (b *issueBoard) CloseIssue(_ context.Context, _ api.RepoRef, id int) error {
	b.closeCalls++
	if b.failClose {
		return errors.New("close refused")
	}
	delete(b.open, id)
	return nil
}

func (b *issueBoard) openIssues() []int {
	var out []int
	for n := range b.open {
		out = append(out, n)
	}
	return out
}

func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })
	return &buf
}

func openOnce(svc *Service) (int, bool, error) {
	g := group{key: graphKey, errs: []result.Error{ask("pkg_tc", "pkg_util")}}
	return svc.open(context.Background(), previewRepo, policy3.File{}, g, request.Line{Reason: "needs retry"}, 9, asker{"writer", testToday})
}

func stored(t *testing.T, mem store.Store, id int) bool {
	t.Helper()
	var req records.Request
	err := records.Load(context.Background(), mem, tenant(previewRepo), records.RequestKey(previewRepo.FullName, id), &req)
	if err != nil && !errors.Is(err, records.ErrNoRecord) {
		t.Fatal(err)
	}
	return err == nil
}

func TestAStoreFailureAfterTheIssueClosesTheIssueWithAnExplanation(t *testing.T) {
	w := newPreviewWorld(t)
	mem := &flakyStore{Store: w.mem, fail: true}
	gh := newIssueBoard(w)
	svc := New(gh, mem, nil, linkApp)
	_, _, err := openOnce(svc)
	if err == nil || !strings.Contains(err.Error(), "store request 41") || !strings.Contains(err.Error(), "store unavailable") {
		t.Fatalf("open error = %v, want the store failure of issue 41", err)
	}
	if got := gh.openIssues(); len(got) != 0 {
		t.Errorf("open issues %v, want none", got)
	}
	if len(gh.notes[41]) != 1 || !strings.Contains(gh.notes[41][0], "no request was stored") || !strings.Contains(gh.notes[41][0], "file the request again") {
		t.Errorf("notes on issue 41 = %q, want one note that says no request was stored and the author files it again", gh.notes[41])
	}
	if stored(t, w.mem, 41) {
		t.Error("request 41 stored")
	}
}

func TestAnUnreadableStoreKeepsTheIssueOpenAndIsLoggedWithTheRepositoryAndTheIssue(t *testing.T) {
	w := newPreviewWorld(t)
	gh := newIssueBoard(w)
	svc := New(gh, &unreadableStore{flakyStore: &flakyStore{Store: w.mem, fail: true, committed: true}}, nil, linkApp)
	logs := captureLog(t)
	_, _, err := openOnce(svc)
	if err == nil || !strings.Contains(err.Error(), "store request 41") || !strings.Contains(err.Error(), "store unavailable") || strings.Contains(err.Error(), "unreadable") {
		t.Fatalf("open error = %v, want the original store failure of issue 41", err)
	}
	if got := gh.openIssues(); len(got) != 1 || got[0] != 41 || gh.closeCalls != 0 || len(gh.notes[41]) != 0 {
		t.Errorf("open issues %v, closes %d, notes %q; want issue 41 open and untouched", got, gh.closeCalls, gh.notes[41])
	}
	line := logs.String()
	for _, want := range []string{"level=ERROR", "repository=acme/shop", "issue=41", "store unreadable"} {
		if !strings.Contains(line, want) {
			t.Errorf("log %q lacks %q", line, want)
		}
	}
	if !stored(t, w.mem, 41) {
		t.Error("request 41 not stored, the test must model a store that committed")
	}
}

func TestAFailedRecoveryIsLoggedWithTheRepositoryAndTheIssue(t *testing.T) {
	w := newPreviewWorld(t)
	mem := &flakyStore{Store: w.mem, fail: true}
	gh := newIssueBoard(w)
	gh.failClose = true
	svc := New(gh, mem, nil, linkApp)
	logs := captureLog(t)
	_, _, err := openOnce(svc)
	if err == nil || strings.Count(err.Error(), "store unavailable") != 1 || strings.Contains(err.Error(), "close refused") {
		t.Fatalf("open error = %v, want the store failure once", err)
	}
	line := logs.String()
	for _, want := range []string{"level=ERROR", "repository=acme/shop", "issue=41", "close refused"} {
		if !strings.Contains(line, want) {
			t.Errorf("log %q lacks %q", line, want)
		}
	}
	if gh.closeCalls != 1 {
		t.Errorf("close calls %d, want 1", gh.closeCalls)
	}
}

func TestARetryAfterTheRecoveryLeavesOneOpenIssueAndOneRequest(t *testing.T) {
	w := newPreviewWorld(t)
	mem := &flakyStore{Store: w.mem, fail: true}
	gh := newIssueBoard(w)
	svc := New(gh, mem, nil, linkApp)
	if _, _, err := openOnce(svc); err == nil {
		t.Fatal("first open succeeded though the store failed")
	}
	mem.fail = false
	id, joined, err := openOnce(svc)
	if err != nil || joined || id != 42 {
		t.Fatalf("retry = %d, %v, %v", id, joined, err)
	}
	if got := gh.openIssues(); len(got) != 1 || got[0] != 42 {
		t.Errorf("open issues %v, want [42]", got)
	}
	if stored(t, w.mem, 41) || !stored(t, w.mem, 42) {
		t.Errorf("stored 41 %v, 42 %v; want only 42", stored(t, w.mem, 41), stored(t, w.mem, 42))
	}
}

func TestOpenKeepsItsIssueOnSuccessAndClosesADuplicate(t *testing.T) {
	w := newPreviewWorld(t)
	gh := newIssueBoard(w)
	svc := New(gh, w.mem, nil, linkApp)
	id, joined, err := openOnce(svc)
	if err != nil || joined || id != 41 || len(gh.openIssues()) != 1 || gh.closeCalls != 0 {
		t.Fatalf("first open = %d, %v, %v; open %v, closes %d", id, joined, err, gh.openIssues(), gh.closeCalls)
	}
	// The same key again, as a second comment racing the first: the new issue is closed and the pull joins issue 41.
	id, joined, err = openOnce(svc)
	if err != nil || !joined || id != 41 {
		t.Fatalf("duplicate open = %d, %v, %v", id, joined, err)
	}
	if got := gh.openIssues(); len(got) != 1 || got[0] != 41 {
		t.Errorf("open issues %v, want [41]", got)
	}
	if len(gh.notes[42]) != 1 || !strings.Contains(gh.notes[42][0], duplicateReply(41)[:20]) {
		t.Errorf("notes on issue 42 = %q, want the duplicate reply", gh.notes[42])
	}
}

func TestARequestStoredDespiteTheStoreErrorKeepsItsIssue(t *testing.T) {
	w := newPreviewWorld(t)
	mem := &flakyStore{Store: w.mem, fail: true, committed: true}
	gh := newIssueBoard(w)
	svc := New(gh, mem, nil, linkApp)
	if _, _, err := openOnce(svc); err == nil {
		t.Fatal("open succeeded though the store reported a failure")
	}
	if got := gh.openIssues(); len(got) != 1 || got[0] != 41 || gh.closeCalls != 0 || !stored(t, w.mem, 41) {
		t.Errorf("open issues %v, closes %d, stored %v; want issue 41 kept with its request", got, gh.closeCalls, stored(t, w.mem, 41))
	}
}

func TestAFailedNoteDoesNotKeepTheIssueOpen(t *testing.T) {
	w := newPreviewWorld(t)
	gh := &noteRefusingBoard{issueBoard: newIssueBoard(w)}
	svc := New(gh, &flakyStore{Store: w.mem, fail: true}, nil, linkApp)
	if _, _, err := openOnce(svc); err == nil {
		t.Fatal("open succeeded though the store failed")
	}
	if got := gh.openIssues(); len(got) != 0 {
		t.Errorf("open issues %v, want none", got)
	}
}

type noteRefusingBoard struct{ *issueBoard }

func (b *noteRefusingBoard) CreateComment(context.Context, api.RepoRef, int, string) (api.Comment, error) {
	return api.Comment{}, errors.New("write refused")
}

// The IssueOpened webhook of the App's own issue must not file a second request: its body is not a request form.
func TestTheAppsOwnIssueIsNotFiledAsARequest(t *testing.T) {
	w := newPreviewWorld(t)
	gh := newIssueBoard(w)
	svc := New(gh, w.mem, nil, linkApp)
	req := records.Request{Key: graphKey, Reason: "needs retry", Record: "pkg_tc -> pkg_util: graph\n  next: request\n", Waiting: []int{9}}
	for _, link := range []string{"", linkApp + "/r/acme/shop/requests/41"} {
		body := issueOf(req, link).Body()
		reaction, err := svc.Filed(context.Background(), Issue{Repo: previewRepo, Number: 41, Author: "archfit[bot]", Body: body, Today: testToday, CreatedAt: testToday})
		if err != nil || reaction != ReactionNone || stored(t, w.mem, 41) || len(gh.open) != 0 {
			t.Errorf("Filed(link %q) = %q, %v; stored %v", link, reaction, err, stored(t, w.mem, 41))
		}
	}
}
