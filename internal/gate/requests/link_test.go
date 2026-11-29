package requests

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/coupling-dev/archfit-app/internal/gate/records"
	"github.com/coupling-dev/archfit-app/internal/github/api"
	"github.com/coupling-dev/archfit-app/internal/wire/policy3"
	"github.com/coupling-dev/archfit-app/internal/wire/request"
	"github.com/coupling-dev/archfit-app/internal/wire/result"
)

const linkApp = "https://app.example"

// linkGitHub records the issues the App creates and edits; failEdits makes every edit fail.
type linkGitHub struct {
	*filedGitHub
	created   int
	workflow  []byte
	edits     []string
	failEdits bool
}

func (g *linkGitHub) File(ctx context.Context, r api.RepoRef, ref, path string) ([]byte, string, error) {
	if path == workflowPath && g.workflow != nil {
		return g.workflow, "blob", nil
	}
	return g.previewGH.File(ctx, r, ref, path)
}

func (g *linkGitHub) CreateIssue(context.Context, api.RepoRef, api.NewIssue) (api.Issue, error) {
	g.created++
	return api.Issue{Number: 40 + g.created}, nil
}

func (g *linkGitHub) CreateComment(ctx context.Context, ref api.RepoRef, id int, body string) (api.Comment, error) {
	if g.failEdits {
		return api.Comment{}, errors.New("write refused")
	}
	return g.filedGitHub.CreateComment(ctx, ref, id, body)
}

func (g *linkGitHub) UpdateIssueBody(_ context.Context, _ api.RepoRef, _ int, body string) error {
	if g.failEdits {
		return errors.New("edit refused")
	}
	g.edits = append(g.edits, body)
	return nil
}

func loadRequest(t *testing.T, w *previewWorld, id int) records.Request {
	t.Helper()
	var req records.Request
	if err := records.Load(context.Background(), w.mem, tenant(previewRepo), records.RequestKey(previewRepo.FullName, id), &req); err != nil {
		t.Fatal(err)
	}
	return req
}

func hasOwnerLink(t *testing.T, w *previewWorld, id int) bool {
	t.Helper()
	done, err := marked(context.Background(), w.mem, previewRepo, id, linkFlag)
	if err != nil {
		t.Fatal(err)
	}
	return done
}

func TestOpenedRequestIssueLinksToItsExactPage(t *testing.T) {
	w := newPreviewWorld(t)
	gh := &linkGitHub{filedGitHub: &filedGitHub{previewGH: w.gh}}
	svc := New(gh, w.mem, nil, linkApp)
	g := group{key: graphKey, errs: []result.Error{ask("pkg_tc", "pkg_util")}}
	id, joined, err := svc.open(context.Background(), previewRepo, policy3.File{}, g, request.Line{Reason: "needs retry"}, 9, asker{"writer", testToday})
	if err != nil || joined || id != 41 {
		t.Fatalf("open = %d, %v, %v", id, joined, err)
	}
	if len(gh.edits) != 1 || !strings.HasPrefix(gh.edits[0], "**Owner:") || !strings.Contains(gh.edits[0], "("+linkApp+"/r/acme/shop/requests/41)") {
		t.Fatalf("edits = %q", gh.edits)
	}
	if strings.Contains(gh.edits[0], "next:") {
		t.Errorf("the owner's issue keeps the author's next step:\n%s", gh.edits[0])
	}
	req := loadRequest(t, w, id)
	if !hasOwnerLink(t, w, id) || !strings.Contains(req.Record, "next:") {
		t.Errorf("stored request linked %v, record %q; want linked and the record kept whole", hasOwnerLink(t, w, id), req.Record)
	}
}

func TestAFailedLinkIsRepairedByTheNextJoinWithoutASecondIssue(t *testing.T) {
	w := newPreviewWorld(t)
	gh := &linkGitHub{filedGitHub: &filedGitHub{previewGH: w.gh}, failEdits: true}
	svc := New(gh, w.mem, nil, linkApp)
	g := group{key: graphKey, errs: []result.Error{ask("pkg_tc", "pkg_util")}}
	if _, _, err := svc.open(context.Background(), previewRepo, policy3.File{}, g, request.Line{Reason: "r"}, 9, asker{"writer", testToday}); err == nil {
		t.Fatal("open succeeded though the link edit failed")
	}
	if hasOwnerLink(t, w, 41) {
		t.Fatal("request marked linked after a failed edit")
	}
	gh.failEdits = false
	if err := svc.joinPull(context.Background(), previewRepo, 41, 9, g); err != nil {
		t.Fatal(err)
	}
	if gh.created != 1 || len(gh.edits) != 0 || len(gh.comments) != 1 || !strings.Contains(gh.comments[0], linkApp+"/r/acme/shop/requests/41") || !hasOwnerLink(t, w, 41) {
		t.Fatalf("creates %d, edits %v, comments %v", gh.created, gh.edits, gh.comments)
	}
	if err := svc.joinPull(context.Background(), previewRepo, 41, 9, g); err != nil || len(gh.comments) != 1 {
		t.Fatalf("repeat join: %v %v", gh.comments, err)
	}
}

func TestAJoiningPullKeepsTheLink(t *testing.T) {
	w := newPreviewWorld(t)
	gh := &linkGitHub{filedGitHub: &filedGitHub{previewGH: w.gh}}
	svc := New(gh, w.mem, nil, linkApp)
	g := group{key: graphKey, errs: []result.Error{ask("pkg_tc", "pkg_util")}}
	if _, _, err := svc.open(context.Background(), previewRepo, policy3.File{}, g, request.Line{Reason: "r"}, 9, asker{"writer", testToday}); err != nil {
		t.Fatal(err)
	}
	if err := svc.joinPull(context.Background(), previewRepo, 41, 12, g); err != nil {
		t.Fatal(err)
	}
	last := gh.edits[len(gh.edits)-1]
	if len(gh.edits) != 2 || !strings.Contains(last, linkApp+"/r/acme/shop/requests/41") || !strings.Contains(last, "#9, #12") {
		t.Errorf("edits = %q", gh.edits)
	}
}

func TestFiledIssueBecomesTheOwnersPageAndRetriesAreIdempotent(t *testing.T) {
	w := newPreviewWorld(t)
	gh := &linkGitHub{filedGitHub: &filedGitHub{previewGH: w.gh}, failEdits: true}
	svc := New(gh, w.mem, nil, linkApp)
	record := "pkg_tc -> pkg_util: graph: not an allowed dependency\n  balance: 9/10 (min 7): contract, pkg_util is low\n  next: archfit request\n"
	issue := Issue{Repo: previewRepo, Number: 77, Author: "writer", Today: testToday, CreatedAt: testToday.Add(-time.Hour),
		Body: "/archfit request why\n\n```text\n" + record + "```\n"}
	if reaction, err := svc.Filed(context.Background(), issue); err == nil {
		t.Fatalf("Filed = %q with a failed edit, want an error to retry", reaction)
	}
	gh.failEdits = false
	for range 2 {
		if reaction, err := svc.Filed(context.Background(), issue); err != nil || reaction != ReactionFiled {
			t.Fatalf("Filed = %q, %v", reaction, err)
		}
	}
	if gh.created != 0 || len(gh.edits) != 0 || len(gh.comments) != 1 || !strings.Contains(gh.comments[0], linkApp+"/r/acme/shop/requests/77") {
		t.Fatalf("created %d, edits %v, comments %v", gh.created, gh.edits, gh.comments)
	}
	if err := svc.joinPull(context.Background(), previewRepo, 77, 12, group{key: graphKey, errs: []result.Error{ask("pkg_tc", "pkg_util")}}); err != nil || len(gh.edits) != 0 {
		t.Fatalf("joined filed issue must keep author body: %v %v", err, gh.edits)
	}
	if req := loadRequest(t, w, 77); !hasOwnerLink(t, w, 77) || !strings.Contains(req.Record, "next: archfit request") {
		t.Errorf("stored request = %+v", req)
	}
}

func TestNoAppURLNoLink(t *testing.T) {
	w := newPreviewWorld(t)
	gh := &linkGitHub{filedGitHub: &filedGitHub{previewGH: w.gh}}
	svc := New(gh, w.mem, nil, "")
	g := group{key: graphKey, errs: []result.Error{ask("pkg_tc", "pkg_util")}}
	if _, _, err := svc.open(context.Background(), previewRepo, policy3.File{}, g, request.Line{Reason: "r"}, 9, asker{"writer", testToday}); err != nil || len(gh.edits) != 0 {
		t.Errorf("open = %v with %d edits; want none without an App URL", err, len(gh.edits))
	}
}

func TestFiledIgnoresAnotherInstalledApp(t *testing.T) {
	w := newPreviewWorld(t)
	gh := &linkGitHub{filedGitHub: &filedGitHub{previewGH: w.gh}, workflow: []byte("jobs:\n  check:\n    steps:\n      - uses: coupling-dev/archfit-action@abc\n        with:\n          endpoint: https://other.example\n")}
	svc := New(gh, w.mem, nil, linkApp)
	reaction, err := svc.Filed(context.Background(), Issue{Repo: previewRepo, Number: 77, Author: "writer", Today: testToday, Body: "/archfit request why"})
	if err != nil || reaction != ReactionOtherEndpoint || len(gh.edits)+len(gh.comments) != 0 {
		t.Fatalf("reaction %q err %v edits %v replies %v", reaction, err, gh.edits, gh.comments)
	}
}

func TestFiledIgnoresCheckOnlyWorkflow(t *testing.T) {
	w := newPreviewWorld(t)
	gh := &linkGitHub{filedGitHub: &filedGitHub{previewGH: w.gh}, workflow: []byte("jobs:\n  check:\n    steps:\n      - uses: coupling-dev/archfit-action@abc\n")}
	svc := New(gh, w.mem, nil, linkApp)
	got, err := svc.Filed(t.Context(), Issue{Repo: previewRepo, Number: 77, Author: "writer", Body: "/archfit request why"})
	if err != nil || got != ReactionOtherEndpoint || len(gh.comments)+len(gh.edits) != 0 {
		t.Fatalf("handled check-only workflow: %q %v", got, err)
	}
}
