package api

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"slices"
	"time"

	"github.com/woliveiras/weft/server/internal/agentcatalog"
	"github.com/woliveiras/weft/server/internal/chat"
	"github.com/woliveiras/weft/server/internal/config"
	"github.com/woliveiras/weft/server/internal/domain"
	"github.com/woliveiras/weft/server/internal/engine"
	"github.com/woliveiras/weft/server/internal/installation"
	"github.com/woliveiras/weft/server/internal/mcpconfig"
	"github.com/woliveiras/weft/server/internal/storage"
)

func (s *Server) reviewChatAdoption(ctx context.Context, actor Identity, sessionID string, plan chat.Plan) chat.Interpretation {
	out := chat.Interpretation{Plan: plan}
	if !actor.Role.Allows(config.RoleAdmin) {
		out.Text = "An administrator must change a workflow's catalog pin."
		return out
	}
	request := plan.Adoption
	source, err := s.findChatWorkflow(ctx, request.Workflow)
	if errors.Is(err, storage.ErrNotFound) {
		out.Text, out.Plan.Kind = "Which workflow should adopt the version? Enter its ID or unique name.", chat.Clarify
		return out
	}
	if err != nil {
		out.Text, out.Retryable = "Could not read the workflow. Retry the saved request.", true
		return out
	}
	sourceDigest := installation.Digest(source)
	adding := plan.Kind == chat.AddWorkflowAgent
	catalog := agentcatalog.Manager{Store: s.Store}
	var agent agentcatalog.Agent
	var node *domain.Node
	if adding {
		if source.Node(request.Node) != nil {
			out.Text, out.Plan.Kind = "That node ID is already in use. Choose a new node ID.", chat.Clarify
			return out
		}
		agent, err = findChatCatalogAgent(ctx, catalog, request.Agent)
		if errors.Is(err, storage.ErrNotFound) {
			out.Text, out.Plan.Kind = "Which catalog agent should be added? Enter its ID or unique name.", chat.Clarify
			return out
		}
		node = appendChatCatalogNode(source, request.Node, agent.ID)
	} else {
		node = source.Node(resolveChatControlNode(source, request.Node))
		if node == nil || node.Agent == nil {
			out.Text, out.Plan.Kind = "Which node with a pinned catalog agent should adopt this version?", chat.Clarify
			return out
		}
		agent, err = catalog.Get(ctx, node.Agent.ID)
		if errors.Is(err, storage.ErrNotFound) {
			out.Text, out.Destination = "Inspect the node's catalog binding in Workflows before changing the pin.", "workflows"
			return out
		}
	}
	if err != nil {
		out.Text, out.Retryable = "Could not read the catalog agent. Retry the saved request.", true
		return out
	}
	target, ok := selectChatAgentVersion(agent, request.Version)
	current, available := priorChatAgentVersion(agent, node.Agent.Version, adding)
	if !ok || !available {
		out.Text, out.Plan.Kind = "Enter a saved version number for the node's catalog agent.", chat.Clarify
		return out
	}
	if target.Version == current.Version {
		out.Text = "This node already uses that catalog version."
		return out
	}
	changes, err := chat.CatalogSettingChanges(current.Definition, target.Definition)
	if err != nil {
		out.Text, out.Destination = "The catalog differences could not be reviewed here. Inspect the versions in Workflows.", "workflows"
		return out
	}
	removed := chat.RemovedCatalogParameters(current.Definition, target.Definition)
	missing, err := chatPinInputs(node.Agent, target, request.Inputs, adding)
	if err != nil {
		out.Text, out.Plan.Kind = "Supply values only for missing required parameters on this node.", chat.Clarify
		if adding {
			out.Text = "Supply values only for parameters declared by this agent version."
		}
		return out
	}
	var effectiveReadOnly *bool
	if current.Definition.ReadOnly != target.Definition.ReadOnly {
		readOnly := node.Workspace.ReadOnly || target.Definition.ReadOnly
		effectiveReadOnly = &readOnly
	}
	review, err := chat.NewAgentAdoptionReview(actor.chatOwner, sessionID, chat.AgentAdoption{
		WorkflowID: source.Metadata.ID, NodeID: node.ID, WorkflowVersion: source.Metadata.Version,
		WorkflowCreated: source.Metadata.CreatedAt, WorkflowDigest: sourceDigest, NewNode: adding,
		AgentID: node.Agent.ID, CurrentVersion: current.Version, TargetVersion: target.Version,
		AgentDigest: installation.Digest(target.Definition), CurrentAgentDigest: installation.Digest(current.Definition),
		Before: current.Definition.Prompt, After: target.Definition.Prompt,
		Grants:   chat.CompareCatalogGrants(current.Definition.Tools, target.Definition.Tools),
		Settings: settingFields(changes), EffectiveReadOnly: effectiveReadOnly,
		RemovedParameters: removed, Missing: missing, Inputs: request.Inputs,
	}, time.Now())
	if err != nil {
		out.Text, out.Destination = "The complete change cannot be safely reviewed here. Compare the catalog versions in Workflows.", "workflows"
		return out
	}
	if len(missing) > 0 {
		out.Text, out.Review = "Review the changes. Supply the missing required values in a new adoption request to enable confirmation.", review
		return out
	}
	applyCatalogPin(node.Agent, target.Version, removed, request.Inputs)
	if err := s.Engine.ResolveAgentBindings(ctx, source); err != nil || !s.Engine.Validate(source).Valid {
		out.Text, out.Destination = "The new catalog version needs additional workflow configuration. Inspect the binding in Workflows.", "workflows"
		return out
	}
	out.Text, out.Review = "Review the version change for this workflow node.", review
	if adding {
		out.Text = "Review the new event-driven node and its catalog permissions. Channel connections are configured separately."
	}
	return out
}

func appendChatCatalogNode(g *domain.Graph, id, agent string) *domain.Node {
	g.Spec.Nodes = append(g.Spec.Nodes, domain.Node{ID: id, Agent: &domain.AgentBinding{ID: agent}, Loop: domain.LoopSpec{Mode: domain.LoopEvent}})
	return &g.Spec.Nodes[len(g.Spec.Nodes)-1]
}

func priorChatAgentVersion(a agentcatalog.Agent, version int, newNode bool) (agentcatalog.Version, bool) {
	if newNode {
		return agentcatalog.Version{}, version == 0
	}
	return catalogVersion(a, version)
}

func chatPinInputs(binding *domain.AgentBinding, version agentcatalog.Version, inputs []chat.CatalogParameterInput, newNode bool) ([]string, error) {
	if newNode {
		return chat.NewNodeCatalogInputs(version.Definition.Parameters, inputs)
	}
	return chat.MissingCatalogInputs(*binding, version.Definition.Parameters, inputs)
}

func catalogVersion(agent agentcatalog.Agent, version int) (agentcatalog.Version, bool) {
	if version < 1 || version > len(agent.Versions) || agent.Versions[version-1].Version != version {
		return agentcatalog.Version{}, false
	}
	return agent.Versions[version-1], true
}

// Earlier reviews carried no cumulative comparison. Honor only the changes
// those cards could show when they were created.
func adoptionParameterRemovals(current, target domain.AgentDefinition) ([]string, bool) {
	current.Prompt, target.Prompt = "", ""
	current.Tools, target.Tools = nil, nil
	oldParams, newParams := current.Parameters, target.Parameters
	current.Parameters, target.Parameters = nil, nil
	if !reflect.DeepEqual(current, target) {
		return nil, false
	}
	declared := make(map[string]bool, len(newParams))
	for _, p := range newParams {
		declared[p.Name] = true
	}
	var removed []string
	var retained []domain.AgentParameter
	for _, p := range oldParams {
		if declared[p.Name] {
			retained = append(retained, p)
		} else {
			removed = append(removed, p.Name)
		}
	}
	if !slices.Equal(retained, newParams) {
		return nil, false
	}
	slices.Sort(removed)
	return removed, true
}

func applyCatalogPin(binding *domain.AgentBinding, version int, removed []string, inputs []chat.CatalogParameterInput) {
	for _, name := range removed {
		delete(binding.Parameters, name)
	}
	if len(inputs) > 0 && binding.Parameters == nil {
		binding.Parameters = map[string]string{}
	}
	for _, p := range inputs {
		binding.Parameters[p.Name] = p.Value
	}
	binding.Version = version
}

func (s *Server) applyChatAdoption(ctx context.Context, actor Identity, sessionID string, review *chat.OperationReview) (*chat.Session, error) {
	p := review.Adoption
	finish := func(state string, version int) (*chat.Session, error) {
		saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()
		return s.chatStore().FinishReview(saveCtx, actor.chatOwner, sessionID, review.ID, state, version)
	}
	workflow, record, err := s.Engine.GetGraphDocument(ctx, p.WorkflowID, 0)
	if errors.Is(err, engine.ErrNotFound) {
		return finish(chat.ReviewConflict, 0)
	}
	if err != nil {
		return finish(chat.ReviewUnknown, 0)
	}
	node := workflow.Node(p.NodeID)
	if workflow.Metadata.Version != p.WorkflowVersion || record.Version != p.WorkflowVersion ||
		!workflow.Metadata.CreatedAt.Equal(p.WorkflowCreated) || installation.Digest(workflow) != p.WorkflowDigest {
		return finish(chat.ReviewConflict, 0)
	}
	if p.NewNode {
		if node != nil {
			return finish(chat.ReviewConflict, 0)
		}
		node = appendChatCatalogNode(workflow, p.NodeID, p.AgentID)
	} else if node == nil || node.Agent == nil || node.Agent.ID != p.AgentID || node.Agent.Version != p.CurrentVersion {
		return finish(chat.ReviewConflict, 0)
	}
	a, err := (agentcatalog.Manager{Store: s.Store}).Get(ctx, p.AgentID)
	if errors.Is(err, storage.ErrNotFound) {
		return finish(chat.ReviewConflict, 0)
	}
	if err != nil {
		return finish(chat.ReviewUnknown, 0)
	}
	newVersion, ok := catalogVersion(a, p.TargetVersion)
	oldVersion, available := priorChatAgentVersion(a, p.CurrentVersion, p.NewNode)
	if !ok || !available || installation.Digest(newVersion.Definition) != p.AgentDigest ||
		!reflect.DeepEqual(chat.CompareCatalogGrants(oldVersion.Definition.Tools, newVersion.Definition.Tools), p.Grants) {
		return finish(chat.ReviewConflict, 0)
	}
	removed := chat.RemovedCatalogParameters(oldVersion.Definition, newVersion.Definition)
	if !slices.Equal(removed, p.RemovedParameters) {
		return finish(chat.ReviewConflict, 0)
	}
	if p.CurrentAgentDigest == "" {
		if _, compatible := adoptionParameterRemovals(oldVersion.Definition, newVersion.Definition); !compatible {
			return finish(chat.ReviewConflict, 0)
		}
	} else if installation.Digest(oldVersion.Definition) != p.CurrentAgentDigest {
		return finish(chat.ReviewConflict, 0)
	}
	missing, err := chatPinInputs(node.Agent, newVersion, p.Inputs, p.NewNode)
	if err != nil || len(missing) > 0 || len(p.Missing) > 0 {
		return finish(chat.ReviewConflict, 0)
	}
	applyCatalogPin(node.Agent, p.TargetVersion, removed, p.Inputs)
	if err := s.validateEnvironmentOrigin(ctx, workflow); err != nil {
		return finish(chat.ReviewConflict, 0)
	}
	g, _, err := s.Engine.SaveReviewedGraph(ctx, workflow, p.WorkflowVersion, actor.Name,
		engine.GraphSaveReview{CreatedAt: p.WorkflowCreated, Operation: review.ID})
	if err == nil {
		return finish(chat.ReviewCreated, g.Metadata.Version)
	}
	readCtx, stop := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
	defer stop()
	if version, found, readErr := s.chatAdoptionReceipt(readCtx, review); readErr == nil && found {
		return finish(chat.ReviewCreated, version)
	}
	var invalid *engine.ValidationError
	if errors.Is(err, engine.ErrConflict) || errors.Is(err, mcpconfig.ErrInvalid) || errors.As(err, &invalid) {
		return finish(chat.ReviewConflict, 0)
	}
	return finish(chat.ReviewUnknown, 0)
}

func (s *Server) chatAdoptionReceipt(ctx context.Context, review *chat.OperationReview) (int, bool, error) {
	p := review.Adoption
	graph, record, err := s.Engine.GetGraphDocument(ctx, p.WorkflowID, 0)
	if errors.Is(err, engine.ErrNotFound) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	node := graph.Node(p.NodeID)
	found := record.ChangeOperation == review.ID && graph.Metadata.CreatedAt.Equal(p.WorkflowCreated) &&
		record.Version == graph.Metadata.Version && record.Version == p.WorkflowVersion+1 &&
		node != nil && node.Agent != nil && node.Agent.ID == p.AgentID && node.Agent.Version == p.TargetVersion
	return record.Version, found, nil
}

func settingFields(changes []chat.CatalogSettingChange) []string {
	if len(changes) == 0 {
		return nil
	}
	fields := make([]string, len(changes))
	for i, c := range changes {
		fields[i] = c.Field
	}
	return fields
}

func (s *Server) chatAdoptionSettings(w http.ResponseWriter, r *http.Request) error {
	actor, err := s.chatOwner(r)
	if err != nil {
		return err
	}
	session, err := s.chatStore().Get(r.Context(), actor.chatOwner, r.PathValue("chatID"))
	if err != nil {
		return chatError(err)
	}
	review := chatReviewByID(session, r.PathValue("operationID"))
	if review == nil || review.Adoption == nil || !actor.Role.Allows(review.DecisionRole()) {
		return storage.ErrNotFound
	}
	p := review.Adoption
	agent, err := (agentcatalog.Manager{Store: s.Store}).Get(r.Context(), p.AgentID)
	if err != nil {
		return err
	}
	before, bok := priorChatAgentVersion(agent, p.CurrentVersion, p.NewNode)
	after, aok := catalogVersion(agent, p.TargetVersion)
	if !bok || !aok || installation.Digest(before.Definition) != p.CurrentAgentDigest || installation.Digest(after.Definition) != p.AgentDigest {
		return storage.ErrConflict
	}
	changes, err := chat.CatalogSettingChanges(before.Definition, after.Definition)
	if err != nil || !slices.Equal(settingFields(changes), p.Settings) {
		return storage.ErrConflict
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, changes)
	return nil
}
