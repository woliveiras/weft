package api_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/woliveiras/weft/server/internal/agentcatalog"
	"github.com/woliveiras/weft/server/internal/chat"
	"github.com/woliveiras/weft/server/internal/llm"
)

func TestChatGrantPublicationAndIndependentNodeAdoption(t *testing.T) {
	e := newChatEval(t, func(req *llm.ChatRequest) (*llm.ChatResponse, error) {
		if strings.Contains(req.Messages[len(req.Messages)-1].Content, "Adopt") {
			return evalTool("adopt_agent_version", map[string]string{"adoptWorkflow": "grant-review", "adoptNode": "worker", "adoptVersion": "2"})
		}
		return evalTool("publish_agent_version", map[string]any{"publishAgent": "reader", "grant": map[string]string{"action": "edit", "name": "filesystem.read", "approval": "required"}})
	})
	const agent = `{"id":"reader","definition":{"name":"Reader","prompt":"Read notes","runtime":{"kind":"native"},"tools":[{"name":"filesystem.read","paths":["docs/**"],"rateLimit":3},{"name":"git.read"}]}}`
	const graph = `{"metadata":{"id":"grant-review"},"spec":{"nodes":[{"id":"worker","agent":{"id":"reader","version":1},"localInstructions":"Keep notes."},{"id":"sibling","agent":{"id":"reader","version":1}}]}}`
	if code := call(t, e.srv, "POST", "/api/v1/agents", adminTok, "application/json", agent, nil); code != 201 {
		t.Fatal(code)
	}
	if code := call(t, e.srv, "POST", "/api/v1/graphs", adminTok, "application/json", graph, nil); code != 201 {
		t.Fatal(code)
	}
	confirm := func(s chat.Session) *chat.OperationReview {
		t.Helper()
		review := s.Messages[1].Review
		if review == nil {
			t.Fatalf("missing review: %+v", s.Messages)
		}
		var result chat.Session
		path := fmt.Sprintf("/api/v1/chat/sessions/%s/operations/%s/confirm", s.ID, review.ID)
		if status := call(t, e.srv, "POST", path, adminTok, "application/json", fmt.Sprintf(`{"digest":%q}`, review.Digest), &result); status != 200 {
			t.Fatal(status)
		}
		return result.Messages[1].Review
	}
	checkPins := func(version int) {
		t.Helper()
		g, err := e.app.Store.GetGraph(t.Context(), "grant-review", 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, n := range g.Spec.Nodes {
			want := 1
			if n.ID == "worker" {
				want = version
				if n.LocalInstructions != "Keep notes." {
					t.Fatal(n)
				}
			}
			if n.Agent.Version != want || len(n.Tools) != 2 || n.Tools[0].RequiresApproval != (want == 2) || n.Tools[0].RateLimit != 3 || strings.Join(n.Tools[0].Paths, "") != "docs/**" || n.Tools[1].Name != "git.read" {
				t.Fatalf("unexpected saved node: %+v", n)
			}
		}
	}
	const publish = "Publish a version of Reader requiring approval for filesystem.read."
	if s := e.ask(t, "", operatorTok, publish); s.Messages[1].Review != nil {
		t.Fatal("operator prepared publication")
	}
	stale := e.ask(t, "", adminTok, publish)
	pub := e.ask(t, "", adminTok, publish)
	if r := pub.Messages[1].Review; r == nil || r.Publication == nil || r.Publication.Grants == nil || !r.Publication.Grants.After[0].RequiresApproval || r.Publication.Grants.Before[0].RequiresApproval {
		t.Fatal(pub.Messages)
	}
	checkPins(1)
	for range 2 {
		if r := confirm(pub); r.State != chat.ReviewCreated || r.ResultVersion != 2 {
			t.Fatal(r)
		}
	}
	if r := confirm(stale); r.State != chat.ReviewConflict {
		t.Fatal(r)
	}
	saved, err := (agentcatalog.Manager{Store: e.app.Store}).Get(t.Context(), "reader")
	if err != nil || len(saved.Versions) != 2 || !saved.Versions[1].Definition.Tools[0].RequiresApproval || saved.Versions[0].Definition.Tools[0].RequiresApproval {
		t.Fatal(saved, err)
	}
	checkPins(1)
	const adopt = "Adopt version 2 on the worker in grant-review."
	if s := e.ask(t, "", operatorTok, adopt); s.Messages[1].Review != nil {
		t.Fatal("operator prepared adoption")
	}
	concurrent := e.ask(t, "", adminTok, adopt)
	selected := e.ask(t, "", adminTok, adopt)
	if r := selected.Messages[1].Review; r == nil || r.Adoption == nil || r.Adoption.Grants == nil || r.Adoption.NodeID != "worker" || r.Adoption.WorkflowVersion != 1 {
		t.Fatal(selected.Messages)
	}
	checkPins(1)
	for range 2 {
		if r := confirm(selected); r.State != chat.ReviewCreated || r.ResultVersion != 2 {
			t.Fatal(r)
		}
	}
	if r := confirm(concurrent); r.State != chat.ReviewConflict {
		t.Fatal(r)
	}
	checkPins(2)
}

func TestGrantPublicationStartsAtCatalogHeadAndAdoptionComparesActualPin(t *testing.T) {
	e := newChatEval(t, func(req *llm.ChatRequest) (*llm.ChatResponse, error) {
		msg := req.Messages[len(req.Messages)-1].Content
		if strings.HasPrefix(msg, "Adopt") {
			args := map[string]any{"adoptWorkflow": "pinned", "adoptNode": "reviewer", "adoptVersion": "3"}
			if strings.Contains(msg, "html") {
				args["adoptInputs"] = []map[string]string{{"name": "format", "value": "html"}}
			}
			return evalTool("adopt_agent_version", args)
		}
		return evalTool("publish_agent_version", map[string]any{"publishWorkflow": "pinned", "publishNode": "reviewer", "grant": map[string]string{"action": "edit", "name": "filesystem.read", "approval": "required"}})
	})
	const base = `{"id":"reader","definition":{"name":"Reader","description":"First generation","prompt":"Original instructions","runtime":{"kind":"native"},"tools":[{"name":"filesystem.read","paths":["docs/**"]}]}}`
	const next = `{"definition":{"name":"Reader","description":"Head-only description","prompt":"Inspect current notes","runtime":{"kind":"native"},"readOnly":true,"parameters":[{"name":"format","required":true}],"tools":[{"name":"filesystem.read","paths":["notes/**"]}]}}`
	if code := call(t, e.srv, "POST", "/api/v1/agents", adminTok, "application/json", base, nil); code != 201 {
		t.Fatal(code)
	}
	const graph = `{"metadata":{"id":"pinned"},"spec":{"nodes":[{"id":"reviewer","agent":{"id":"reader","version":1},"localInstructions":"Keep local settings"},{"id":"peer","agent":{"id":"reader","version":1}}]}}`
	if code := call(t, e.srv, "POST", "/api/v1/graphs", adminTok, "application/json", graph, nil); code != 201 {
		t.Fatal(code)
	}
	if code := callIfMatch(t, e.srv, "PUT", "/api/v1/agents/reader", adminTok, next, 1, nil); code != 200 {
		t.Fatal(code)
	}
	decide := func(s chat.Session, action string, want int) *chat.OperationReview {
		t.Helper()
		r := s.Messages[1].Review
		if r == nil {
			t.Fatalf("no review in %+v", s.Messages)
		}
		var result chat.Session
		code := call(t, e.srv, "POST", fmt.Sprintf("/api/v1/chat/sessions/%s/operations/%s/%s", s.ID, r.ID, action), adminTok, "application/json", fmt.Sprintf(`{"digest":%q}`, r.Digest), &result)
		if code != want {
			t.Fatalf("%s: %d", action, code)
		}
		if want != 200 {
			return nil
		}
		return result.Messages[1].Review
	}
	pub := e.ask(t, "", adminTok, "Require approval for filesystem.read on the reviewer node in pinned.")
	r := pub.Messages[1].Review
	if r == nil || r.Publication == nil || r.Publication.Source == nil || r.Publication.Source.PinnedVersion != 1 || r.Publication.PreviousVersion != 2 {
		t.Fatalf("source and head: %+v", r)
	}
	if result := decide(pub, "confirm", 200); result.ResultVersion != 3 {
		t.Fatal(result)
	}
	catalog, err := (agentcatalog.Manager{Store: e.app.Store}).Get(t.Context(), "reader")
	if err != nil || len(catalog.Versions) != 3 || catalog.Versions[2].Definition.Description != "Head-only description" || catalog.Versions[2].Definition.Tools[0].Paths[0] != "notes/**" {
		t.Fatal(catalog, err)
	}
	pending := e.ask(t, "", adminTok, "Adopt version 3.")
	comparison := pending.Messages[1].Review
	if comparison == nil || comparison.Adoption == nil || comparison.Adoption.CurrentVersion != 1 || len(comparison.Adoption.Missing) != 1 {
		t.Fatal(pending.Messages)
	}
	if got := comparison.Adoption.Grants; got == nil || got.Before[0].Paths[0] != "docs/**" || got.After[0].Paths[0] != "notes/**" {
		t.Fatal(got)
	}
	path := fmt.Sprintf("/api/v1/chat/sessions/%s/operations/%s/adoption-settings", pending.ID, comparison.ID)
	for _, role := range []string{operatorTok, viewerTok} {
		if status := call(t, e.srv, "GET", path, role, "", "", nil); status != 403 {
			t.Fatal(status)
		}
	}
	var diff []chat.CatalogSettingChange
	if status := call(t, e.srv, "GET", path, adminTok, "", "", &diff); status != 200 {
		t.Fatal(status)
	}
	found := false
	for _, c := range diff {
		if c.Field == "description" && c.Before == `"First generation"` && c.After == `"Head-only description"` {
			found = true
		}
	}
	if !found {
		t.Fatal(diff)
	}
	decide(pending, "confirm", 409)
	if r := decide(pending, "decline", 200); r.State != chat.ReviewDeclined {
		t.Fatal(r)
	}
	before, err := e.app.Store.GetGraph(t.Context(), "pinned", 0)
	if err != nil || before.Metadata.Version != 1 || before.Node("reviewer").Agent.Version != 1 {
		t.Fatal(before, err)
	}
	accepted := e.ask(t, "", adminTok, "Adopt version 3 with format html.")
	if r := decide(accepted, "confirm", 200); r.State != chat.ReviewCreated {
		t.Fatal(r)
	}
	after, err := e.app.Store.GetGraph(t.Context(), "pinned", 0)
	if err != nil {
		t.Fatal(err)
	}
	n := after.Node("reviewer")
	if n.Agent.Version != 3 || n.Agent.Parameters["format"] != "html" || n.LocalInstructions != "Keep local settings" || !n.Workspace.ReadOnly || after.Node("peer").Agent.Version != 1 {
		t.Fatalf("saved nodes: %+v", after.Spec.Nodes)
	}
}
