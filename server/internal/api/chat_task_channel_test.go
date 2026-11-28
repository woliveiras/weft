package api_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/woliveiras/weft/server/internal/chat"
	"github.com/woliveiras/weft/server/internal/llm"
	"github.com/woliveiras/weft/server/internal/taskconfig"
)

func TestChatChannelChoiceBindsOneRecipientAndPayload(t *testing.T) {
	const graph = `{"metadata":{"id":"chat-route"},"spec":{"nodes":[{"id":"first","runtime":{"kind":"echo"}},{"id":"second","runtime":{"kind":"echo"}}],"channels":[{"id":"in","to":["first"]},{"id":"out","to":["second"],"types":["next"]}]}}`
	var task string
	e := newChatEval(t, func(*llm.ChatRequest) (*llm.ChatResponse, error) {
		return evalTool("edit_task_draft", map[string]string{"task": task, "newInputChannel": "out", "newMessageType": "next"})
	})
	if code := call(t, e.srv, "POST", "/api/v1/graphs", adminTok, "application/json", graph, nil); code != 201 {
		t.Fatal(code)
	}
	for _, choice := range []string{"keep", "default", "replace"} {
		t.Run(choice, func(t *testing.T) {
			input := taskconfig.Input{Title: "Route", Request: "Review", Outcome: "review", GraphID: "chat-route", GraphVersion: 1, NodeID: "first", ResultNodeID: "first", ChannelID: "in", MessageType: "old", PayloadJSON: `{"original":1}`}
			body, err := json.Marshal(input)
			if err != nil {
				t.Fatal(err)
			}
			var d taskconfig.Draft
			if code := call(t, e.srv, "POST", "/api/v1/tasks", operatorTok, "application/json", string(body), &d); code != 201 {
				t.Fatal(code)
			}
			task = d.ID
			s := e.ask(t, "", operatorTok, "Route this draft to out with message type next.")
			r := s.Messages[len(s.Messages)-1].Review
			if r == nil || r.TaskCorrection == nil || r.TaskCorrection.Channel == nil {
				t.Fatalf("missing route: %+v", s.Messages)
			}
			path := "/api/v1/chat/sessions/" + s.ID + "/operations/" + r.ID
			post := func(endpoint, token string, doc any, want int) chat.Session {
				t.Helper()
				body, err := json.Marshal(doc)
				if err != nil {
					t.Fatal(err)
				}
				var got chat.Session
				if code := call(t, e.srv, "POST", path+endpoint, token, "application/json", string(body), &got); code != want {
					t.Fatalf("%s: %d, want %d", endpoint, code, want)
				}
				return got
			}
			original := map[string]string{"digest": r.Digest}
			post("/confirm", operatorTok, original, 409)
			request := map[string]string{"digest": r.Digest, "choice": "replace", "replacement": `{"password":"synthetic"}`}
			post("/channel-payload", operatorTok, request, 400)
			request["choice"] = choice
			delete(request, "replacement")
			expect := input.PayloadJSON
			switch choice {
			case "replace":
				expect = `{"replaced":true}`
				request["replacement"] = expect
			case "default":
				expect = d.DefaultChannelPayload()
			}
			post("/channel-payload", viewerTok, request, 403)
			chosen := post("/channel-payload", operatorTok, request, 200)
			review := chosen.Messages[1].Review
			if review.ID != r.ID || review.Digest == r.Digest || review.TaskCorrection.Channel.After != expect {
				t.Fatal("incorrect selected payload")
			}
			post("/confirm", operatorTok, original, 409)
			seal := map[string]string{"digest": review.Digest}
			for range 2 {
				got := post("/confirm", operatorTok, seal, 200)
				if got.Messages[1].Review.State != chat.ReviewApplied {
					t.Fatal(got.Messages[1].Review.State)
				}
			}
			var saved taskconfig.Draft
			if code := call(t, e.srv, "GET", fmt.Sprintf("/api/v1/tasks/%s", task), viewerTok, "", "", &saved); code != 200 || saved.NodeID != "second" || saved.ResultNodeID != "first" || saved.PayloadJSON != expect || saved.Revision != 2 || saved.Status != "draft" {
				t.Fatalf("persisted route: %d %+v", code, saved)
			}
		})
	}
}
