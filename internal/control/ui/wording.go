package ui

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/coupling-dev/archfit-app/internal/control/passkey"
	"github.com/coupling-dev/archfit-app/internal/control/ui/session"
	"github.com/coupling-dev/archfit-app/internal/gate"
	"github.com/coupling-dev/archfit-app/internal/github/api"
)

const retryAfterSeconds = "60"

// mergeRetryNote follows a refused merge. The App retries on its hourly sweep and on a push to the default branch. It
// also retries when checks on the policy branch finish, but only if the GitHub App subscribes to that event, so the
// note promises the sweep. An approving review can also retry, but only if the GitHub App subscribes to that event,
// so a required review is still a person's step.
const mergeRetryNote = " The App tries the merge again at the latest in its next hourly sweep." +
	" If GitHub requires a review, a person must review the pull request first. A person with merge rights can also merge it on GitHub."

// userError is a refusal ui decides itself: its status, its log outcome and the sentence shown.
type userError struct {
	status  int
	outcome string
	msg     string
}

func (e *userError) Error() string { return "ui: " + e.outcome }

func invalid(msg string) error  { return &userError{http.StatusUnprocessableEntity, "invalid", msg} }
func conflict(msg string) error { return &userError{http.StatusConflict, "conflict", msg} }

var errCSRF = &userError{http.StatusForbidden, "csrf", "The form has expired. Reload the page and try again."}

// sentinels is the HTTP status, log outcome and wording of every error a counterpart can hand to ui.
var sentinels = []struct {
	err      error
	status   int
	outcome  string
	sentence string
}{
	{session.ErrForbidden, http.StatusNotFound, "not_found", "Not found."},
	{api.ErrNotFound, http.StatusNotFound, "not_found", "Not found."},
	{gate.ErrNoRequest, http.StatusNotFound, "not_found", "Not found."},
	{gate.ErrClosedRequest, http.StatusConflict, "request_closed", "This request was answered or closed while you looked. The page now shows its answer."},
	{gate.ErrAnswer, http.StatusUnprocessableEntity, "answer",
		"Choose an answer: approve, approve until a date (YYYY-MM-DD), or reject with what to do instead."},
	{gate.ErrNoPolicy, http.StatusConflict, "no_policy",
		"The default branch has no valid policy, so no answer can be written. Add .archfit.yaml first."},
	{gate.ErrOutsideFlow, http.StatusConflict, "outside_flow",
		"The policy changed outside the flow. An owner must confirm or revert it before a request can be answered."},
	{gate.ErrFirstApproval, http.StatusConflict, "first_approval",
		"A repository administrator must approve the first policy before a request can be answered."},
	{gate.ErrOwnerNotAdmin, http.StatusForbidden, "not_administrator",
		"Only a repository administrator who is also an owner named in the policy can approve the first policy. If you are a repository administrator, add your GitHub login to owners in .archfit.yaml, push the change, and try approving again."},
	{gate.ErrOwnerNotOwner, http.StatusForbidden, "not_approved_owner",
		"Only an owner named in the approved policy can make this action."},
	{gate.ErrOwnerNeedsPasskey, http.StatusForbidden, "needs_step_up",
		"Confirm this action with your passkey, then try again."},
	{gate.ErrOwnerNotDue, http.StatusConflict, "owner_not_due",
		"The repository no longer needs this action. Reload the page."},
	{gate.ErrOwnerMerged, http.StatusConflict, "owner_merged", "This pull request is merged. There is nothing to approve."},
	{gate.ErrOwnerNotPossible, http.StatusConflict, "owner_not_possible",
		"This pull request cannot be approved. It must be open, from this repository, into the default branch, with a policy and a workflow file."},
	{gate.ErrOwnerFileUnreadable, http.StatusConflict, "owner_file_unreadable",
		"Archfit cannot show this file as text, so it cannot be approved here. Use the GitHub issue."},
	{gate.ErrOwnerMoved, http.StatusConflict, "owner_moved",
		"The change moved since you looked. Reload it and confirm again with your passkey."},
	{gate.ErrNotOutsideFlow, http.StatusConflict, "not_outside_flow",
		"The policy has no change outside the flow to revert. Reload the page."},
	{gate.ErrNothingToRevert, http.StatusConflict, "nothing_to_revert",
		"The policy already matches the approved policy. There is nothing to revert."},
	{gate.ErrRevertMoved, http.StatusConflict, "revert_moved",
		"The policy changed since you looked. Reload it and confirm the revert again with your passkey."},
	{gate.ErrByHand, http.StatusConflict, "by_hand", "Archfit cannot write this answer into .archfit.yaml. Edit the policy by hand."},
	{gate.ErrNotPolicyOwner, http.StatusForbidden, "not_policy_owner",
		"Only an owner named in .archfit.yaml on the default branch can answer a request."},
	{gate.ErrNeedsPasskey, http.StatusForbidden, "needs_step_up",
		"This answer loosens the policy. Confirm it with your passkey, then answer again."},
	{gate.ErrEditChanged, http.StatusConflict, "edit_changed", "the policy changed; reload"},
	{gate.ErrEditSize, http.StatusRequestEntityTooLarge, "edit_size", "The policy exceeds the 32 KiB edit limit."},
	{gate.ErrEditUnchanged, http.StatusConflict, "edit_unchanged", "Nothing changed against the open policy pull request."},
	{gate.ErrAnswerBusy, http.StatusConflict, "answer_busy",
		"Another answer for this repository is being written. Nothing was changed. Try again in a minute."},
	{gate.ErrProposalFull, http.StatusConflict, "proposal_full",
		"The policy pull request holds the most answers it can. Merge it first, then answer. Your answer was not recorded."},
	{api.ErrRateLimited, http.StatusServiceUnavailable, "rate_limited", "GitHub is rate limiting Archfit. Try again in a minute."},
	{passkey.ErrNotOwner, http.StatusForbidden, "not_owner",
		"Only an owner named in the policy, or a repository administrator before the first policy, can register a passkey here."},
	{passkey.ErrNeedsPasskey, http.StatusConflict, "needs_passkey",
		"You already have a passkey. Confirm with it first: a new passkey needs an existing one."},
	{passkey.ErrNoPasskey, http.StatusConflict, "no_passkey", "Register a passkey first."},
	{passkey.ErrCeremony, http.StatusBadRequest, "ceremony",
		"The passkey check failed or took more than 5 minutes. Nothing was changed. Try again."},
	{passkey.ErrCounter, http.StatusForbidden, "counter",
		"This passkey's counter went back, so the passkey may have been copied. Nothing was changed. Use another passkey."},
	{passkey.ErrToken, http.StatusForbidden, "token",
		"The passkey confirmation was used, is older than 5 minutes, or is for another action. Confirm again."},
	{passkey.ErrTooMany, http.StatusConflict, "too_many",
		"You have " + strconv.Itoa(passkey.MaxPasskeys) + " passkeys, the most allowed. Remove one first."},
	{passkey.ErrUnknown, http.StatusNotFound, "not_found", "Not found."},
	{passkey.ErrInvalid, http.StatusUnprocessableEntity, "invalid", "The request is not valid."},
	{passkey.ErrPolicy, http.StatusConflict, "policy",
		"The policy on the default branch is not valid, so Archfit cannot tell who the owners are. Fix .archfit.yaml first."},
}

// explain maps any error to its status, log outcome and sentence. Unknown errors are upstream failures.
func explain(err error) (status int, outcome, sentence string) {
	var ue *userError
	if errors.As(err, &ue) {
		return ue.status, ue.outcome, ue.msg
	}
	if _, waiting := errorsAsWaiting(err); waiting {
		return http.StatusForbidden, "not_admitted", waitingSentence
	}
	var locked *passkey.ConfirmationLocked
	if errors.As(err, &locked) {
		return http.StatusTooManyRequests, "confirmation_locked", "Too many wrong tokens. Try again after " + locked.Until.UTC().Format(time.RFC3339) + "."
	}
	if errors.Is(err, passkey.ErrConfirmationWrong) {
		return http.StatusUnprocessableEntity, "confirmation_wrong", "That token cannot be used. Check the latest token from the operator and try again."
	}
	if errors.Is(err, passkey.ErrConfirmationExpired) {
		return http.StatusForbidden, "confirmation_expired", "The token expired. Ask the operator for a new one."
	}
	if errors.Is(err, passkey.ErrConfirmation) {
		return http.StatusForbidden, "confirmation", "That token cannot be used. Check the latest token from the operator and try again."
	}
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return http.StatusRequestEntityTooLarge, "too_large", "The request is too large."
	}
	for _, s := range sentinels {
		if errors.Is(err, s.err) {
			return s.status, s.outcome, s.sentence
		}
	}
	return http.StatusBadGateway, "upstream", "GitHub or an Archfit service failed. Nothing was changed. Try again."
}
