package scm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// dcDiffPath accepts the textual path and the component representation used
// by Data Center's structured diffs and comment receipts.
type dcDiffPath string

func (p *dcDiffPath) UnmarshalJSON(raw []byte) error {
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		*p = dcDiffPath(s)
		return nil
	}
	var obj struct {
		ToString   string
		Components []string
	}
	if err := json.Unmarshal(raw, &obj); err != nil {
		return err
	}
	joined := strings.Join(obj.Components, "/")
	if obj.ToString != "" {
		if joined != "" && joined != obj.ToString {
			return errors.New("SCM returned inconsistent file paths")
		}
		joined = obj.ToString
	}
	*p = dcDiffPath(joined)
	return nil
}

type dcLineAnchor struct {
	DiffType string     `json:"diffType"`
	FromHash string     `json:"fromHash"`
	ToHash   string     `json:"toHash"`
	Path     dcDiffPath `json:"path"`
	SrcPath  dcDiffPath `json:"srcPath,omitempty"`
	FileType string     `json:"fileType"`
	LineType string     `json:"lineType"`
	Line     int        `json:"line"`
}

func dcAnchor(head, base string, c ReviewComment) dcLineAnchor {
	a := dcLineAnchor{DiffType: "RANGE", FromHash: base, ToHash: head, Path: dcDiffPath(c.Path), Line: c.Line, FileType: "TO", LineType: "ADDED"}
	if c.Side == "LEFT" {
		a.FileType, a.LineType = "FROM", "REMOVED"
	}
	return a
}

// DataCenterCommentAnchor checks changed lines in the same structured diff
// the reviewer saw, including the old path required for moves and copies.
func DataCenterCommentAnchor(diff, head, base string, c ReviewComment) (dcLineAnchor, bool) {
	var d struct {
		FromHash, ToHash string
		Truncated        *bool
		Diffs            []struct {
			Source, Destination dcDiffPath
			Hunks               []struct {
				Segments []struct {
					Type  string
					Lines []struct{ Source, Destination int }
				}
			}
		}
	}
	a := dcAnchor(head, base, c)
	if !c.Valid() || json.Unmarshal([]byte(diff), &d) != nil || d.FromHash != base || d.ToHash != head || d.Truncated == nil || *d.Truncated {
		return a, false
	}
	for _, f := range d.Diffs {
		path := f.Destination
		if path == "" {
			path = f.Source
		}
		if path != a.Path {
			continue
		}
		for _, h := range f.Hunks {
			for _, seg := range h.Segments {
				if seg.Type != a.LineType {
					continue
				}
				for _, line := range seg.Lines {
					n := line.Destination
					if c.Side == "LEFT" {
						n = line.Source
					}
					if n == c.Line {
						if f.Source != path {
							a.SrcPath = f.Source
						}
						return a, true
					}
				}
			}
		}
	}
	return a, false
}

type dcInlineReceipt struct {
	ID          int64
	Text, State string
	Pending     bool
	Anchor      dcLineAnchor
}

func (r dcInlineReceipt) matches(anchor dcLineAnchor, body string) bool {
	return r.ID > 0 && !r.Pending && (r.State == "OPEN" || r.State == "RESOLVED") && r.Text == body &&
		r.Anchor.FromHash == anchor.FromHash && r.Anchor.ToHash == anchor.ToHash && r.Anchor.Path == anchor.Path &&
		r.Anchor.Line == anchor.Line && r.Anchor.FileType == anchor.FileType && r.Anchor.LineType == anchor.LineType && r.Anchor.DiffType == anchor.DiffType
}

func (b *bitbucketDC) writeInlineComment(ctx context.Context, number int, head, base string, c ReviewComment, body string) (int64, error) {
	diff, err := b.PullRequestDiff(ctx, ReviewSnapshot{Number: number, HeadSHA: head, BaseSHA: base})
	if err != nil {
		return 0, err
	}
	a, ok := DataCenterCommentAnchor(diff, head, base, c)
	if !ok {
		return 0, errors.New("line not present in the pinned diff")
	}
	var received dcInlineReceipt
	path := fmt.Sprintf("%s/pull-requests/%d/comments", b.path(), number)
	if err := b.http.do(ctx, "POST", path, map[string]any{"text": body, "anchor": a}, &received); err != nil {
		return 0, err
	}
	if !received.matches(a, body) {
		return 0, errors.New("SCM did not identify the published line comment")
	}
	return received.ID, nil
}

func (b *bitbucketDC) findInlineComment(ctx context.Context, number int, head, base string, c ReviewComment, body string) (int64, error) {
	a := dcAnchor(head, base, c)
	q := url.Values{"path": {c.Path}, "fromHash": {base}, "toHash": {head}, "diffType": {"RANGE"}, "limit": {"100"}}
	start := 0
	for page := 0; page < adapterPageLimit; page++ {
		q.Set("start", strconv.Itoa(start))
		path := fmt.Sprintf("%s/pull-requests/%d/comments?%s", b.path(), number, q.Encode())
		var result dcPage[dcInlineReceipt]
		if err := b.http.do(ctx, "GET", path, nil, &result); err != nil {
			return 0, err
		}
		next, err := result.next(start)
		if err != nil {
			return 0, err
		}
		for _, r := range result.Values {
			if r.matches(a, body) {
				return r.ID, nil
			}
		}
		if next < 0 {
			return 0, nil
		}
		start = next
	}
	return 0, errors.New("SCM comment search exceeded the page limit")
}
