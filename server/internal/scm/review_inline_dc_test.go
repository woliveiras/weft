package scm

import (
	"encoding/json"
	"testing"
)

func TestDataCenterPinnedLine(t *testing.T) {
	diff := `{"fromHash":"base","toHash":"head","truncated":false,"diffs":[{"source":{"components":["old"]},"destination":{"toString":"new"},"hunks":[{"segments":[{"type":"REMOVED","lines":[{"source":3}]},{"type":"ADDED","lines":[{"destination":5}]},{"type":"CONTEXT","lines":[{"destination":6}]}]}]}]}`
	for _, tc := range []struct {
		path, side, base string
		line             int
		valid            bool
	}{
		{"new", "RIGHT", "base", 5, true}, {"new", "LEFT", "base", 3, true}, {"new", "RIGHT", "other", 5, false}, {"old", "LEFT", "base", 3, false}, {"new", "LEFT", "base", 5, false}, {"new", "RIGHT", "base", 6, false},
	} {
		c := ReviewComment{Path: tc.path, Side: tc.side, Line: tc.line, Body: "selected"}
		a, ok := DataCenterCommentAnchor(diff, "head", tc.base, c)
		if ok != tc.valid || ok && a.SrcPath != "old" {
			t.Errorf("%+v: %v, %+v", tc, ok, a)
		}
	}
}

func TestDataCenterInlineReceipt(t *testing.T) {
	a := dcAnchor("head", "base", ReviewComment{Path: "dir/file", Side: "LEFT", Line: 2})
	var r dcInlineReceipt
	if err := json.Unmarshal([]byte(`{"id":2,"text":"marked","state":"OPEN","anchor":{"diffType":"RANGE","fromHash":"base","toHash":"head","fileType":"FROM","lineType":"REMOVED","line":2,"path":{"components":["dir","file"]}}}`), &r); err != nil {
		t.Fatal(err)
	}
	if !r.matches(a, "marked") || r.matches(a, "other") {
		t.Fatal("receipt identity")
	}
	for _, change := range []func(*dcInlineReceipt){
		func(v *dcInlineReceipt) { v.Anchor.FromHash = "wrong" }, func(v *dcInlineReceipt) { v.Anchor.ToHash = "wrong" }, func(v *dcInlineReceipt) { v.Anchor.Line++ }, func(v *dcInlineReceipt) { v.Anchor.Path = "other" }, func(v *dcInlineReceipt) { v.Pending = true }, func(v *dcInlineReceipt) { v.State = "PENDING" },
	} {
		v := r
		change(&v)
		if v.matches(a, "marked") {
			t.Fatal("incorrect receipt matched", v)
		}
	}
}
