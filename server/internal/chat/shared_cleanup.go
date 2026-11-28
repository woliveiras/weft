package chat

import (
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/woliveiras/weft/server/internal/environment"
	"github.com/woliveiras/weft/server/internal/storage"
)

const CleanSharedGenerations = "environment.cleanup_shared"

var generationID = regexp.MustCompile(`^shared_[a-z0-9]+$`)

func CleanupSelection(text string) ([]string, error) {
	ids := strings.Fields(text)
	if len(ids) == 0 || len(ids) > 100 {
		return nil, ErrInvalidPlan
	}
	seen := map[string]bool{}
	for _, id := range ids {
		if len(id) > 128 || !generationID.MatchString(id) || seen[id] {
			return nil, ErrInvalidPlan
		}
		seen[id] = true
	}
	return ids, nil
}

type CleanupGeneration struct {
	Revision string                   `json:"revision"`
	ID       string                   `json:"id"`
	Image    string                   `json:"image"`
	Caches   []environment.CacheMount `json:"caches,omitempty"`
}

func NewSharedCleanupReview(owner, session string, items []environment.CleanupItem, now time.Time) (*OperationReview, error) {
	if len(items) == 0 || len(items) > 100 {
		return nil, ErrInvalidPlan
	}
	selected := make([]CleanupGeneration, 0, len(items))
	for _, item := range items {
		if item.Error != "" || item.Missing || !item.Eligible || !generationID.MatchString(item.ID) || !shortLabel(item.Image) {
			return nil, ErrInvalidPlan
		}
		for _, c := range item.Caches {
			if !shortLabel(c.Volume) || !shortLabel(c.Path) {
				return nil, ErrInvalidPlan
			}
		}
		selected = append(selected, CleanupGeneration{Revision: item.ReviewRevision, ID: item.ID, Image: item.Image, Caches: item.Caches})
	}
	return newReview(owner, session, now, OperationReview{SharedCleanup: selected})
}

// RecordCleanupOutcome stores progress after each generation. If the process
// stops during a removal, the missing receipt stays unknown after reopen.
func (s Sessions) RecordCleanupOutcome(ctx context.Context, owner, id, operation, generation, result string) (*Session, error) {
	return s.update(ctx, owner, id, func(session *Session) (bool, error) {
		for i := range session.Messages {
			m := &session.Messages[i]
			r := m.Review
			if r == nil || r.ID != operation {
				continue
			}
			if r.State != ReviewApplying || len(r.SharedCleanup) <= len(r.CleanupResults) || r.SharedCleanup[len(r.CleanupResults)].ID != generation {
				return false, storage.ErrConflict
			}
			r.CleanupResults = append(r.CleanupResults, result)
			if len(r.CleanupResults) == len(r.SharedCleanup) {
				r.State = ReviewApplied
				for _, state := range r.CleanupResults {
					if state != "removed" {
						r.State = ReviewIncomplete
						break
					}
				}
				m.Unread = true
				session.LastActivity = time.Now().UTC()
			}
			return true, nil
		}
		return false, storage.ErrNotFound
	})
}
