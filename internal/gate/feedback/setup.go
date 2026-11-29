package feedback

import (
	"context"
	"strings"

	"github.com/coupling-dev/archfit-app/internal/gate/inputs"
)

// SetupRecheckMarker starts the comment the App leaves when GitHub refused its automatic rerun of the setup check.
const SetupRecheckMarker = "<!-- archfit:setup-recheck -->"

const uploadMarker = "<!-- archfit:upload-received -->"

const SetupRecheckDone = SetupRecheckMarker + "\n## Rerun done\n\nThe check ran again and the App has its result for this pull request. Nothing more to rerun; see the Archfit comment on this pull request."

// HasGateComment reports whether body is the App's result comment for head.
func HasGateComment(body, head string) bool {
	if !strings.HasPrefix(body, commentMarker) {
		return false
	}
	h, _, _, ok := parseHead(body)
	lines := strings.SplitN(body, "\n", 4)
	return ok && h == head && len(lines) >= 3 && lines[2] == uploadMarker
}

// retireSetupRecheck replaces the rerun instruction with a done note, once. It is idempotent and touches only the
// App's own rerun comments.
func (s *publisher) retireSetupRecheck(ctx context.Context, t inputs.Target) error {
	all, err := s.comments.AppComments(ctx, t.Repo.RepoRef, t.PullRequest)
	if err != nil {
		return err
	}
	for _, c := range all {
		if strings.HasPrefix(c.Body, SetupRecheckMarker) && c.Body != SetupRecheckDone {
			if err := s.comments.UpdateComment(ctx, t.Repo.RepoRef, c.ID, SetupRecheckDone); err != nil {
				return err
			}
		}
	}
	return nil
}
