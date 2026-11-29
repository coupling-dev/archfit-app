package control

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/coupling-dev/archfit-app/internal/gate"
	"github.com/coupling-dev/archfit-app/internal/github/api"
	"github.com/coupling-dev/archfit-app/internal/store"
)

type setupGitHub interface {
	PullSummary(context.Context, api.RepoRef, int) (api.Pull, error)
	ActionsSuite(context.Context, api.Repo, string) (int64, bool, error)
	RerequestSuite(context.Context, api.Repo, int64) (int, error)
	RunURL(context.Context, api.Repo, int64) (string, error)
	AppComments(context.Context, api.RepoRef, int) ([]api.Comment, error)
	UpdateComment(context.Context, api.RepoRef, int64, string) error
	HasMarkerComment(context.Context, api.Repo, int, string) (bool, error)
	Comment(context.Context, api.Repo, int, string) error
}

type setupRecheck struct {
	store store.Store
	gh    setupGitHub
	now   func() time.Time
}
type setupLease struct {
	Token   string    `json:"token,omitempty"`
	Expires time.Time `json:"expires,omitempty"`
	Outcome string    `json:"outcome,omitempty"`
}

const setupMarker = gate.SetupRecheckMarker
const setupLeaseTTL = 10 * time.Minute

func (s setupRecheck) Run(ctx context.Context, repo api.Repo, pr int, head string) (string, error) {
	return s.run(ctx, repo, pr, head, false)
}
func (s setupRecheck) run(ctx context.Context, repo api.Repo, pr int, head string, resolve bool) (string, error) {
	if repo.InstallationID <= 0 || repo.ID <= 0 || pr <= 0 || (!resolve && head == "") {
		return "failed", errors.New("setup recheck: invalid target")
	}
	tenant := store.Tenant(repo.InstallationID)
	key := fmt.Sprintf("setup-recheck/%d/%d", repo.ID, pr)
	var mine []byte
	for {
		cur, err := s.store.Get(ctx, tenant, key)
		if errors.Is(err, store.ErrNotFound) {
			cur = nil
		} else if err != nil {
			return "failed", err
		}
		if cur != nil {
			var old setupLease
			if err := json.Unmarshal(cur, &old); err != nil {
				return "failed", fmt.Errorf("setup recheck: invalid record: %w", err)
			}
			if old.Outcome != "" {
				return "done", nil
			}
			if s.now().Before(old.Expires) {
				return "busy", errors.New("setup recheck: lease busy")
			}
		}
		mine, err = json.Marshal(setupLease{Token: rand.Text(), Expires: s.now().Add(setupLeaseTTL)})
		if err != nil {
			return "failed", err
		}
		ok, err := s.store.CompareAndSwap(ctx, tenant, key, cur, mine)
		if err != nil {
			return "failed", err
		}
		if ok {
			break
		}
	}
	work, cancel := context.WithTimeout(ctx, setupLeaseTTL-10*time.Second)
	defer cancel()
	outcome := "done"
	if resolve {
		p, err := s.gh.PullSummary(work, repo.RepoRef, pr)
		if err != nil {
			return "failed", err
		}
		if p.State == "open" && p.HeadRef == "archfit/setup" && p.HeadRepoID == repo.ID && p.HeadSHA != "" {
			head = p.HeadSHA
		} else {
			head = ""
		}
	}
	var err error
	if head != "" {
		outcome, err = s.check(work, repo, pr, head)
	}
	// An uncertain write holds the lease until expiry; a retry checks the marker first.
	if err != nil {
		return "failed", err
	}
	final, err := json.Marshal(setupLease{Outcome: outcome})
	if err != nil {
		return "failed", err
	}
	finish, finishCancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer finishCancel()
	ok, err := s.store.CompareAndSwap(finish, tenant, key, mine, final)
	if err != nil {
		return "failed", err
	}
	if !ok {
		return "failed", errors.New("setup recheck: lease lost")
	}
	return outcome, nil
}

func (s setupRecheck) check(ctx context.Context, repo api.Repo, pr int, head string) (string, error) {
	id, found, err := s.gh.ActionsSuite(ctx, repo, head)
	if err != nil {
		return "failed", fmt.Errorf("setup recheck: suite lookup: %w", err)
	}
	if found {
		status, callErr := s.gh.RerequestSuite(ctx, repo, id)
		slog.InfoContext(ctx, "setup suite rerequest", "repository", repo.FullName, "pr", pr, "status", status)
		if callErr == nil && status == 201 {
			return "rerequested", nil
		}
		if status < 400 || status >= 500 {
			return "failed", fmt.Errorf("setup recheck: rerequest status %d: %w", status, callErr)
		}
	}
	state, err := s.noticeState(ctx, repo, pr)
	if err != nil || state != "" {
		return state, err
	}
	var body string
	live, err := s.gh.PullSummary(ctx, repo.RepoRef, pr)
	if err != nil {
		return "failed", err
	}
	if live.State != "open" || live.HeadRef != "archfit/setup" || live.HeadRepoID != repo.ID {
		return "done", nil
	}
	if live.HeadSHA != head {
		id, found, err = s.gh.ActionsSuite(ctx, repo, live.HeadSHA)
		if err != nil {
			return "failed", err
		}
	}
	if found {
		url, err := s.gh.RunURL(ctx, repo, id)
		if errors.Is(err, api.ErrNotFound) {
			found = false
		} else if err != nil {
			return "failed", err
		}
		if found {
			body = rerunBody(live.HeadSHA, "Open the latest Archfit run on the current commit and choose \"Re-run all jobs\". Use this run only if its commit is still current: "+url)
		}
	}
	if !found {
		body = rerunBody(live.HeadSHA, "Push a new commit to this setup branch to start the workflow: https://github.com/"+repo.FullName+"/actions/workflows/archfit.yaml")
	}
	if err := s.gh.Comment(ctx, repo, pr, body); err != nil {
		return "failed", err
	}
	// Publication can finish between our first read and posting the notice. Reconcile in both orders.
	state, err = s.noticeState(ctx, repo, pr)
	if err != nil || state != "" {
		return state, err
	}
	return "commented", nil
}

func (s setupRecheck) noticeState(ctx context.Context, repo api.Repo, pr int) (string, error) {
	comments, err := s.gh.AppComments(ctx, repo.RepoRef, pr)
	if err != nil {
		return "failed", err
	}
	pl, err := s.gh.PullSummary(ctx, repo.RepoRef, pr)
	if err != nil {
		return "failed", err
	}
	if pl.State != "open" || pl.HeadRef != "archfit/setup" || pl.HeadRepoID != repo.ID {
		return "done", nil
	}
	head := pl.HeadSHA
	var hasResult, marked bool
	for _, cm := range comments {
		hasResult = hasResult || gate.HasGateComment(cm.Body, head)
		marked = marked || (strings.HasPrefix(cm.Body, gate.SetupNotice(head)) && cm.Body != gate.SetupRecheckDone(head))
	}
	if hasResult {
		for _, cm := range comments {
			if next := gate.ResolvedSetupNotice(cm.Body, head); next != "" {
				if err := s.gh.UpdateComment(ctx, repo.RepoRef, cm.ID, next); err != nil {
					return "failed", err
				}
			}
		}
		return "resolved", nil
	}
	if marked {
		return "commented", nil
	}
	return "", nil
}

// rerunBody is the one comment of a refused automatic rerun: the state, who acts, the one action, and what the new
// result looks like. A green check from before the install is not that result.
func rerunBody(head, action string) string {
	return gate.SetupNotice(head) + "## Rerun needed: the Archfit check has no result for this pull request yet\n\n" +
		"The App is installed, but GitHub did not let it rerun the check. A green check from before the install does not count: the App needs a new result.\n\n" +
		"**Next:** a person with write access on this repository. If `" + head + "` is still the current commit and has no result, follow this instruction. Otherwise read the check on the current commit. " + action + "\n\n" +
		"After the run, read the Archfit comment for this commit."
}
