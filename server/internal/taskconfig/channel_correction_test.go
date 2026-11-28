package taskconfig

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/woliveiras/weft/server/internal/domain"
)

func TestRoutePreservesDraftBindingsAndRequiresAnEligibleRecipient(t *testing.T) {
	var g domain.Graph
	if err := json.Unmarshal([]byte(`{"metadata":{"id":"flow","version":1},"spec":{"nodes":[{"id":"to"}],"channels":[{"id":"publish","to":["to"],"types":["edit.*"]}]}}`), &g); err != nil {
		t.Fatal(err)
	}
	d := Draft{Status: "draft", Input: Input{Title: "title", Request: "request", Outcome: "review", GraphID: "flow", GraphVersion: 1, NodeID: "from", ResultNodeID: "from", ChannelID: "old", MessageType: "request", PayloadJSON: `{"custom":1}`}}
	want := d.Input
	want.ChannelID, want.NodeID, want.MessageType, want.PayloadJSON = "publish", "to", "edit.ready", "{}"
	got, err := d.RoutedInput(&g, "publish", "edit.ready", "{}")
	if err != nil || !reflect.DeepEqual(got, want) || d.ChannelID != "old" {
		t.Fatalf("route: %+v, %v", got, err)
	}
	for _, tc := range []struct{ channel, kind, payload string }{{"other", "edit.ready", "{}"}, {"publish", "other", "{}"}, {"publish", "edit.ready", "invalid"}} {
		if _, err := d.RoutedInput(&g, tc.channel, tc.kind, tc.payload); err == nil {
			t.Fatal("accepted invalid route", tc)
		}
	}
	g.Channel("publish").When = "conditional"
	if _, err := d.RoutedInput(&g, "publish", "edit.ready", "{}"); err == nil {
		t.Fatal("accepted conditional channel")
	}
}
