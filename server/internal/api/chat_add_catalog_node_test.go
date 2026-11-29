package api_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/woliveiras/weft/server/internal/chat"
	"github.com/woliveiras/weft/server/internal/llm"
)

func TestChatAddsOnePinnedCatalogNode(t *testing.T) {
	e := newChatEval(t, func(req *llm.ChatRequest) (*llm.ChatResponse, error) {
		return evalTool("add_workflow_agent", map[string]any{"adoptWorkflow": "editorial", "adoptNode": "reviewer", "adoptVersion": "1", "nodeCatalogAgent": "copy-editor", "adoptInputs": []map[string]string{{"name": "format", "value": "markdown"}}})
	})
	const agent = `{"id":"copy-editor","definition":{"name":"Copy editor","runtime":{"kind":"native"},"prompt":"Review pages","parameters":[{"name":"format","default":"text"}],"tools":[{"name":"git.read"}]}}`
	const graph = `{"metadata":{"id":"editorial"},"spec":{"nodes":[{"id":"existing","agent":{"id":"copy-editor","version":1},"localInstructions":"Keep this instruction"}],"channels":[{"id":"pages","type":"queue","to":["existing"]}]}}`
	if code := call(t, e.srv, "POST", "/api/v1/agents", adminTok, "application/json", agent, nil); code != 201 {
		t.Fatal(code)
	}
	if code := call(t, e.srv, "POST", "/api/v1/graphs", adminTok, "application/json", graph, nil); code != 201 {
		t.Fatal(code)
	}
	before, err := e.app.Store.GetGraph(t.Context(), "editorial", 0)
	if err != nil {
		t.Fatal(err)
	}
	const prompt = "Add a copy-editor node called reviewer to editorial using version 1 and markdown."
	if s := e.ask(t, "", operatorTok, prompt); s.Messages[1].Review != nil {
		t.Fatal("operator prepared an admin action")
	}
	first, stale := e.ask(t, "", adminTok, prompt), e.ask(t, "", adminTok, prompt)
	r := first.Messages[1].Review
	if r == nil || r.Adoption == nil || !r.Adoption.NewNode || r.Adoption.AgentID != "copy-editor" || r.Adoption.CurrentVersion != 0 || r.Adoption.Grants == nil {
		t.Fatal(first.Messages)
	}
	pending, err := e.app.Store.GetGraph(t.Context(), "editorial", 0)
	if err != nil || !reflect.DeepEqual(before, pending) {
		t.Fatal("preparation changed workflow", err)
	}
	confirm := func(session chat.Session, state string) {
		t.Helper()
		review := session.Messages[1].Review
		var result chat.Session
		path := fmt.Sprintf("/api/v1/chat/sessions/%s/operations/%s/confirm", session.ID, review.ID)
		if code := call(t, e.srv, "POST", path, adminTok, "application/json", fmt.Sprintf(`{"digest":%q}`, review.Digest), &result); code != 200 || result.Messages[1].Review.State != state {
			t.Fatal(code, result.Messages)
		}
	}
	confirm(first, chat.ReviewCreated)
	confirm(first, chat.ReviewCreated)
	confirm(stale, chat.ReviewConflict)
	saved, err := e.app.Store.GetGraph(t.Context(), "editorial", 0)
	if err != nil {
		t.Fatal(err)
	}
	node := saved.Node("reviewer")
	if node == nil || node.Agent == nil || node.Agent.Version != 1 || node.Agent.Parameters["format"] != "markdown" || node.Loop.Mode != "event" || len(node.Tools) != 1 || len(saved.Spec.Nodes) != 2 || saved.Metadata.Version != 2 || !reflect.DeepEqual(saved.Node("existing"), before.Node("existing")) || !reflect.DeepEqual(saved.Spec.Channels, before.Spec.Channels) {
		t.Fatalf("wrong graph after confirmation: %+v", saved)
	}
	if s := e.ask(t, "", adminTok, prompt); s.Messages[1].Review != nil {
		t.Fatal("existing node ID reused")
	}
}
