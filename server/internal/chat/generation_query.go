package chat

import (
	"encoding/json"

	"github.com/woliveiras/weft/server/internal/environment"
	"github.com/woliveiras/weft/server/internal/llm"
)

const ListSharedGenerations = "list_shared_generations"

var generationFilters = []operationArgument{
	optionalArgument("status", "Return generations in this state. Omit to inspect all states.", "eligible", "in_use", "unavailable"),
	optionalArgument("after", "Continue the same filter after the generation ID returned in nextAfter."),
}

func GenerationQuerySchema() llm.ToolSchema {
	params, _ := json.Marshal(operationObjectSchema(generationFilters))
	return llm.ToolSchema{Name: ListSharedGenerations, Description: "Discover registered shared environment generations and their current cleanup eligibility. Read-only. Rows counted in unverified could not be checked. Report that uncertainty. Use the same filter and nextAfter for additional pages. Cleanup requires separate selection and review.", Parameters: params}
}

type GenerationQuery struct {
	Status string
	After  string
}

func ParseGenerationQuery(raw json.RawMessage) (GenerationQuery, error) {
	var q GenerationQuery
	if _, err := decodeOperationArguments(raw, generationFilters); err != nil {
		return q, err
	}
	if err := json.Unmarshal(raw, &q); err != nil || q.After != "" && (len(q.After) > 128 || !generationID.MatchString(q.After)) {
		return q, ErrInvalidPlan
	}
	return q, nil
}

type GenerationRow struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}
type GenerationPage struct {
	Items      []GenerationRow `json:"items"`
	Total      int             `json:"total"`
	Unverified int             `json:"unverified"`
	NextAfter  string          `json:"nextAfter,omitempty"`
}

// The native dry run returns generation IDs in ascending order. Only IDs and
// confirmed eligibility enter the model context, including for partial failures.
func (q GenerationQuery) Observe(items []environment.CleanupItem) (GenerationPage, error) {
	page := GenerationPage{Items: []GenerationRow{}}
	for _, item := range items {
		if !generationID.MatchString(item.ID) || len(item.ID) > 128 {
			return GenerationPage{}, ErrReadUnavailable
		}
		if item.Removed || item.Missing {
			continue
		}
		state := "unavailable"
		if item.Error == "" && !item.Changed {
			switch {
			case len(item.UsedBy) > 0:
				state = "in_use"
			case item.Eligible:
				state = "eligible"
			}
		}
		if state == "unavailable" {
			page.Unverified++
		}
		if q.Status != "" && state != q.Status {
			continue
		}
		page.Total++
		if item.ID <= q.After {
			continue
		}
		if len(page.Items) == InspectionLimit {
			page.NextAfter = page.Items[InspectionLimit-1].ID
			continue
		}
		page.Items = append(page.Items, GenerationRow{ID: item.ID, Status: state})
	}
	return page, nil
}
