package requests

import (
	"strconv"
	"strings"

	"github.com/coupling-dev/archfit-app/internal/gate/records"
	"github.com/coupling-dev/archfit-app/internal/wire/request"
	"github.com/coupling-dev/archfit-app/internal/wire/result"
)

// recordCap bounds the record an issue shows and the App stores, in bytes. With a 500-character reason the issue body
// stays far below GitHub's 65,536 characters, and the stored request below the Store's 64 KiB.
const recordCap = 30_000

// Texts the App posts. None repeats what a worker wrote outside a fence, and no line starts with the request command,
// so the App never reads its own text as a request (wire/request).
const (
	textNoResult = "archfit: this pull request has no checked result for its head yet. Ask again when the check has run.\n"
	textNoPolicy = "archfit: the default branch has no valid policy yet, so nothing can be asked.\n"
	// The replies about a request line posted before the head had a checked result (hold, Release).
	textHeld = "archfit: request received before the check result. The App files it when the check reports a " +
		"result for this head. A later request line on this pull request replaces it.\n"
	textHeldNewHead = "archfit: the request posted before the check result was not filed: the pull request has a " +
		"new head. Ask again when its check has run.\n"
	textHeldPass = "archfit: the request posted before the check result was not filed: the check passes, so " +
		"there is nothing to ask.\n"
)

// records is the text record of errs as the check prints it, without the status line. Records past recordCap are
// left out after a line that counts them.
func recordsOf(errs []result.Error) string {
	var b strings.Builder
	for i, e := range errs {
		block := strings.TrimSuffix(result.Record(result.Result{Errors: []result.Error{e}}), "\n")
		if b.Len()+len(block) > recordCap {
			b.WriteString("(" + strconv.Itoa(len(errs)-i) + " more not shown)\n")
			break
		}
		b.WriteString(block)
	}
	return b.String()
}

// capRecord cuts a reported record to recordCap bytes at a line end.
func capRecord(s string) string {
	if len(s) <= recordCap {
		return s
	}
	cut := strings.LastIndex(s[:recordCap], "\n")
	return s[:cut+1] + "(more not shown)\n"
}

// issueOf is the request issue of a stored request. link is the App page of the request, or "". The issue is for the
// owner, so the record leaves out the author's `next:` line; the stored record keeps it.
func issueOf(req records.Request, link string) request.Issue {
	return request.Issue{Rule: req.Rule, Path: req.Path, From: req.From, To: req.To, Reason: req.Reason,
		Expires: req.Expires, Record: withoutNext(req.Record), AsReported: !req.Numbers.Verified, Pulls: req.Waiting,
		Link: link}
}

// withoutNext drops the `  next: ` lines of a record: they tell the author what to do, which the request already did.
func withoutNext(record string) string {
	lines := strings.SplitAfter(record, "\n")
	kept := lines[:0]
	for _, l := range lines {
		if !strings.HasPrefix(l, "  next: ") {
			kept = append(kept, l)
		}
	}
	return strings.Join(kept, "")
}

// outcome is what one request line did to the requests of a pull request, for the reply.
type outcome struct {
	opened   []int
	joined   []int
	answered []answered
	left     int // keys past MaxNewPerComment
}

// answered is a key a deny rule of the policy already answers.
type answered struct {
	what    string // "from -> to"
	rule    string
	instead string
}

// reply is the comment on the pull request after a request line. waits is whether the policy is required, so the
// check can show waiting; an advisory policy never does.
func (o outcome) reply(waits bool) string {
	var b strings.Builder
	b.WriteString("archfit: request received.\n\n")
	for _, n := range o.opened {
		b.WriteString("- #" + strconv.Itoa(n) + ": a new request; its owners are assigned.\n")
	}
	for _, n := range o.joined {
		b.WriteString("- #" + strconv.Itoa(n) + ": the same request was asked; this pull request joins it.\n")
	}
	for _, a := range o.answered {
		b.WriteString("- " + codeSpan(a.what) + ": the rule " + codeSpan(a.rule) + " already answers it. Instead:\n\n")
		b.WriteString(indent(fenced(a.instead), "  ") + "\n")
	}
	if o.left > 0 {
		b.WriteString("- " + strconv.Itoa(o.left) + " more " + plural(o.left, "error asks", "errors ask") +
			" for an owner: one line opens at most " + strconv.Itoa(MaxNewPerComment) + " requests. Reply again with the same line.\n")
	}
	if waits && len(o.opened)+len(o.joined) > 0 {
		b.WriteString("\nThe check shows `waiting` while open requests cover every error.\n")
	}
	return b.String()
}

// answeredReply is the comment on a request issue a deny rule already answers, before the App closes it.
func answeredReply(a answered) string {
	return "archfit: the rule " + codeSpan(a.rule) + " already answers this request. Instead:\n\n" + fenced(a.instead)
}

// duplicateReply is the comment on a request issue whose request is already open, before the App closes it.
func duplicateReply(open int) string {
	return "archfit: the same request was asked in #" + strconv.Itoa(open) + ". This issue is closed; follow #" +
		strconv.Itoa(open) + ".\n"
}

// notStoredReply is the comment on a request issue whose request the App could not store, before it closes the issue.
func notStoredReply() string {
	return "archfit: no request was stored for this issue, so no owner can answer it. This issue is closed; the author " +
		"must file the request again.\n"
}

// joinedNote is the comment on a request issue when a pull request joins it.
func joinedNote(pull int) string {
	return "archfit: #" + strconv.Itoa(pull) + " waits on this request.\n"
}

// inert makes a comment safe to post: line ends become LF, and a line that would start with the request command
// starts with a space, so the App never reads its own comment as a request, whatever engine or owner text it
// quotes. A space before a line changes nothing GitHub shows outside a fence and one column inside it.
func inert(s string) string {
	s = strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, request.Command) {
			lines[i] = " " + line
		}
	}
	return strings.Join(lines, "\n")
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// fenced puts owner text in a `text` block its backticks cannot close, so no mention, link or Markdown in it takes
// effect.
func fenced(s string) string {
	if !strings.HasSuffix(s, "\n") {
		s += "\n"
	}
	fence := strings.Repeat("`", max(3, longestRun(s)+1))
	return fence + "text\n" + s + fence + "\n"
}

func indent(s, prefix string) string {
	lines := strings.SplitAfter(strings.TrimSuffix(s, "\n"), "\n")
	for i := range lines {
		lines[i] = prefix + lines[i]
	}
	return strings.Join(lines, "") + "\n"
}

// codeSpan puts s on one line in a code span its backticks cannot close (CommonMark), so a module name cannot
// mention, link or format.
func codeSpan(s string) string {
	s = strings.NewReplacer("\r\n", " ", "\r", " ", "\n", " ").Replace(s)
	ticks := strings.Repeat("`", longestRun(s)+1)
	if strings.HasPrefix(s, "`") || strings.HasSuffix(s, "`") {
		s = " " + s + " "
	}
	return ticks + s + ticks
}

func longestRun(s string) int {
	longest, run := 0, 0
	for i := 0; i < len(s); i++ {
		if s[i] != '`' {
			run = 0
			continue
		}
		run++
		longest = max(longest, run)
	}
	return longest
}
