package chat

import (
	"slices"
	"strconv"
	"strings"

	"github.com/woliveiras/weft/server/internal/domain"
)

// Omitted scopes keep their previous values. An explicit empty list clears
// that axis and is shown in the resulting grant set before confirmation.
type CatalogGrantEdit struct {
	Action       string   `json:"action"`
	Name         string   `json:"name"`
	Paths        []string `json:"paths"`
	Commands     []string `json:"commands"`
	Hosts        []string `json:"hosts"`
	Repositories []string `json:"repositories"`
	Approval     string   `json:"approval"`
	RateLimit    string   `json:"rateLimit"`
}

func safeGrantValues(values []string) bool {
	for _, v := range values {
		if !shortLabel(v) || strings.TrimSpace(v) != v {
			return false
		}
	}
	return true
}

func (e CatalogGrantEdit) valid() bool {
	if !shortLabel(e.Name) || strings.TrimSpace(e.Name) != e.Name {
		return false
	}
	if e.Approval != "" && e.Approval != "required" && e.Approval != "optional" {
		return false
	}
	if e.RateLimit != "" {
		n, err := strconv.Atoi(e.RateLimit)
		if err != nil || n < 0 || strconv.Itoa(n) != e.RateLimit {
			return false
		}
	}
	hasFields := e.Paths != nil || e.Commands != nil || e.Hosts != nil || e.Repositories != nil || e.RateLimit != "" || e.Approval != ""
	return (e.Action == "add" || e.Action == "edit" && hasFields || e.Action == "remove" && !hasFields) &&
		safeGrantValues(e.Paths) && safeGrantValues(e.Commands) && safeGrantValues(e.Hosts) && safeGrantValues(e.Repositories)
}

// Apply changes only one uniquely named grant, preserving order and all
// restrictions the request omitted. Overlapping grants remain independently visible.
func (e CatalogGrantEdit) Apply(current []domain.ToolGrant) ([]domain.ToolGrant, error) {
	if !e.valid() {
		return nil, ErrInvalidPlan
	}
	index := -1
	for i, g := range current {
		if g.Name == e.Name {
			if index != -1 {
				return nil, ErrInvalidPlan
			}
			index = i
		}
	}
	if (index == -1) != (e.Action == "add") {
		return nil, ErrInvalidPlan
	}
	next := slices.Clone(current)
	if e.Action == "remove" {
		return slices.Delete(next, index, index+1), nil
	}
	if index == -1 {
		index = len(next)
		next = append(next, domain.ToolGrant{Name: e.Name})
	}
	g := &next[index]
	if e.Paths != nil {
		g.Paths = slices.Clone(e.Paths)
	}
	if e.Commands != nil {
		g.Commands = slices.Clone(e.Commands)
	}
	if e.Hosts != nil {
		g.Hosts = slices.Clone(e.Hosts)
	}
	if e.Repositories != nil {
		g.Repositories = slices.Clone(e.Repositories)
	}
	if e.Approval != "" {
		g.RequiresApproval = e.Approval == "required"
	}
	if e.RateLimit != "" {
		n, err := strconv.Atoi(e.RateLimit)
		if err != nil {
			return nil, ErrInvalidPlan
		}
		g.RateLimit = n
	}
	return next, nil
}

type CatalogGrantReview struct {
	Before []domain.ToolGrant `json:"before"`
	After  []domain.ToolGrant `json:"after"`
}

func sameGrant(a, b domain.ToolGrant) bool {
	return a.Name == b.Name && a.RequiresApproval == b.RequiresApproval && a.RateLimit == b.RateLimit &&
		slices.Equal(a.Paths, b.Paths) && slices.Equal(a.Commands, b.Commands) && slices.Equal(a.Hosts, b.Hosts) && slices.Equal(a.Repositories, b.Repositories)
}

func CompareCatalogGrants(before, after []domain.ToolGrant) *CatalogGrantReview {
	if slices.EqualFunc(before, after, sameGrant) {
		return nil
	}
	// Non-nil slices keep an empty grant list explicit on the wire.
	return &CatalogGrantReview{Before: append([]domain.ToolGrant{}, before...), After: append([]domain.ToolGrant{}, after...)}
}

func (r *CatalogGrantReview) valid() bool {
	if r == nil {
		return true
	}
	if r.Before == nil || r.After == nil || slices.EqualFunc(r.Before, r.After, sameGrant) {
		return false
	}
	for _, list := range [][]domain.ToolGrant{r.Before, r.After} {
		for _, g := range list {
			if !shortLabel(g.Name) || g.RateLimit < 0 || !safeGrantValues(g.Paths) || !safeGrantValues(g.Commands) || !safeGrantValues(g.Hosts) || !safeGrantValues(g.Repositories) {
				return false
			}
		}
	}
	return true
}
