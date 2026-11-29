package chat

import (
	"strconv"
	"time"
)

const AdoptAgentVersion = "workflow.adopt_agent"
const AddWorkflowAgent = "workflow.add_agent"

type AgentAdoptionDraft struct {
	Workflow string
	Agent    string
	Node     string
	Version  string
	Inputs   []CatalogParameterInput
}

func (d AgentAdoptionDraft) valid() bool {
	if !validCatalogInputs(d.Inputs) || !shortLabel(d.Workflow) || !shortLabel(d.Node) {
		return false
	}
	if d.Version == "latest" {
		return true
	}
	version, err := strconv.Atoi(d.Version)
	return err == nil && version > 0 && strconv.Itoa(version) == d.Version
}

type AgentAdoption struct {
	WorkflowID         string                  `json:"workflowId"`
	NodeID             string                  `json:"nodeId"`
	WorkflowVersion    int                     `json:"workflowVersion"`
	WorkflowCreated    time.Time               `json:"workflowCreated"`
	WorkflowDigest     string                  `json:"workflowDigest"`
	AgentID            string                  `json:"agentId"`
	NewNode            bool                    `json:"newNode,omitempty"`
	CurrentVersion     int                     `json:"currentVersion"`
	TargetVersion      int                     `json:"targetVersion"`
	AgentDigest        string                  `json:"agentDigest"`
	Before             string                  `json:"before"`
	After              string                  `json:"after"`
	CurrentAgentDigest string                  `json:"currentAgentDigest,omitempty"`
	Settings           []string                `json:"settings,omitempty"`
	Inputs             []CatalogParameterInput `json:"inputs,omitempty"`
	Missing            []string                `json:"missing,omitempty"`
	EffectiveReadOnly  *bool                   `json:"effectiveReadOnly,omitempty"`
	Grants             *CatalogGrantReview     `json:"grants,omitempty"`
	RemovedParameters  []string                `json:"removedParameters,omitempty"`
}

func NewAgentAdoptionReview(owner, session string, adoption AgentAdoption, now time.Time) (*OperationReview, error) {
	if !validCatalogInputs(adoption.Inputs) || !shortLabel(adoption.WorkflowID) || !shortLabel(adoption.NodeID) || !shortLabel(adoption.AgentID) ||
		adoption.WorkflowVersion < 1 || adoption.WorkflowCreated.IsZero() || adoption.WorkflowDigest == "" ||
		adoption.CurrentVersion < 0 || (adoption.CurrentVersion == 0) != adoption.NewNode || adoption.TargetVersion < 1 || adoption.CurrentVersion == adoption.TargetVersion ||
		!adoption.Grants.valid() || adoption.AgentDigest == "" || !safeText(adoption.Before, 3000) || !safeText(adoption.After, 3000) {
		return nil, ErrInvalidPlan
	}
	for index, name := range adoption.RemovedParameters {
		if !shortLabel(name) || (index > 0 && adoption.RemovedParameters[index-1] >= name) {
			return nil, ErrInvalidPlan
		}
	}
	return newReview(owner, session, now, OperationReview{Adoption: &adoption})
}
