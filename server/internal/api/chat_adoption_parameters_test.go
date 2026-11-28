package api

import (
	"slices"
	"testing"

	"github.com/woliveiras/weft/server/internal/domain"
)

func TestAdoptionParameterRemovals(t *testing.T) {
	kept := domain.AgentParameter{Name: "format", Default: "text"}
	old := domain.AgentDefinition{Parameters: []domain.AgentParameter{{Name: "topic"}, kept, {Name: "audience"}}}
	next := domain.AgentDefinition{Parameters: []domain.AgentParameter{kept}}
	removed, ok := adoptionParameterRemovals(old, next)
	if !ok || !slices.Equal(removed, []string{"audience", "topic"}) {
		t.Fatalf("reviewed removals %v, compatible %v", removed, ok)
	}
	for _, other := range []domain.AgentDefinition{
		{ReadOnly: true, Parameters: next.Parameters},
		{Parameters: []domain.AgentParameter{{Name: "format", Default: "json"}}},
		{Parameters: []domain.AgentParameter{kept, {Name: "new", Required: true}}},
	} {
		if _, ok := adoptionParameterRemovals(old, other); ok {
			t.Errorf("incompatible change accepted: %+v", other)
		}
	}
}
