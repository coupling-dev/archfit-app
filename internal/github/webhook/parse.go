package webhook

import (
	"bytes"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
)

const (
	typePullRequest       = "pull_request"
	typePullRequestReview = "pull_request_review"
	typeIssueComment      = "issue_comment"
	typeIssues            = "issues"
	typePush              = "push"
	typeInstallation      = "installation"
	typeInstallationRepos = "installation_repositories"
	typeMergeGroup        = "merge_group"
	typeCheckSuite        = "check_suite"

	branchRefPrefix = "refs/heads/"
	reviewApproved  = "approved" // review.state of an approving review
	shaLen          = 40

	// GitHub truncates the commits of a push payload at this count.
	commitsTruncatedAt = 2048
	// Our cap: above it a full rescan is cheaper to reason about than a huge path list.
	maxChangedPaths = 3000
)

var (
	errNoDeliveryID   = errors.New("webhook: empty delivery ID")
	errMalformedBody  = errors.New("webhook: malformed payload")
	errNoInstallation = errors.New("webhook: payload has no installation ID")
	errNoRepository   = errors.New("webhook: payload has no repository name")
	errNoPullRequest  = errors.New("webhook: payload has no pull request number")
	errBadHeadSHA     = errors.New("webhook: payload has no valid head SHA")
	errNoComment      = errors.New("webhook: payload has no comment ID or author")
	errNoIssue        = errors.New("webhook: payload has no issue number or author")
)

// actionKinds is the Mapping table for every known event type except push, which has no action.
var actionKinds = map[string]map[string]EventKind{
	typePullRequest: {
		"opened":           PullOpened,
		"reopened":         PullOpened,
		"ready_for_review": PullOpened,
		"synchronize":      PullSynchronized,
		"closed":           PullClosed,
	},
	typePullRequestReview: {
		"submitted": PullReviewApproved, // only an approving review: payload.kind checks review.state
	},
	typeIssueComment: {
		"created": PullCommented, // only on a pull request: payload.kind checks issue.pull_request; an edit is not read
	},
	typeIssues: {
		"opened": IssueOpened, // never a pull request: payload.kind checks issue.pull_request
	},
	typeMergeGroup: {
		"checks_requested": MergeGroupRequested,
		"destroyed":        MergeGroupDestroyed,
	},
	typeCheckSuite: {
		"completed": CheckSuiteCompleted,
	},
	typeInstallation: {
		"created": InstallationAdded,
		"deleted": InstallationRemoved,
	},
	typeInstallationRepos: {
		"added":   InstallationAdded,
		"removed": ReposRemoved,
	},
}

// payload holds the only fields read from any delivery. Unknown fields are ignored on purpose.
type payload struct {
	Action       string `json:"action"`
	Repositories []struct {
		FullName string `json:"full_name"`
	} `json:"repositories"`
	RepositoriesAdded []struct {
		FullName string `json:"full_name"`
	} `json:"repositories_added"`
	Installation struct {
		ID      int64 `json:"id"`
		Account struct {
			Login string `json:"login"`
		} `json:"account"`
	} `json:"installation"`
	Repository struct {
		ID            int64  `json:"id"`
		FullName      string `json:"full_name"`
		Private       bool   `json:"private"`
		DefaultBranch string `json:"default_branch"`
	} `json:"repository"`
	PullRequest struct {
		Number int `json:"number"`
		Head   struct {
			SHA  string `json:"sha"`
			Ref  string `json:"ref"`
			Repo *struct {
				ID       int64  `json:"id"`
				FullName string `json:"full_name"`
			} `json:"repo"`
		} `json:"head"`
		Base struct {
			Ref string `json:"ref"`
		} `json:"base"`
	} `json:"pull_request"`
	Issue struct {
		CreatedAt   time.Time `json:"created_at"`
		Number      int       `json:"number"`
		Body        string    `json:"body"`
		PullRequest *struct{} `json:"pull_request"` // present only when the issue is a pull request
		User        struct {
			Login string `json:"login"`
			Type  string `json:"type"`
		} `json:"user"`
	} `json:"issue"`
	Comment struct {
		CreatedAt time.Time `json:"created_at"`
		ID        int64     `json:"id"`
		Body      string    `json:"body"`
		User      struct {
			Login string `json:"login"`
			Type  string `json:"type"`
		} `json:"user"`
	} `json:"comment"`
	Sender struct {
		Login string `json:"login"`
	} `json:"sender"`
	Review struct {
		State string `json:"state"`
	} `json:"review"`
	CheckSuite struct {
		HeadBranch string `json:"head_branch"`
		HeadSHA    string `json:"head_sha"`
	} `json:"check_suite"`
	MergeGroup struct {
		HeadSHA string `json:"head_sha"`
		BaseRef string `json:"base_ref"` // "refs/heads/<branch>"
	} `json:"merge_group"`
	Reason  string `json:"reason"`
	Ref     string `json:"ref"`
	Before  string `json:"before"`
	After   string `json:"after"`
	Deleted bool   `json:"deleted"`
	Forced  bool   `json:"forced"`
	Commits []struct {
		Added    []string `json:"added"`
		Modified []string `json:"modified"`
		Removed  []string `json:"removed"`
	} `json:"commits"`
}

// Parse normalizes a verified delivery. Unknown event types yield Kind == Ignored, not an error.
func Parse(eventType, deliveryID string, body []byte) (Event, error) {
	if deliveryID == "" {
		return Event{}, errNoDeliveryID
	}
	ev := Event{Kind: Ignored, DeliveryID: deliveryID}
	if _, known := actionKinds[eventType]; !known && eventType != typePush {
		return ev, nil
	}

	// json.Unmarshal accepts "null" into a struct; only an object is a payload.
	if !bytes.HasPrefix(bytes.TrimSpace(body), []byte("{")) {
		return Event{}, errMalformedBody
	}
	var p payload
	if err := json.Unmarshal(body, &p); err != nil {
		// The json error quotes payload bytes; it is dropped on purpose.
		return Event{}, errMalformedBody
	}

	// The default branch is named by the repository object: without one a push cannot be classified.
	if eventType == typePush && !strings.Contains(p.Repository.FullName, "/") {
		return Event{}, errNoRepository
	}
	kind := p.kind(eventType)
	if kind == Ignored {
		ev.InstallationID = max(p.Installation.ID, 0)
		return ev, nil
	}
	if p.Installation.ID <= 0 {
		return Event{}, errNoInstallation
	}
	ev.Kind = kind
	ev.InstallationID = p.Installation.ID
	if kind == InstallationAdded || kind == InstallationRemoved || kind == ReposRemoved {
		ev.Account = p.Installation.Account.Login
		if kind == InstallationAdded {
			ev.InstallationCreated = eventType == typeInstallation
			ev.RepositoriesOmitted = ev.InstallationCreated && p.Repositories == nil
			if eventType == typeInstallation {
				for _, r := range p.Repositories {
					ev.AddedRepositories = append(ev.AddedRepositories, r.FullName)
				}
			} else {
				for _, r := range p.RepositoriesAdded {
					ev.AddedRepositories = append(ev.AddedRepositories, r.FullName)
				}
			}
		}
		return ev, nil
	}

	if !strings.Contains(p.Repository.FullName, "/") {
		return Event{}, errNoRepository
	}
	ev.Repo = p.Repository.FullName
	ev.RepoID = p.Repository.ID
	ev.RepoPrivate = p.Repository.Private
	ev.DefaultBranch = p.Repository.DefaultBranch

	if kind == PullCommented {
		if p.Issue.Number <= 0 {
			return Event{}, errNoPullRequest
		}
		if p.Comment.ID <= 0 || p.Comment.User.Login == "" {
			return Event{}, errNoComment
		}
		ev.CreatedAt = p.Comment.CreatedAt
		ev.PullRequest = p.Issue.Number
		ev.CommentID, ev.Author, ev.AuthorType, ev.Body = p.Comment.ID, p.Comment.User.Login, p.Comment.User.Type, p.Comment.Body
		return ev, nil
	}
	if kind == IssueOpened {
		if p.Issue.Number <= 0 || p.Issue.User.Login == "" {
			return Event{}, errNoIssue
		}
		ev.CreatedAt = p.Issue.CreatedAt
		ev.Issue, ev.Author, ev.AuthorType, ev.Body = p.Issue.Number, p.Issue.User.Login, p.Issue.User.Type, p.Issue.Body
		return ev, nil
	}
	switch kind {
	case MergeGroupRequested, MergeGroupDestroyed:
		// The group commit is a commit of this repository; base_ref names the queue's branch. Membership is read from
		// GitHub's API by the gate, never from this payload.
		ev.HeadSHA = p.MergeGroup.HeadSHA
		ev.HeadRepo = ev.Repo
		ev.BaseRef = strings.TrimPrefix(p.MergeGroup.BaseRef, branchRefPrefix)
		ev.GroupReason = p.Reason
	case CheckSuiteCompleted:
		// Only a signal to look again: the gate reads the branch and the pull request from GitHub, never this payload.
		ev.HeadSHA = p.CheckSuite.HeadSHA
		ev.HeadRepo = ev.Repo
		ev.Branch = p.CheckSuite.HeadBranch
	case DefaultBranchPush:
		ev.HeadSHA = p.After
		ev.HeadRepo = ev.Repo
		ev.Branch = strings.TrimPrefix(p.Ref, branchRefPrefix)
		ev.BaseRef = p.Repository.DefaultBranch
		ev.ChangedPaths = p.changedPaths()
		if isSHA(p.Before) && strings.Trim(p.Before, "0") != "" {
			ev.Before = p.Before // all zeros: the push created the branch
		}
	default:
		if p.PullRequest.Number <= 0 {
			return Event{}, errNoPullRequest
		}
		ev.PullRequest = p.PullRequest.Number
		ev.HeadSHA = p.PullRequest.Head.SHA
		ev.HeadRef = p.PullRequest.Head.Ref
		if p.PullRequest.Head.Repo != nil {
			ev.HeadRepo = p.PullRequest.Head.Repo.FullName
			ev.HeadRepoID = p.PullRequest.Head.Repo.ID
		}
		ev.BaseRef = p.PullRequest.Base.Ref
	}
	if !isSHA(ev.HeadSHA) {
		return Event{}, errBadHeadSHA
	}
	return ev, nil
}

func (p *payload) kind(eventType string) EventKind {
	if eventType == typePush {
		branch, isBranch := strings.CutPrefix(p.Ref, branchRefPrefix)
		if p.Deleted || !isBranch || branch != p.Repository.DefaultBranch {
			return Ignored // a push to another branch approves nothing and changes no trusted input
		}
		return DefaultBranchPush
	}
	if kind, ok := actionKinds[eventType][p.Action]; ok {
		if kind == PullCommented && p.Issue.PullRequest == nil {
			return Ignored // a comment on a plain issue
		}
		if kind == IssueOpened && p.Issue.PullRequest != nil {
			return Ignored
		}
		if kind == PullReviewApproved && p.Review.State != reviewApproved {
			return Ignored // a comment or a request for changes unblocks no merge
		}
		return kind
	}
	return Ignored
}

// changedPaths returns nil for "unknown, treat as everything changed".
func (p *payload) changedPaths() []string {
	if p.Forced || len(p.Commits) == 0 || len(p.Commits) >= commitsTruncatedAt {
		return nil
	}
	seen := map[string]struct{}{}
	for _, c := range p.Commits {
		for _, files := range [][]string{c.Added, c.Modified, c.Removed} {
			for _, f := range files {
				seen[f] = struct{}{}
			}
		}
	}
	if len(seen) > maxChangedPaths {
		return nil
	}
	paths := make([]string, 0, len(seen))
	for f := range seen {
		paths = append(paths, f)
	}
	slices.Sort(paths)
	return paths
}

func isSHA(s string) bool {
	if len(s) != shaLen {
		return false
	}
	for i := range len(s) {
		if c := s[i]; (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}
