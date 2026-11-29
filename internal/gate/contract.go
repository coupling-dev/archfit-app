// Package gate is the façade of the merge-gate path: upload handling, webhook reactions and the sweep.
// It re-publishes the child contracts that modules outside gate may use.
package gate

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/coupling-dev/archfit-app/internal/gate/approvals"
	"github.com/coupling-dev/archfit-app/internal/gate/drift"
	"github.com/coupling-dev/archfit-app/internal/gate/expiry"
	"github.com/coupling-dev/archfit-app/internal/gate/feedback"
	"github.com/coupling-dev/archfit-app/internal/gate/ingest"
	"github.com/coupling-dev/archfit-app/internal/gate/inputs"
	"github.com/coupling-dev/archfit-app/internal/gate/proposals"
	asks "github.com/coupling-dev/archfit-app/internal/gate/requests"
	"github.com/coupling-dev/archfit-app/internal/gate/sweep"
	"github.com/coupling-dev/archfit-app/internal/github/api"
	"github.com/coupling-dev/archfit-app/internal/github/oidc"
	"github.com/coupling-dev/archfit-app/internal/store"
)

// SetupRecheckMarker identifies the installation rerun notice owned by this App.
const SetupRecheckMarker = feedback.SetupRecheckMarker

// SetupRecheckDone replaces a rerun notice when a result for the head is visible.
func SetupRecheckDone(head string) string { return feedback.SetupRecheckDone(head) }

func ResolvedSetupNotice(body, head string) string { return feedback.ResolvedSetupNotice(body, head) }

func SetupNotice(head string) string { return feedback.SetupNotice(head) }

// HasGateComment reports whether this App comment contains a result for head.
func HasGateComment(body, head string) bool { return feedback.HasGateComment(body, head) }

// Deps are the only things the gate path may touch: GitHub, OIDC, the Store and a clock. The Store holds entitlements,
// admissions, the Archfit 4 records (requests, proposals, approvals), and gate/feedback publication leases.
type Deps struct {
	GitHub     *api.Client
	OIDC       oidc.Verifier
	Store      store.Store
	Admissions *Admissions // which installations the App serves; nothing runs for any other
	Audience   string      // the App URL; OIDC audience
	Now        func() time.Time
}

// Gate composes the Archfit 4 upload and change-control services.
type Gate struct {
	repos      api.Repos
	pulls      api.Pulls
	admissions admitter
	now        func() time.Time
	v4         *upload4           // the envelope 2 upload path
	asks       *asks.Service      // request lines: issues and the status waiting (M2 task 16)
	proposals  *proposals.Service // owners' answers and the policy pull request (M2 task 19)
	approvals  *approvals.Service // the judgement of a default-branch push that changes the policy (M2 task 20)
	checks     api.Checks         // a proposal head's check, taken back from another pull request (M2 review H2)
	recheckGH  sweep.AnswerGitHub // the re-check after an answer (M2 task 21)
	expiry     *expiry.Service
	drift      *drift.Service // the drift issue from a push run's repository block (M2 task 22)
	store      store.Store
}

// admitter is the one method of Admissions every gate path asks before it does anything for an installation.
type admitter interface {
	Admitted(ctx context.Context, installationID int64, owner string) (bool, error)
}

// errNotAdmitted refuses an installation no operator approved. The App's pages answer it before they get here.
var errNotAdmitted = errors.New("gate: installation not admitted")

// admitted is the gate's own admission guard for the entry points the App's pages call.
func (g *Gate) admitted(ctx context.Context, t Target) error {
	ok, err := g.admissions.Admitted(ctx, t.Repo.InstallationID, inputs.Owner(t.Repo.FullName))
	if err != nil {
		return fmt.Errorf("gate: read admission: %w", err)
	}
	if !ok {
		return errNotAdmitted
	}
	return nil
}

// github is every role of github/api the gate path uses. *api.Client implements it; the façade
// hands the same client to each child under the role it needs.
type github interface {
	api.Repos
	api.Pulls
	api.Actions
	api.Checks
	api.Comments
	api.Issues
	api.MergeQueues
	api.WorkflowRuns
	api.Commits
	api.IssueTriage
	api.Collaborators
	api.Changes
	api.Merges
	// CommitPulls lists the pull requests of a commit, for the policy history before the first approval.
	CommitPulls(ctx context.Context, r api.RepoRef, sha string) ([]api.Pull, error)
	// AccountType is GitHub's type of an account: only a "User" is @-mentioned.
	AccountType(ctx context.Context, r api.RepoRef, login string) (string, error)
}

func New(d Deps) *Gate {
	return compose(d.GitHub, d.OIDC, d.Store, d.Admissions, d.Audience, d.Now)
}

// compose wires the children once. A nil clock means time.Now.
func compose(gh github, v oidc.Verifier, s store.Store, adm admitter, audience string, now func() time.Time) *Gate {
	if now == nil {
		now = time.Now
	}
	g := &Gate{repos: gh, pulls: gh, admissions: adm, now: now}
	// One Archfit 4 publisher, so an upload and a request line take the same head lease.
	g.approvals = approvals.New(gh, s).WithAppURL(audience)
	publisher4 := feedback.New4(gh, gh, gh, s, audience, now, g.approvals.OwnerCheck, storyReader(gh, s))
	g.v4 = newUpload4(ingest.NewV2(gh, gh, gh, gh, gh, v, audience, adm), gh, gh, s, publisher4)
	g.asks = asks.New(gh, s, publisher4, audience)
	g.proposals = proposals.New(gh, s, now)
	g.drift = drift.New(gh, s)
	g.expiry = expiry.New(gh, s)
	g.checks = gh
	g.recheckGH, g.store = gh, s
	return g
}

// UploadHandler serves POST /v1/reports: envelope 2 uploads on the Archfit 4 path, every other envelope is rejected.
func (g *Gate) UploadHandler() http.Handler {
	return http.HandlerFunc(g.serveReports)
}

// Re-published child contracts. The owning child's module.md is normative.

// Admissions, Admission and AdmissionKey are owned by gate/inputs.
type (
	Admissions = inputs.Admissions
	Admission  = inputs.Admission
)

const AdmissionKey = inputs.AdmissionKey

// NewAdmissions is owned by gate/inputs.
func NewAdmissions(s store.Store, auto []string) *Admissions { return inputs.NewAdmissions(s, auto) }

// EntitlementKey is owned by gate/inputs.
const EntitlementKey = inputs.EntitlementKey

// Target is owned by gate/inputs.
type Target = inputs.Target

// Entitlement is owned by gate/inputs.
type Entitlement = inputs.Entitlement

// Problem and Rejection are owned by gate/ingest.
type (
	Problem = ingest.Problem

	Rejection = ingest.Rejection
)

// Summary is owned by gate/sweep.
type (
	Summary = sweep.Summary
)
