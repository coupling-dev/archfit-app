package feedback

import (
	"context"
	"strings"

	"github.com/coupling-dev/archfit-app/internal/gate/inputs"
)

// SetupRecheckMarker starts the comment the App leaves when GitHub refused its automatic rerun of the setup check.
const SetupRecheckMarker = "<!-- archfit:setup-recheck -->"

const uploadMarker = "<!-- archfit:upload-received -->"

// SetupNotice identifies only the notice for this pull request head.
func SetupNotice(head string) string {
	return SetupRecheckMarker + "\n<!-- archfit:setup-head " + head + " -->\n"
}
func SetupRecheckDone(head string) string {
	return SetupNotice(head) + "## Rerun done\n\nThe App received an upload for commit `" + head + "`. Read the check on the current commit for the next step."
}

// HasGateComment reports whether body is the App's result comment for head.
func HasGateComment(body, head string) bool {
	if !strings.HasPrefix(body, commentMarker) {
		return false
	}
	h, _, _, ok := parseHead(body)
	lines := strings.SplitN(body, "\n", 4)
	return ok && h == head && len(lines) >= 3 && lines[2] == uploadMarker
}

// ResolvedSetupNotice returns the replacement for an outstanding notice in a snapshot
// taken before the caller confirmed that head is still current. Never claim an upload for another head.
func ResolvedSetupNotice(body, head string) string {
	if !strings.HasPrefix(body, SetupRecheckMarker) {
		return ""
	}
	next := SetupRecheckMarker + "\n## Earlier setup notice\n\nRead the Archfit check on the current pull request commit."
	if strings.HasPrefix(body, SetupNotice(head)) {
		next = SetupRecheckDone(head)
	}
	if next == body {
		return ""
	}
	return next
}

func (s *publisher) retireSetupRecheck(ctx context.Context, t inputs.Target) error {
	all, err := s.comments.AppComments(ctx, t.Repo.RepoRef, t.PullRequest)
	if err != nil {
		return err
	}
	pull, err := s.pulls.Pull(ctx, t.Repo.RepoRef, t.PullRequest)
	if err != nil {
		return err
	}
	if pull.HeadSHA != t.HeadSHA {
		return nil
	}
	for _, c := range all {
		if next := ResolvedSetupNotice(c.Body, t.HeadSHA); next != "" {
			if err := s.comments.UpdateComment(ctx, t.Repo.RepoRef, c.ID, next); err != nil {
				return err
			}
		}
	}
	return nil
}
