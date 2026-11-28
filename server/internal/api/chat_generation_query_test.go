package api_test

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/woliveiras/weft/server/internal/api"
	"github.com/woliveiras/weft/server/internal/chat"
	"github.com/woliveiras/weft/server/internal/config"
	"github.com/woliveiras/weft/server/internal/llm"
)

func TestChatSharedGenerationInventoryUsesAdminDryRun(t *testing.T) {
	e := newChatEval(t, func(req *llm.ChatRequest) (*llm.ChatResponse, error) {
		msg := req.Messages[len(req.Messages)-1]
		if msg.Role == llm.RoleUser {
			// Submit even when the restricted tool was omitted from this role's catalog.
			return evalTool(chat.ListSharedGenerations, map[string]string{})
		}
		return &llm.ChatResponse{Message: llm.ChatMessage{Role: llm.RoleAssistant, Content: msg.Content}}, nil
	})
	ask := func(token string) chat.Message {
		s := e.ask(t, "", token, "List shared cleanup candidates.")
		return s.Messages[len(s.Messages)-1]
	}
	var p chat.GenerationPage
	msg := ask(adminTok)
	if msg.Destination != "resources" || msg.Review != nil || json.Unmarshal([]byte(msg.Text), &p) != nil || p.Items == nil || p.Total != 0 {
		t.Fatalf("admin dry run: %+v", msg)
	}
	deps := e.app.API.Deps
	auth, err := api.NewAuthenticator(config.Auth{Tokens: []config.Token{{Name: "admin", Token: operatorTok, Role: config.RoleOperator}}})
	if err != nil {
		t.Fatal(err)
	}
	deps.Auth = auth
	lower := httptest.NewServer(api.New(deps).Handler())
	defer lower.Close()
	var reopened chat.Session
	if status := call(t, lower, "GET", "/api/v1/chat/sessions/"+strings.TrimPrefix(msg.ID, "reply-"), operatorTok, "", "", &reopened); status != 200 || len(reopened.Messages) != 2 || !strings.Contains(reopened.Messages[1].Text, "Administrator access") || reopened.Messages[1].Destination != "" {
		t.Fatalf("restricted saved read: %d %+v", status, reopened)
	}
	for _, role := range []string{operatorTok, viewerTok} {
		denied := ask(role)
		if denied.Destination == "resources" || strings.Contains(denied.Text, `"items"`) {
			t.Fatalf("restricted data exposed: %+v", denied)
		}
	}
	if err := e.app.Store.KVPut(t.Context(), "environment-generations-v1", "shared_broken", []byte("{")); err != nil {
		t.Fatal(err)
	}
	if failed := ask(adminTok); strings.Contains(failed.Text, `"total"`) || failed.Destination == "resources" {
		t.Fatalf("failed read returned inventory: %+v", failed)
	}
}
