package requests

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"

	"github.com/coupling-dev/archfit-app/internal/gate/records"
	"github.com/coupling-dev/archfit-app/internal/github/api"
	"github.com/coupling-dev/archfit-app/internal/store"
)

// errNotOpen is a request that no longer covers its key: closed, or answered and out of the request index (its
// proposal was consumed, or its answer joined none). Nothing joins it.
var errNotOpen = errors.New("requests: the request is not open")

func tenant(r api.Repo) store.Tenant { return store.Tenant(r.InstallationID) }

// OpenIndex reads the requests of a repository that cover their key (open, or answered and waiting for their
// proposal to merge), by request key; a missing index is empty.
func OpenIndex(ctx context.Context, s store.Store, r api.Repo) (*records.Index, error) {
	x := &records.Index{Schema: records.SchemaRequestIndex}
	err := records.Load(ctx, s, tenant(r), records.RequestIndexKey(r.FullName), x)
	if errors.Is(err, records.ErrNoRecord) {
		return &records.Index{Schema: records.SchemaRequestIndex}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("requests: read the request index: %w", err)
	}
	return x, nil
}

// Wait records that pull waits on each request of ids, in the store only: the issue body is not edited, so an
// upload stays within its deadline. A request already listing pull is not written.
func Wait(ctx context.Context, s store.Store, r api.Repo, pull int, ids []int) error {
	for _, id := range ids {
		if _, _, _, err := join(ctx, s, r, id, pull, nil); err != nil && !errors.Is(err, errNotOpen) {
			return err
		}
	}
	return nil
}

// confirmation is what a pull request's verified result says of a request: its record and balance, which replace
// numbers "as reported" by the CLI, and the surface of a use past it, which the request keeps (mergeSurface).
type confirmation struct {
	record  string
	balance *records.Balance
	surface *records.Surface
}

// join adds pull to the waiting pull requests of request id, and confirms its numbers when they are as reported and
// c is set. The request is open, or answered and still in the request index: until its proposal is consumed it covers
// its key (gate/records Answer), so a pull request failing on that key waits on it, and the re-check after the consume
// finds it in Waiting. joined is true when pull was not waiting yet; changed when the record moved at all.
func join(ctx context.Context, s store.Store, r api.Repo, id, pull int, c *confirmation) (req records.Request, joined, changed bool, err error) {
	err = records.Indexed(ctx, s, tenant(r), records.RequestKey(r.FullName, id), records.RequestIndexKey(r.FullName),
		records.SchemaRequestIndex, func(cur []byte, x *records.Index) ([]byte, error) {
			req, joined, changed = records.Request{}, false, false
			if cur == nil {
				return nil, errNotOpen
			}
			if err := records.Decode(cur, &req); err != nil {
				return nil, err
			}
			if !covers(req, x, id) {
				return nil, errNotOpen
			}
			if !slices.Contains(req.Waiting, pull) {
				req.Waiting, joined, changed = append(req.Waiting, pull), true, true
			}
			if c != nil {
				var surfaced bool
				if req.Surface, surfaced = mergeSurface(req.Surface, c.surface, req.Numbers.Verified); surfaced {
					changed = true
				}
			}
			if c != nil && !req.Numbers.Verified {
				req.Numbers, req.Record, changed = records.Numbers{Verified: true, Balance: c.balance}, c.record, true
			}
			if !changed {
				return cur, nil
			}
			return records.Encode(&req)
		})
	if err != nil && !errors.Is(err, errNotOpen) {
		err = fmt.Errorf("requests: join request %d: %w", id, err)
	}
	return req, joined, changed, err
}

// covers reports whether request id still covers its key: open, or answered and still in the request index.
func covers(req records.Request, x *records.Index, id int) bool {
	switch req.State {
	case records.StateOpen:
		return true
	case records.StateAnswered:
		at, ok := x.Lookup(req.Key)
		return ok && at == strconv.Itoa(id)
	}
	return false
}

// listed records that the issue body of request id lists pulls.
func listed(ctx context.Context, s store.Store, r api.Repo, id int, pulls []int) error {
	key := records.RequestKey(r.FullName, id)
	err := store.Update(ctx, s, tenant(r), []string{key}, func(cur [][]byte) ([][]byte, error) {
		var req records.Request
		if cur[0] == nil {
			return cur, nil
		}
		if err := records.Decode(cur[0], &req); err != nil {
			return nil, err
		}
		changed := false
		for _, p := range pulls {
			if !slices.Contains(req.Listed, p) {
				req.Listed, changed = append(req.Listed, p), true
			}
		}
		if !changed {
			return cur, nil
		}
		raw, err := records.Encode(&req)
		return [][]byte{raw}, err
	})
	if err != nil {
		return fmt.Errorf("requests: record the pull requests request %d lists: %w", id, err)
	}
	return nil
}

// linked records that the issue body of request id carries the link to its App page.
func linked(ctx context.Context, s store.Store, r api.Repo, id int) error {
	key := records.RequestKey(r.FullName, id)
	err := store.Update(ctx, s, tenant(r), []string{key}, func(cur [][]byte) ([][]byte, error) {
		var req records.Request
		if cur[0] == nil {
			return cur, nil
		}
		if err := records.Decode(cur[0], &req); err != nil {
			return nil, err
		}
		if req.Linked {
			return cur, nil
		}
		req.Linked = true
		raw, err := records.Encode(&req)
		return [][]byte{raw}, err
	})
	if err != nil {
		return fmt.Errorf("requests: record that request %d is linked: %w", id, err)
	}
	return nil
}

// put keeps a new open request at the issue's number with its index entry, in one swap. The key held by another
// request is records.ErrExists, and the other's number is returned; the same request again is no change.
func put(ctx context.Context, s store.Store, r api.Repo, issue int, req records.Request) (other int, err error) {
	req.State = records.StateOpen
	err = records.Indexed(ctx, s, tenant(r), records.RequestKey(r.FullName, issue), records.RequestIndexKey(r.FullName),
		records.SchemaRequestIndex, func(cur []byte, x *records.Index) ([]byte, error) {
			if err := x.Add(req.Key, strconv.Itoa(issue)); err != nil {
				id, _ := x.Lookup(req.Key)
				other, _ = strconv.Atoi(id)
				return nil, err
			}
			if cur != nil {
				return cur, nil
			}
			return records.Encode(&req)
		})
	return other, err
}

// PullClosed removes a closed pull request from the pull index and drops its held request line; its pull record
// stays. A reopened pull request is indexed again by its next upload.
func PullClosed(ctx context.Context, s store.Store, r api.Repo, pull int) error {
	if err := (&Service{store: s}).dropHeld(ctx, r, pull); err != nil {
		return err
	}
	entry := records.PullEntry(pull)
	err := records.Indexed(ctx, s, tenant(r), records.PullKey(r.FullName, pull), records.PullIndexKey(r.FullName),
		records.SchemaPullIndex, func(cur []byte, x *records.Index) ([]byte, error) {
			x.Remove(entry)
			return cur, nil
		})
	if err != nil {
		return fmt.Errorf("requests: drop pull request %d from the pull index: %w", pull, err)
	}
	return nil
}
