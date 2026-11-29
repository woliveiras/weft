package chat

import (
	"encoding/json"
	"net/url"
	"slices"
	"strings"

	"github.com/woliveiras/weft/server/internal/domain"
	"github.com/woliveiras/weft/server/internal/installation"
)

// Values are returned only to the authenticated administrator viewing the
// review. The durable transcript stores the changed field names.
type CatalogSettingChange struct {
	Field  string `json:"field"`
	Before string `json:"before"`
	After  string `json:"after"`
}

func catalogSettings(d domain.AgentDefinition) (map[string]any, error) {
	data, err := json.Marshal(d)
	if err != nil {
		return nil, err
	}
	var fields map[string]any
	if err = json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	delete(fields, "prompt")
	delete(fields, "tools")
	fields["readOnly"] = d.ReadOnly
	// Compare individual environment keys even when an entire map appears.
	for _, section := range []string{"runtime", "isolation"} {
		obj, ok := fields[section].(map[string]any)
		if !ok {
			return nil, ErrInvalidPlan
		}
		if obj["env"] == nil {
			obj["env"] = map[string]any{}
		}
	}
	params := map[string]any{}
	order := []string{}
	for _, p := range d.Parameters {
		order = append(order, p.Name)
		params[p.Name] = installation.Map(p)
	}
	fields["parameters"] = params
	fields["parameterOrder"] = order
	return fields, nil
}

func settingDisplay(value any, protected bool) (string, error) {
	if value == nil {
		return "Not set", nil
	}
	if protected || !safeConfigTree(value) {
		return "Protected value", nil
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	if !safeText(string(raw), 16<<10) {
		return "Protected value", nil
	}
	return string(raw), nil
}

func CatalogSettingChanges(before, after domain.AgentDefinition) ([]CatalogSettingChange, error) {
	a, err := catalogSettings(before)
	if err != nil {
		return nil, err
	}
	b, err := catalogSettings(after)
	if err != nil {
		return nil, err
	}
	// Expand added/removed parameters into individual declaration fields.
	pa, pb := a["parameters"].(map[string]any), b["parameters"].(map[string]any)
	for name := range pa {
		if pb[name] == nil {
			pb[name] = map[string]any{}
		}
	}
	for name := range pb {
		if pa[name] == nil {
			pa[name] = map[string]any{}
		}
	}
	changes := []CatalogSettingChange{}
	for _, c := range installation.Diff(a, b) {
		path := strings.TrimPrefix(c.Path, "spec.")
		if !shortLabel(path) {
			return nil, ErrInvalidPlan
		}
		// Environment values and credential-bearing arguments stay private.
		protected := strings.Contains(path, ".env.") || !safeConfigTree(map[string]any{strings.TrimSuffix(path, ".default"): true})
		if path == "runtime.endpoint" {
			for _, raw := range []any{c.Before, c.After} {
				if address, ok := raw.(string); ok {
					u, err := url.Parse(address)
					if err != nil || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
						protected = true
					}
				}
			}
		}
		if path == "runtime.command" {
			for _, command := range []any{c.Before, c.After} {
				args, _ := command.([]any)
				for _, arg := range args {
					value, _ := arg.(string)
					if credentialPattern.MatchString(value + "=value") {
						protected = true
					}
				}
			}
		}

		left, err := settingDisplay(c.Before, protected)
		if err != nil {
			return nil, err
		}
		right, err := settingDisplay(c.After, protected)
		if err != nil {
			return nil, err
		}
		changes = append(changes, CatalogSettingChange{Field: path, Before: left, After: right})
	}
	return changes, nil
}

func RemovedCatalogParameters(current, target domain.AgentDefinition) []string {
	declared := map[string]bool{}
	for _, p := range target.Parameters {
		declared[p.Name] = true
	}
	var removed []string
	for _, p := range current.Parameters {
		if !declared[p.Name] {
			removed = append(removed, p.Name)
		}
	}
	slices.Sort(removed)
	return removed
}

type CatalogParameterInput struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

func validCatalogInputs(inputs []CatalogParameterInput) bool {
	seen := map[string]bool{}
	for _, p := range inputs {
		if !shortLabel(p.Name) || seen[p.Name] || strings.TrimSpace(p.Value) == "" || !safeConfigTree(map[string]any{p.Name: p.Value}) {
			return false
		}
		seen[p.Name] = true
	}
	return true
}

// Accept supplied values only for required parameters the existing binding and
// target declaration cannot already satisfy. Preserve all other local values.
func MissingCatalogInputs(binding domain.AgentBinding, params []domain.AgentParameter, inputs []CatalogParameterInput) ([]string, error) {
	return catalogInputs(binding, params, inputs, false)
}

// A new node can initialize any declared parameter. Existing pins retain their overrides.
func NewNodeCatalogInputs(params []domain.AgentParameter, inputs []CatalogParameterInput) ([]string, error) {
	return catalogInputs(domain.AgentBinding{}, params, inputs, true)
}

func catalogInputs(binding domain.AgentBinding, params []domain.AgentParameter, inputs []CatalogParameterInput, newNode bool) ([]string, error) {
	supplied := make(map[string]bool, len(inputs))
	for _, p := range inputs {
		supplied[p.Name] = true
	}
	var missing []string
	for _, p := range params {
		if newNode && supplied[p.Name] {
			delete(supplied, p.Name)
			continue
		}
		value, found := binding.Parameters[p.Name]
		if !found {
			value = p.Default
		}
		if !p.Required || strings.TrimSpace(value) != "" {
			continue
		}
		if supplied[p.Name] {
			delete(supplied, p.Name)
		} else {
			missing = append(missing, p.Name)
		}
	}
	if len(supplied) > 0 {
		return nil, ErrInvalidPlan
	}
	return missing, nil
}
