package api_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/woliveiras/weft/server/internal/chat"
	"github.com/woliveiras/weft/server/internal/domain"
	"github.com/woliveiras/weft/server/internal/llm"
)

func TestChatProtectedApprovalUsesNativeRoleAndPrivateEvidence(t *testing.T) {
	var target string
	e := newChatEval(t, func(q *llm.ChatRequest) (*llm.ChatResponse, error) {
		return evalTool("decide_approval", map[string]string{"approvalId": target, "approvalDecision": "reject"})
	})
	for _, kind := range []domain.ApprovalKind{domain.ApprovalTool, domain.ApprovalDelegation, domain.ApprovalEnvironment, domain.ApprovalTaskEnvironment} {
		t.Run(string(kind), func(t *testing.T) {
			a, err := e.app.API.Approvals.Create(t.Context(), &domain.Approval{Kind: kind, Title: "Fixture pending request", GraphID: "graph", Detail: json.RawMessage(`{"resource":"private-fixture-detail"}`)})
			if err != nil {
				t.Fatal(err)
			}
			target = a.ID
			role := operatorTok
			if kind == domain.ApprovalEnvironment || kind == domain.ApprovalTaskEnvironment {
				if denied := e.ask(t, "", operatorTok, "Reject pending request "+target+". "); denied.Messages[1].Review != nil {
					t.Fatal("operator received an admin decision")
				}
				role = adminTok
			}
			s := e.ask(t, "", role, "Reject pending request "+target+".")
			r := s.Messages[1].Review
			if r == nil || r.Approval == nil {
				t.Fatalf("no review: %+v", s.Messages)
			}
			raw, err := json.Marshal(s)
			if err != nil || strings.Contains(string(raw), "private-fixture-detail") {
				t.Fatal("raw evidence in transcript")
			}
			path := "/api/v1/chat/sessions/" + s.ID + "/operations/" + r.ID
			if c := call(t, e.srv, "GET", path+"/approval-detail", viewerTok, "", "", nil); c != 403 {
				t.Fatal(c)
			}
			var evidence struct{ Detail json.RawMessage }
			if c := call(t, e.srv, "GET", path+"/approval-detail", role, "", "", &evidence); c != 200 || !strings.Contains(string(evidence.Detail), "private-fixture-detail") {
				t.Fatal(c, string(evidence.Detail))
			}
			var result chat.Session
			body, _ := json.Marshal(map[string]string{"digest": r.Digest})
			if c := call(t, e.srv, "POST", path+"/confirm", role, "application/json", string(body), &result); c != 200 || result.Messages[1].Review.State != chat.ReviewApplied {
				t.Fatal(c, result.Messages)
			}
			saved, err := e.app.Store.GetApproval(t.Context(), target)
			if err != nil || saved.Status != domain.ApprovalRejected || saved.DecisionOperation != r.ID {
				t.Fatal(saved, err)
			}
			if c := call(t, e.srv, "GET", path+"/approval-detail", role, "", "", nil); c != 409 {
				t.Fatal(c)
			}
		})
	}
}
