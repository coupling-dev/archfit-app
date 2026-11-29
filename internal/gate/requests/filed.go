package requests

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/coupling-dev/archfit-app/internal/gate/records"
	"github.com/coupling-dev/archfit-app/internal/github/api"
	"github.com/coupling-dev/archfit-app/internal/wire/request"
)

// Issue is an issue opened in a repository.
type Issue struct {
	Repo      api.Repo // RepoRef and DefaultBranch, from the event
	Number    int
	Author    string
	Body      string
	Today     time.Time // the App's date
	CreatedAt time.Time
}

// Filed takes in an issue the CLI opened from a `can` answer, before a pull request exists (design 10.3). An issue
// whose first line is not a request line is ReactionNone. The author needs write permission (M2 D21). The issue is
// the request: the App stores it with the reported numbers "as reported", labels it and assigns the owners. It
// closes the issue with one note when a deny rule of the policy already answers the dependency, or when the same
// request is open. Any other refusal gets one reply and leaves the issue as it is.
func (s *Service) Filed(ctx context.Context, i Issue) (string, error) {
	form, ok, lineErr := request.ParseIssue(i.Body, i.Today)
	if !ok {
		return ReactionNone, nil
	}
	here, err := s.reportsHere(ctx, i.Repo, 0)
	if err != nil {
		return ReactionNone, err
	}
	if !here {
		return ReactionOtherEndpoint, nil
	}
	ref := i.Repo.RepoRef
	allowed, err := s.writer(ctx, ref, i.Author)
	if err != nil {
		return ReactionNone, err
	}
	if !allowed {
		return s.refuse(ctx, ref, i.Number, request.NoPermission().Reply())
	}
	if rejection := (*request.Rejection)(nil); errors.As(lineErr, &rejection) {
		return s.refuse(ctx, ref, i.Number, rejection.Reply())
	}
	if form.Answer == nil {
		return s.refuse(ctx, ref, i.Number, request.NothingToAsk("").Reply())
	}
	key, err := form.Answer.Key()
	if err != nil {
		return s.refuse(ctx, ref, i.Number, request.NothingToAsk("").Reply())
	}
	if form.Answer.Rule == ruleCoupling && form.Answer.Surface != nil {
		key = surfaceKey(key, form.Answer.Package)
	}
	pol, found, err := s.policy(ctx, i.Repo)
	if err != nil {
		return ReactionNone, err
	}
	if !found {
		return s.refuse(ctx, ref, i.Number, textNoPolicy)
	}
	if a, ok := deniedPair(pol, form.Answer.From, form.Answer.To); ok {
		return ReactionAnswered, s.closeWith(ctx, ref, i.Number, answeredReply(a))
	}

	req := records.Request{Key: key, Reason: form.Reason, Expires: form.Expires, Rule: form.Answer.Rule,
		From: form.Answer.From, To: form.Answer.To, Record: capRecord(form.Record), Numbers: records.Numbers{},
		AskedBy: i.Author, AskedAt: asker{i.Author, i.CreatedAt}.at()}
	if b := form.Answer.Balance; b != nil {
		req.Numbers.Balance = &records.Balance{Score: b.Value, Max: 10, Min: b.Min, Strength: b.Strength, Volatility: b.Volatility}
	}
	if surface := form.Answer.Surface; surface != nil && form.Answer.Rule == ruleCoupling {
		req.Surface = boundedSurface(surface.Public, surface.Model, form.Answer.Package)
	}
	if err := mark(ctx, s.store, i.Repo, i.Number, authorFlag); err != nil {
		return ReactionNone, err
	}
	other, err := put(ctx, s.store, i.Repo, i.Number, req)
	switch {
	case errors.Is(err, records.ErrExists) && other > 0 && other != i.Number:
		return ReactionAnswered, s.closeWith(ctx, ref, i.Number, duplicateReply(other))
	case err != nil:
		return ReactionNone, fmt.Errorf("requests: store request %d: %w", i.Number, err)
	}
	s.triage(ctx, ref, i.Number, pol.Owners)
	// Leave the author's original issue intact. The App posts the owner link as a reply.
	if err := records.Load(ctx, s.store, tenant(i.Repo), records.RequestKey(i.Repo.FullName, i.Number), &req); err != nil {
		return ReactionNone, err
	}
	if req.State == records.StateOpen {
		if err := s.link(ctx, i.Repo, i.Number); err != nil {
			return ReactionNone, err
		}
	}
	return ReactionFiled, nil
}

// closeWith posts note on an issue, then closes it.
func (s *Service) closeWith(ctx context.Context, ref api.RepoRef, issue int, note string) error {
	if err := s.post(ctx, ref, issue, note); err != nil {
		return fmt.Errorf("requests: note on issue %d: %w", issue, err)
	}
	if err := s.gh.CloseIssue(ctx, ref, issue); err != nil {
		return fmt.Errorf("requests: close issue %d: %w", issue, err)
	}
	return nil
}
