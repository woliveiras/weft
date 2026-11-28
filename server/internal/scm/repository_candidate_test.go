package scm

import (
	"testing"

	"github.com/woliveiras/weft/server/internal/workspace"
)

func TestAutomaticCandidateIncludesEveryCheckout(t *testing.T) {
	state := map[string]workspace.RepositoryState{"a": {Head: "one"}, "b": {Head: "two"}}
	first, err := AutomaticCandidate(state)
	if err != nil {
		t.Fatal(err)
	}
	reordered := map[string]workspace.RepositoryState{"b": state["b"], "a": state["a"]}
	next, err := AutomaticCandidate(reordered)
	if err != nil || first != next {
		t.Fatal("order changed the candidate", err)
	}
	state["b"] = workspace.RepositoryState{Head: "three"}
	changed, err := AutomaticCandidate(state)
	if err != nil || changed == first {
		t.Fatal("sibling change did not invalidate the candidate", err)
	}
}
