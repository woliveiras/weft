package chat

import "time"

const PublishAgent = "agent.publish"

type CatalogPublicationDraft struct {
	Grant        *CatalogGrantEdit
	Workflow     string
	Node         string
	Agent        string
	Instructions string
}

func (d CatalogPublicationDraft) valid() bool {
	if d.Workflow != "" || d.Node != "" {
		return d.Agent == "" && d.Instructions == "" && d.Grant != nil && d.Grant.valid() && shortLabel(d.Workflow) && shortLabel(d.Node)
	}
	if d.Grant != nil {
		return shortLabel(d.Agent) && d.Instructions == "" && d.Grant.valid()
	}
	return shortLabel(d.Agent) && d.Instructions != "" && safeText(d.Instructions, 3000)
}

type CatalogNodeSource struct {
	Workflow        string `json:"workflow"`
	Node            string `json:"node"`
	WorkflowVersion int    `json:"workflowVersion"`
	PinnedVersion   int    `json:"pinnedVersion"`
	WorkflowDigest  string `json:"workflowDigest"`
}

type CatalogPublication struct {
	Source           *CatalogNodeSource  `json:"source,omitempty"`
	ID               string              `json:"id"`
	Name             string              `json:"name"`
	PreviousVersion  int                 `json:"previousVersion"`
	Revision         int64               `json:"revision"`
	DefinitionDigest string              `json:"definitionDigest"`
	Before           string              `json:"before"`
	After            string              `json:"after"`
	Grants           *CatalogGrantReview `json:"grants,omitempty"`
}

func NewCatalogPublicationReview(owner, session string, publication CatalogPublication, now time.Time) (*OperationReview, error) {
	if src := publication.Source; src != nil && (publication.Grants == nil || !shortLabel(src.Workflow) || !shortLabel(src.Node) || src.WorkflowVersion < 1 || src.PinnedVersion < 1 || src.PinnedVersion > publication.PreviousVersion || src.WorkflowDigest == "") {
		return nil, ErrInvalidPlan
	}
	if !shortLabel(publication.ID) || !shortLabel(publication.Name) || publication.PreviousVersion < 1 ||
		publication.Revision < 1 || publication.DefinitionDigest == "" ||
		!safeText(publication.Before, 3000) || (publication.Grants == nil && publication.After == "") || !publication.Grants.valid() || (publication.Grants != nil && publication.Before != publication.After) || !safeText(publication.After, 3000) {
		return nil, ErrInvalidPlan
	}
	return newReview(owner, session, now, OperationReview{Publication: &publication})
}
