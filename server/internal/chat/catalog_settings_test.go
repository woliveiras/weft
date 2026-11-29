package chat

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/woliveiras/weft/server/internal/domain"
	"github.com/woliveiras/weft/server/internal/llm"
)

func TestCatalogComparisonIncludesInterveningFieldsAndMasksPrivateValues(t *testing.T) {
	before := domain.AgentDefinition{Model: domain.ModelRef{Name: "original"}, Parameters: []domain.AgentParameter{{Name: "format", Default: "plain"}}}
	after := domain.AgentDefinition{
		Model: domain.ModelRef{Name: "new"}, ReadOnly: true, SkillIDs: domain.SkillSelection{},
		Runtime:    domain.RuntimeRef{Endpoint: "https://runtime.test/turn?sig=opaque-fixture", Command: []string{"agent", "--password", "opaque-fixture"}, Env: map[string]string{"OPTION": "opaque-fixture"}},
		Isolation:  domain.IsolationSpec{Env: map[string]string{"CACHE": "opaque-fixture"}},
		Parameters: []domain.AgentParameter{{Name: "format", Default: "json"}, {Name: "access_token", Default: "opaque-fixture"}},
	}
	diff, err := CatalogSettingChanges(before, after)
	if err != nil {
		t.Fatal(err)
	}
	fields := map[string]string{}
	for _, d := range diff {
		fields[d.Field] = d.After
	}
	for k, want := range map[string]string{"runtime.command": "Protected value", "runtime.endpoint": "Protected value", "runtime.env.OPTION": "Protected value", "isolation.env.CACHE": "Protected value", "parameters.access_token.default": "Protected value", "parameters.format.default": `"json"`, "model.name": `"new"`, "skillIds": "[]", "readOnly": "true"} {
		if fields[k] != want {
			t.Fatalf("%s: %q", k, fields[k])
		}
	}
	raw, _ := json.Marshal(diff)
	if strings.Contains(string(raw), "opaque-fixture") {
		t.Fatal("protected value escaped")
	}
}

func TestNodeSelectedGrantPublicationAndRequiredInputContracts(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		valid      bool
	}{
		{"publish_agent_version", `{"publishWorkflow":"docs","publishNode":"reader","grant":{"name":"git.read","action":"remove"}}`, true},
		{"publish_agent_version", `{"publishWorkflow":"docs","publishNode":"reader","publishAgent":"other","grant":{"name":"git.read","action":"remove"}}`, false},
		{"publish_agent_version", `{"publishNode":"reader","grant":{"name":"git.read","action":"remove"}}`, false},
		{"adopt_agent_version", `{"adoptWorkflow":"docs","adoptNode":"reader","adoptVersion":"3","adoptInputs":[{"name":"format","value":"html"}]}`, true},
		{"adopt_agent_version", `{"adoptWorkflow":"docs","adoptNode":"reader","adoptVersion":"3","adoptInputs":[{"name":"access_token","value":"private"}]}`, false},
	} {
		_, _, err := NativeOperationPlan(llm.ToolCall{Name: tc.name, Arguments: json.RawMessage(tc.body)})
		if (err == nil) != tc.valid {
			t.Fatalf("%s %v", tc.body, err)
		}
	}
	params := []domain.AgentParameter{{Name: "required", Required: true}, {Name: "saved", Required: true}, {Name: "default", Required: true, Default: "json"}}
	binding := domain.AgentBinding{Parameters: map[string]string{"saved": "local"}}
	if m, err := MissingCatalogInputs(binding, params, nil); err != nil || strings.Join(m, ",") != "required" {
		t.Fatal(m, err)
	}
	if _, err := MissingCatalogInputs(binding, params, []CatalogParameterInput{{Name: "saved", Value: "overwrite"}}); !errors.Is(err, ErrInvalidPlan) {
		t.Fatal("unrelated override accepted")
	}
}

func TestNewCatalogNodeParameterInputs(t *testing.T) {
	declaration := []domain.AgentParameter{{Name: "required", Required: true}, {Name: "optional", Default: "text"}}
	missing, err := NewNodeCatalogInputs(declaration, []CatalogParameterInput{{Name: "optional", Value: "markdown"}})
	if err != nil || strings.Join(missing, ",") != "required" {
		t.Fatal(missing, err)
	}
	if _, err := NewNodeCatalogInputs(declaration, []CatalogParameterInput{{Name: "unrecognized", Value: "markdown"}}); !errors.Is(err, ErrInvalidPlan) {
		t.Fatal(err)
	}
	for _, plan := range []string{
		`{"kind":"workflow.add_agent","adoptWorkflow":"docs","adoptNode":"reader","adoptVersion":"1"}`,
		`{"kind":"workflow.add_agent","adoptWorkflow":"docs","adoptNode":"Bad name","adoptVersion":"1","nodeCatalogAgent":"reviewer"}`,
		`{"kind":"workflow.adopt_agent","adoptWorkflow":"docs","adoptNode":"reader","adoptVersion":"1","nodeCatalogAgent":"reviewer"}`,
	} {
		if _, err := decodePlan(plan); !errors.Is(err, ErrInvalidPlan) {
			t.Fatal(plan, err)
		}
	}
}
