// Package webhook verifies and normalizes GitHub webhook deliveries.
package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"
)

type EventKind string

const (
	PullOpened          EventKind = "pull_opened"       // opened, reopened, ready_for_review
	PullSynchronized    EventKind = "pull_synchronized" // new head SHA
	PullClosed          EventKind = "pull_closed"
	PullCommented       EventKind = "pull_commented" // a comment created on a pull request
	IssueOpened         EventKind = "issue_opened"   // an issue opened; never a pull request
	DefaultBranchPush   EventKind = "default_branch_push"
	InstallationAdded   EventKind = "installation_added"   // created, or repositories added
	InstallationRemoved EventKind = "installation_removed" // deleted
	ReposRemoved        EventKind = "repos_removed"
	MergeGroupRequested EventKind = "merge_group_requested" // checks_requested: GitHub built a merge group commit
	MergeGroupDestroyed EventKind = "merge_group_destroyed" // destroyed: merged, dequeued or invalidated
	CheckSuiteCompleted EventKind = "check_suite_completed" // a suite of checks finished on a branch head
	PullReviewApproved  EventKind = "pull_review_approved"  // an approving GitHub review was submitted
	Ignored             EventKind = "ignored"
)

// Event is the normalized form of a verified delivery. Identity fields come from the signed payload only.
type Event struct {
	Kind                EventKind
	DeliveryID          string
	InstallationID      int64
	InstallationCreated bool     // installation.created event
	RepositoriesOmitted bool     // installation.created has no repositories array
	AddedRepositories   []string // repositories named by an installation addition
	Repo                string   // "owner/name", "" for installation events
	Account             string   // installation kinds only: the login of the installation's account; "" when the payload has none
	RepoPrivate         bool
	PullRequest         int
	RepoID              int64
	HeadRepoID          int64
	HeadRef             string
	HeadSHA             string
	HeadRepo            string // differs from Repo for forks
	BaseRef             string
	DefaultBranch       string    // the repository's default branch; "" when the payload does not name one
	Branch              string    // push kinds only: the branch, without "refs/heads/"
	ChangedPaths        []string  // default_branch_push only
	Before              string    // default_branch_push only: the commit before the push; "" when the push created the branch
	CommentID           int64     // pull_commented only: the comment's ID
	Issue               int       // issue_opened only: the issue number
	CreatedAt           time.Time // issue or comment creation time from the signed payload
	Author              string    // pull_commented and issue_opened: the login that wrote the comment or the issue
	AuthorType          string    // pull_commented and issue_opened: the account type, "User" or "Bot"; "" when absent
	Body                string    // pull_commented and issue_opened: the comment text or the issue body
	GroupReason         string    // merge_group_destroyed only: "merged", "dequeued", "invalidated" or what GitHub sends
}

// Header names of a GitHub webhook delivery. Callers read these headers and pass their values to VerifyAny and Parse.
const (
	HeaderEvent     = "X-GitHub-Event"
	HeaderDelivery  = "X-GitHub-Delivery"
	HeaderSignature = "X-Hub-Signature-256"
)

const signaturePrefix = "sha256="

// Fixed texts only: an error never holds the secret, a digest, or payload bytes.
var (
	errNoSecret           = errors.New("webhook: empty secret")
	errSignatureMalformed = errors.New("webhook: malformed signature header")
	errSignatureMismatch  = errors.New("webhook: signature mismatch")
)

// VerifyAny checks X-Hub-Signature-256 over body in constant time. It accepts a body signed with any of secrets:
// the current secret and, during a rotation, the previous one.
// It checks every secret, so the time taken does not show which one matched. An empty list or an empty secret
// fails closed.
func VerifyAny(secrets [][]byte, signatureHeader string, body []byte) error {
	if len(secrets) == 0 {
		return errNoSecret
	}
	for _, secret := range secrets {
		if len(secret) == 0 {
			return errNoSecret
		}
	}
	digest, ok := strings.CutPrefix(signatureHeader, signaturePrefix)
	if !ok || len(digest) != hex.EncodedLen(sha256.Size) {
		return errSignatureMalformed
	}
	got, err := hex.DecodeString(digest)
	if err != nil {
		return errSignatureMalformed
	}
	matched := false
	for _, secret := range secrets {
		mac := hmac.New(sha256.New, secret)
		mac.Write(body)
		matched = hmac.Equal(got, mac.Sum(nil)) || matched
	}
	if !matched {
		return errSignatureMismatch
	}
	return nil
}
