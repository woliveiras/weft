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
