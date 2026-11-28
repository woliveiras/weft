package api_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/woliveiras/weft/server/internal/chat"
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
