package chat

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/woliveiras/weft/server/internal/domain"
	"github.com/woliveiras/weft/server/internal/llm"
)

func TestCatalogGrantPatchPreservesOmittedFields(t *testing.T) {
	grants := []domain.ToolGrant{{Name: "filesystem.read", Paths: []string{"docs/**"}, RateLimit: 3}, {Name: "git.read"}}
	for _, tc := range []struct {
		input string
		want  []domain.ToolGrant
	}{
		{`{"action":"edit","name":"filesystem.read","approval":"required"}`, []domain.ToolGrant{{Name: "filesystem.read", Paths: []string{"docs/**"}, RateLimit: 3, RequiresApproval: true}, {Name: "git.read"}}},
		{`{"action":"edit","name":"filesystem.read","paths":[],"rateLimit":"0"}`, []domain.ToolGrant{{Name: "filesystem.read"}, {Name: "git.read"}}},
		{`{"action":"remove","name":"filesystem.read"}`, []domain.ToolGrant{{Name: "git.read"}}},
		{`{"action":"add","name":"git.push","repositories":["docs"]}`, append(append([]domain.ToolGrant{}, grants...), domain.ToolGrant{Name: "git.push", Repositories: []string{"docs"}})},
	} {
		call := llm.ToolCall{Name: "publish_agent_version", Arguments: json.RawMessage(`{"publishAgent":"reader","grant":` + tc.input + `}`)}
		plan, ok, err := NativeOperationPlan(call)
		if err != nil || !ok || plan.Publication.Grant == nil {
			t.Fatalf("parse %s: %v", tc.input, err)
		}
		// A disambiguation can persist and reload the plan before review.
		raw, err := json.Marshal(plan)
		if err != nil {
			t.Fatal(err)
		}
		var persisted Plan
		if err = json.Unmarshal(raw, &persisted); err != nil {
			t.Fatal(err)
		}
		got, err := persisted.Publication.Grant.Apply(grants)
		if err != nil || CompareCatalogGrants(tc.want, got) != nil {
			t.Fatalf("%s: got %+v %v", tc.input, got, err)
		}
		if len(grants[0].Paths) != 1 || grants[0].RequiresApproval || grants[0].RateLimit != 3 {
			t.Fatal("mutated original grants")
		}
	}
	for _, raw := range []string{
		`{"publishAgent":"reader","sharedInstructions":"text","grant":{"action":"remove","name":"git.read"}}`,
		`{"publishAgent":"reader","grant":{"action":"remove","name":"git.read","approval":"optional"}}`,
		`{"publishAgent":"reader","grant":{"action":"edit","name":"git.read","rateLimit":"-2"}}`,
		`{"publishAgent":"reader","grant":{"action":"edit","name":"git.read","paths":null}}`,
		`{"publishAgent":"reader","grant":{"action":"add","name":"a","name":"b"}}`,
		`{"publishAgent":"reader","grant":{"action":"add","name":"git.read","force":true}}`,
	} {
		if _, _, err := NativeOperationPlan(llm.ToolCall{Name: "publish_agent_version", Arguments: json.RawMessage(raw)}); !errors.Is(err, ErrInvalidPlan) {
			t.Errorf("accepted %s", raw)
		}
	}
	for _, edit := range []CatalogGrantEdit{{Action: "add", Name: "git.read"}, {Action: "remove", Name: "missing"}, {Action: "edit", Name: "git.read", Approval: "required"}} {
		if _, err := edit.Apply(append(grants, grants[1])); !errors.Is(err, ErrInvalidPlan) {
			t.Errorf("ambiguous or missing grant accepted: %+v", edit)
		}
	}
}

func TestCatalogGrantReviewBindsBothScopes(t *testing.T) {
	before := []domain.ToolGrant{{Name: "filesystem.read", Paths: []string{"docs/**"}}}
	after := []domain.ToolGrant{{Name: "filesystem.read", Paths: []string{"docs/review/**"}}}
	scope := CompareCatalogGrants(before, after)
	now := time.Now()
	p := CatalogPublication{ID: "reader", Name: "Reader", PreviousVersion: 1, Revision: 1, DefinitionDigest: "revision", Grants: scope}
	r, err := NewCatalogPublicationReview("owner", "session", p, now)
	if err != nil {
		t.Fatal(err)
	}
	r.Publication.Grants.After[0].Paths = []string{"**"}
	if err = r.ValidateConfirmation("owner", "session", r.Digest, now); !errors.Is(err, ErrReviewMismatch) {
		t.Fatal("modified scope accepted")
	}
	p.Grants = CompareCatalogGrants(before, []domain.ToolGrant{{Name: "shell.exec", Commands: []string{"password=fixture-secret"}}})
	if _, err = NewCatalogPublicationReview("owner", "session", p, now); !errors.Is(err, ErrInvalidPlan) {
		t.Fatal("unsafe text accepted")
	}
	if compare := CompareCatalogGrants(before, before); compare != nil || !reflect.DeepEqual(before[0].Paths, []string{"docs/**"}) {
		t.Fatal("unchanged grants reported as a change")
	}
}
