package feedback

import (
	"context"
	"encoding/json"
	"log/slog"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/coupling-dev/archfit-app/internal/gate/records"
	"github.com/coupling-dev/archfit-app/internal/github/api"
	"github.com/coupling-dev/archfit-app/internal/wire/result"
)

// The steps of the story of a change (task 8.18, section 1) and the values a step takes (contract archfit-story v1).
const (
	stepDone      = "done"
	stepCurrent   = "current"
	stepFailed    = "failed"
	stepLater     = "later"
	stepNotNeeded = "not-needed"
)

// StoryFacts is what the App knows of the request a pull request waits on, read when its check is published.
type StoryFacts struct {
	State        string // records.StateOpen, StateAnswered or StateClosed; "" when unknown
	PolicyPull   int    // the App's policy pull request that carries the answer; 0 when none
	PolicyMerged bool   // that pull request merged
	// PolicyHeld says the App does not merge that pull request by itself: it waits for an owner.
	PolicyHeld bool
	Owner      string // the GitHub login of the person who answers; "" when the policy names no person
	// FirstApproval says no administrator approved the first policy yet: no answer can be written until one does.
	FirstApproval bool
}

// StoryReader reads the facts of request number of r. A nil reader leaves the story to the result alone.
type StoryReader func(ctx context.Context, r api.Repo, request int) (StoryFacts, error)

// storyFacts reads the facts of v's first request. The story only informs: a failed read leaves the facts out.
func (s *publisher) storyFacts(ctx context.Context, p Publication4, v view) *StoryFacts {
	if s.story == nil || len(v.requests) == 0 {
		return nil
	}
	facts, err := s.story(ctx, p.Target.Repo, v.requests[0])
	if err != nil {
		slog.Default().WarnContext(ctx, "feedback: read the story facts", "repository", p.Target.Repo.FullName,
			"request", v.requests[0], "error", err.Error())
		return nil
	}
	return &facts
}

// recheckFallback is the step when a re-check does not come by itself: the App cannot update a fork, for one.
const recheckFallback = "update the branch from the default branch."

// The words said before the answer. A re-check comes only after a policy change merged, and not for every pull
// request, so no text promises one.
const (
	branchIfNoRerun  = "if this check does not run again, " + recheckFallback
	afterAnswerMerge = "After the policy change from the answer merges, " + branchIfNoRerun
)

// storySteps keeps the contract's step order in the JSON.
type storySteps struct {
	Change  string `json:"change"`
	Check   string `json:"check"`
	Ask     string `json:"ask"`
	Answer  string `json:"answer"`
	Policy  string `json:"policy"`
	Recheck string `json:"recheck"`
}

type story struct {
	Steps      storySteps `json:"steps"`
	Request    int        `json:"request,omitempty"`
	WaitingFor string     `json:"waiting_for,omitempty"`
	Next       string     `json:"next"`
}

// storyPrefix and storySuffix frame the one hidden line `archfit status` reads from the check output text.
const (
	storyPrefix = "<!-- archfit-story v1 "
	storySuffix = " -->"
	// maxStoryLine bounds the whole line, after JSON escaping; only the next text is shortened to fit it.
	maxStoryLine = 1023
)

// storyLine is the archfit-story v1 line of v, with facts of its first request when there are any. json.Marshal
// escapes <, > and &, so no text in it can close the comment.
func storyLine(v view, facts *StoryFacts) string {
	return boundedStoryLine(storyOf(v, facts))
}

func boundedStoryLine(s story) string {
	line := encodeStory(s)
	// Escaping can grow a byte to six (\u003c), so the bound is measured on the encoded line. Each pass drops the
	// next text's last rune, which keeps it valid UTF-8; the fixed parts alone are far below the bound.
	for len(line) > maxStoryLine && s.Next != "" {
		over := len(line) - maxStoryLine
		next := strings.TrimSuffix(s.Next, "…")
		if next == "" {
			s.Next = ""
			line = encodeStory(s)
			break
		}
		end := max(len(next)-max(over/6, 1), 0)
		for end > 0 && !utf8.RuneStart(next[end]) {
			end--
		}
		s.Next = next[:end] + "…"
		line = encodeStory(s)
	}
	return line
}

func encodeStory(s story) string {
	raw, _ := json.Marshal(s) // strings and ints always encode
	return storyPrefix + string(raw) + storySuffix
}

func storyOf(v view, facts *StoryFacts) story {
	s := story{Steps: storySteps{Change: stepDone, Check: stepDone, Ask: stepNotNeeded, Answer: stepNotNeeded,
		Policy: stepNotNeeded, Recheck: stepNotNeeded}}
	switch v.result.Status {
	case result.StatusPass:
		s.Next = "nothing to do: the check passes."
		return s
	case result.StatusUnknown:
		s.Steps.Check = stepCurrent
		s.Next = "wait: the check could not decide yet."
		if len(v.result.Unknown) > 0 && v.result.Unknown[0].Next.Text != "" {
			s.Next = v.result.Unknown[0].Next.Text
		}
		return s
	}
	s.Steps.Check, s.Next = stepFailed, v.author
	switch v.covered {
	case nextFix:
		return s
	case nextCommand:
		s.Steps.Ask, s.Steps.Answer, s.Steps.Policy, s.Steps.Recheck = stepCurrent, stepLater, stepLater, stepLater
		return s
	case nextWait:
	default:
		s.Steps.Ask, s.Steps.Answer, s.Steps.Policy, s.Steps.Recheck = stepCurrent, stepLater, stepLater, stepLater
		return s
	}
	s.Request = v.requests[0]
	n := "#" + strconv.Itoa(s.Request)
	switch {
	case facts != nil && facts.State == records.StateAnswered && facts.PolicyPull > 0 && !facts.PolicyMerged:
		s.Steps.Ask, s.Steps.Answer, s.Steps.Policy, s.Steps.Recheck = stepDone, stepDone, stepCurrent, stepLater
		pull := "#" + strconv.Itoa(facts.PolicyPull)
		if facts.PolicyHeld {
			s.Next = "an owner approves and merges policy pull request " + pull + " in the App. " + n +
				" is answered; the App does not merge " + pull + " by itself."
			break
		}
		s.Next = "nothing to do, unless GitHub requires a review: then a person must review policy pull request " + pull +
			". " + n + " is answered; the App tries the merge again at the latest in its next hourly sweep."
	case facts != nil && facts.State == records.StateAnswered:
		s.Steps.Ask, s.Steps.Answer, s.Steps.Policy, s.Steps.Recheck = stepDone, stepDone, stepDone, stepCurrent
		s.Next = "nothing to do, unless this check does not run again: then " + recheckFallback + " " + n +
			" is answered and the policy has it."
	default:
		// The request is open: the owner answers it, once an administrator approved the first policy.
		s.Steps.Ask, s.Steps.Answer, s.Steps.Policy, s.Steps.Recheck = stepCurrent, stepLater, stepLater, stepLater
		if facts != nil {
			s.WaitingFor = facts.Owner
			if facts.FirstApproval {
				s.Next = "nothing to do now. An administrator approves the first policy, then an owner answers " + n +
					". " + afterAnswerMerge
			}
		}
	}
	return s
}

func (v view) storyHeader() string {
	if v.story == nil {
		return ""
	}
	s := v.story
	steps := []struct{ label, state string }{{"change", s.Steps.Change}, {"check", s.Steps.Check}, {"ask", s.Steps.Ask}, {"answer", s.Steps.Answer}, {"policy", s.Steps.Policy}, {"re-check", s.Steps.Recheck}}
	var row []string
	for _, step := range steps {
		if step.state == stepNotNeeded {
			continue
		}
		label := step.label
		if label == "ask" && s.Request > 0 {
			label += " #" + strconv.Itoa(s.Request)
		}
		mark := "○"
		switch step.state {
		case stepDone:
			mark = "✓"
		case stepFailed:
			mark = "✗"
		case stepCurrent:
			mark = "●"
			label = "**" + label + "**"
		}
		row = append(row, mark+" "+label)
	}
	header := strings.Join(row, " → ") + "\n\n"
	if v.next != nil || v.result.Status == result.StatusPass || v.result.Status == result.StatusUnknown {
		return header
	}
	switch {
	case s.Steps.Ask == stepCurrent && s.Request > 0 && v.firstApproval:
		header += "**Next: an administrator approves the first policy** (passkey)"
		if v.firstPolicyURL != "" {
			header += ": " + v.firstPolicyURL
		}
		header += "\nThen " + v.answerer() + " answers request #" + strconv.Itoa(s.Request) +
			". Nothing for the author to do now. " + afterAnswerMerge + "\n\n"
	case s.Steps.Ask == stepCurrent && s.Request > 0:
		header += "**Next: " + v.answerer() + " answers request #" + strconv.Itoa(s.Request) + "** (1 minute, passkey)"
		if v.requestURL != "" {
			header += ": " + v.requestURL
		}
		// The App merges at once or on a retry (proposals.Advance), which leaves a pull request that waits for an owner.
		header += "\nAfter the answer, a policy change goes to a policy pull request. Unless that pull request waits for an owner, " +
			"the App merges it when GitHub allows: it tries again after a push to the default branch and at the latest in its " +
			"next hourly sweep. If GitHub requires a review, a person must review it.\n" +
			"Nothing for the author to do now. After the merge, " + branchIfNoRerun + "\n\n"
	case s.Steps.Ask == stepCurrent:
		header += "**Next: the author asks an owner:** reply `/archfit request <why you need it>`.\n" +
			"An owner then answers in the App. After a policy change from the answer merges, " + branchIfNoRerun + "\n\n"
	case s.Steps.Policy == stepCurrent:
		pull := "#" + strconv.Itoa(v.policyPull)
		if v.policyHeld {
			header += "**Next: an owner approves and merges policy pull request " + pull + "** (passkey)"
			if v.policyURL != "" {
				header += ": " + v.policyURL
			}
			header += "\nThe App does not merge it by itself.\n"
		} else {
			header += "**Next: nothing for you, unless GitHub requires a review.** Then a person must review policy pull request " + pull + ".\n" +
				"The App merges " + pull + " when GitHub allows. It tries the merge again at the latest in its next hourly sweep.\n"
		}
		header += "After the merge, if this check does not run again, " + recheckFallback + "\n\n"
	case s.Steps.Recheck == stepCurrent:
		header += "**Next: nothing for you, unless this check does not run again.** Then " + recheckFallback + "\n\n"
	case s.Steps.Check == stepFailed && s.Steps.Ask == stepNotNeeded:
		header += "**Next: the author fixes the code** and pushes.\nThis check runs again on the push.\n\n"
	}
	return header
}

// answerer is who answers the request of v's story: the person it waits for, else "an owner".
func (v view) answerer() string {
	if v.story != nil && v.story.WaitingFor != "" {
		return "@" + v.story.WaitingFor
	}
	return "an owner"
}
