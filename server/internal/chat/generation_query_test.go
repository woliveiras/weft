package chat

import (
	"errors"
	"fmt"
	"testing"

	"github.com/woliveiras/weft/server/internal/environment"
)

func TestGenerationQueryPagesOnlyVerifiedCandidates(t *testing.T) {
	for _, raw := range []string{`{"status":"removed"}`, `{"remove":true}`, `{"after":"../next"}`, `{"after":"shared_one","after":"shared_two"}`} {
		if _, err := ParseGenerationQuery([]byte(raw)); !errors.Is(err, ErrInvalidPlan) {
			t.Fatalf("accepted %s: %v", raw, err)
		}
	}
	q, err := ParseGenerationQuery([]byte(`{"status":"eligible"}`))
	if err != nil {
		t.Fatal(err)
	}
	var items []environment.CleanupItem
	for i := 0; i <= InspectionLimit; i++ {
		items = append(items, environment.CleanupItem{ID: fmt.Sprintf("shared_%03d", i), Eligible: true})
	}
	items = append(items, environment.CleanupItem{ID: "shared_busy", UsedBy: []string{"a"}}, environment.CleanupItem{ID: "shared_failed", Eligible: true, Error: "private daemon error"}, environment.CleanupItem{ID: "shared_gone", Removed: true})
	first, err := q.Observe(items)
	if err != nil || len(first.Items) != InspectionLimit || first.Total != InspectionLimit+1 || first.Unverified != 1 || first.NextAfter != first.Items[InspectionLimit-1].ID {
		t.Fatalf("first: %+v %v", first, err)
	}
	q.After = first.NextAfter
	last, err := q.Observe(items)
	if err != nil || len(last.Items) != 1 || last.NextAfter != "" || last.Items[0].ID != items[InspectionLimit].ID {
		t.Fatalf("last: %+v %v", last, err)
	}
	q = GenerationQuery{Status: "unavailable"}
	unknown, err := q.Observe(items)
	if err != nil || len(unknown.Items) != 1 || unknown.Items[0] != (GenerationRow{ID: "shared_failed", Status: "unavailable"}) {
		t.Fatalf("unknown: %+v %v", unknown, err)
	}
	if _, err := q.Observe([]environment.CleanupItem{{ID: "unowned-image"}}); !errors.Is(err, ErrReadUnavailable) {
		t.Fatal(err)
	}
}
