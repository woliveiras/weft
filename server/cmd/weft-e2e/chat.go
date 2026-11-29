//go:build e2e

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/woliveiras/weft/server/internal/chat"
	"github.com/woliveiras/weft/server/internal/llm"
)

// These scripted model replies exercise the real API, worker and store.
// An unexpected prompt is a fixture error so a test cannot pass by echoing it.
func consoleFixtureResponse(request *llm.ChatRequest) (*llm.ChatResponse, error) {
	if len(request.Messages) == 0 {
		return nil, errors.New("missing Chat fixture input")
	}
	last := request.Messages[len(request.Messages)-1]
	if last.Role == llm.RoleTool && last.Name == chat.ListSharedGenerations {
		var observed chat.GenerationPage
		if err := json.Unmarshal([]byte(last.Content), &observed); err != nil {
			return nil, err
		}
		var rows []string
		for _, item := range observed.Items {
			rows = append(rows, item.ID+" · "+item.Status)
		}
		return &llm.ChatResponse{Message: llm.ChatMessage{Role: llm.RoleAssistant, Content: strings.Join(rows, "\n")}}, nil
	}
	if last.Role == llm.RoleTool && last.Name == "query_tasks" {
		var observation chat.TaskQueryResult
		if err := json.Unmarshal([]byte(last.Content), &observation); err != nil {
			return nil, err
		}
		if observation.Mode != "count" || observation.Status != "succeeded" {
			return nil, errors.New("unexpected task query in browser fixture")
		}
		return &llm.ChatResponse{Message: llm.ChatMessage{Role: llm.RoleAssistant, Content: fmt.Sprintf("Tarefas concluídas com sucesso: **%d**.", observation.Total)}}, nil
	}
	if last.Role != llm.RoleUser {
		return nil, errors.New("expected a Chat fixture user message")
	}
	if taskID, ok := strings.CutPrefix(last.Content, "Me de o link para a task "); ok {
		arguments, err := json.Marshal(map[string]string{"task": taskID, "taskView": "link"})
		if err != nil {
			return nil, err
		}
		return &llm.ChatResponse{Message: llm.ChatMessage{Role: llm.RoleAssistant, ToolCalls: []llm.ToolCall{{
			ID: "task-link-fixture", Name: "inspect_task", Arguments: arguments,
		}}}}, nil
	}
	var toolName, arguments string
	switch last.Content {
	case "Quantas tarefas foram finalizadas com sucesso?":
		return &llm.ChatResponse{Message: llm.ChatMessage{Role: llm.RoleAssistant, ToolCalls: []llm.ToolCall{{
			ID: "query-fixture", Name: "query_tasks", Arguments: json.RawMessage(`{"mode":"count","status":"succeeded","title":"Tarefas concluídas"}`),
		}}}}, nil
	case "Open the session detail fixture.":
		toolName, arguments = "open_console_page", `{"destination":"agents","title":"Review the registered workflows and retained evidence for the quarterly editorial release across multiple repositories"}`
	case "Draft a comparison of the registered chat project.":
		toolName, arguments = "create_task_draft", `{"taskTitle":"Compare registered project","workflow":"draft-project-fixture","request":"Compare the examples.","outcome":"understand","repositories":[{"project":"Draft repository fixture","alias":"examples"}]}`
	case "Replace the docs checkout on the PR checkout swap draft with PR Replacement docs connection=swap-replacement branch=release/docs":
		toolName, arguments = "edit_task_draft", `{"task":"PR checkout swap draft","checkoutAlias":"docs","replacementProject":"PR Replacement docs"}`
	case "Replace the docs checkout on the checkout swap draft with Replacement docs.":
		toolName, arguments = "edit_task_draft", `{"task":"Checkout swap draft","checkoutAlias":"docs","replacementProject":"Replacement docs"}`
	case "Start the repository checklist task.":
		toolName, arguments = "start_task", `{"task":"Repository checklist fixture"}`
	case "Start the prepared release sandbox task.":
		toolName, arguments = "start_task", `{"task":"Release sandbox fixture"}`
	case "Prepare the release sandbox task environment.":
		toolName, arguments = "prepare_task_environment", `{"task":"Release sandbox fixture"}`
	case "Build the environment for the shared build workflow.":
		toolName, arguments = "prepare_workflow_environment", `{"environmentWorkflow":"chat-shared-build","title":"Build shared environment"}`
	case "Reject the release notes tool request.":
		toolName, arguments = "decide_approval", `{"approvalId":"apr_reviewtool","approvalDecision":"reject"}`
	case "Which shared generations can I clean?":
		toolName, arguments = chat.ListSharedGenerations, `{"status":"eligible"}`
	case "Clean shared_reviewone and shared_reviewtwo.":
		toolName, arguments = "clean_shared_generations", `{"generationIds":"shared_reviewone shared_reviewtwo"}`
	case "Route the release draft to the publishing queue.":
		toolName, arguments = "edit_task_draft", `{"task":"Routable release draft","newInputChannel":"publish","newMessageType":"release.publish"}`
	case "Replace the editorial payload with a JSON object setting section to release.":
		toolName, arguments = "edit_task_draft", `{"task":"Editorial payload fixture","newPayloadJson":"{\"section\":\"release\"}"}`
	case "Correct the release checklist draft to review dates.":
		toolName, arguments = "edit_task_draft", `{"task":"Correctable release checklist","newRequest":"Review the release dates."}`
	case "Set the task budget to two dollars with an eighty percent warning.":
		toolName, arguments = "plan_installation", `{"document":"apiVersion: weft.io/v1\nkind: CostPolicy\nmetadata: {name: installation}\nspec: {taskRunBudgetMicros: 2000000, warningPercent: 80}","title":"Review task budget"}`
	case "Tell replica zero of the reader in the guidance sample to summarize the warnings on its next turn.":
		toolName, arguments = "guide_workflow_node", `{"guideWorkflow":"guidance-sample","guideNode":"reader","guideReplica":"0","guidance":"Summarize the warnings.","title":"Guide the reader"}`
	case "Set local instructions for reader in instruction-sample to review test changes.":
		toolName, arguments = "edit_workflow_instructions", `{"instructionWorkflow":"instruction-sample","instructionNode":"reader","localInstructions":"Review test changes.","title":"Review workflow instructions"}`
	case "Revise o PR 418 em TEAM/dc-repo.":
		toolName, arguments = "analyze_pull_request", `{"prNumber":"418","prRepository":"TEAM/dc-repo","title":"Review a pull request"}`
	case "Revise o PR 418.", "Revise o PR 418 em team/repo.":
		toolName, arguments = "analyze_pull_request", `{"prNumber":"418","title":"Review a pull request"}`
	case "Open the connections list for OAuth setup.":
		toolName, arguments = "open_console_page", `{"destination":"connections","title":"Set up a connection"}`
	case "Create an editorial skill for checking release notes.":
		toolName, arguments = "manage_skill", `{"skillAction":"create","skillId":"editorial-notes","skillTitle":"Editorial notes","skillBody":"Check the release notes for dates.","title":"Prepare an editorial skill"}`
	case "Where can I inspect the model budget?":
		toolName, arguments = "open_console_page", `{"destination":"budgets","title":"Inspect model budget"}`
	case "Let me know when the release notes review is complete.":
		toolName, arguments = "watch_task", `{"task":"Release notes for Chat fixture","title":"Follow release notes"}`
	case "Show me the current state of the release notes review.":
		toolName, arguments = "inspect_task", `{"task":"Release notes for Chat fixture","title":"Inspect release notes"}`
	case "Follow the documentation check until it finishes.":
		toolName, arguments = "watch_task", `{"task":"Documentation check for Chat fixture","title":"Follow documentation check"}`
	case "Prepare a new catalog agent for review.\nGuide reader should summarize release notes.":
		toolName, arguments = "create_catalog_agent", `{"agentId":"guide-reader","agentName":"Guide reader","instructions":"Summarize release notes.","title":"Create guide reader"}`
	case "Create a reusable agent called Release reader to summarize release notes.":
		toolName, arguments = "create_catalog_agent", `{"agentId":"release-reader","agentName":"Release reader","instructions":"Summarize release notes.","title":"Create release reader"}`
	case "Create a workflow named Editorial check using version one of the Editorial reader.":
		toolName, arguments = "create_workflow", `{"workflowId":"editorial-check","workflowName":"Editorial check","agent":"editorial-reader","agentVersion":"1","title":"Prepare editorial workflow"}`
	case "Create a draft task on Editorial check to summarize the style notes.":
		toolName, arguments = "create_task_draft", `{"taskTitle":"Summarize style notes","workflow":"editorial-check","workflowVersion":"1","request":"Summarize the style notes.","outcome":"understand","title":"Prepare an editorial task"}`
	case "Start the saved archive review task.":
		toolName, arguments = "start_task", `{"task":"Archive review task fixture","title":"Start archive review"}`
	case "Approve the pending input of the editorial gate task.":
		toolName, arguments = "decide_approval", `{"task":"Editorial gate task fixture","approvalDecision":"approve","title":"Review editorial gate"}`
	case "Follow the cancellation test task.":
		toolName, arguments = "watch_task", `{"task":"Cancellation fixture task","title":"Follow cancellation fixture"}`
	case "Cancel the running cancellation test task.":
		toolName, arguments = "cancel_task", `{"task":"Cancellation fixture task"}`
	case "Use Assisted for the profile selection fixture.":
		toolName, arguments = "set_task_authorization", `{"task":"Profile selection fixture","taskAuthorizationMode":"assisted","title":"Review task profile"}`
	case "Set the editorial authorization task to workspace access.":
		toolName, arguments = "set_task_authorization", `{"task":"Editorial authorization task fixture","taskAuthorizationMode":"workspace","title":"Review editorial task authorization"}`
	case "Raise the current allowance for the budget report task to 2.004005 USD.":
		toolName, arguments = "raise_current_budget", `{"budgetScope":"run","budgetTarget":"Budget report task fixture","budgetAmount":"2.004005","budgetCurrency":"USD","title":"Review budget report allowance"}`
	case "Set three fixed replicas for reader in chat-scale-fixed.":
		toolName, arguments = "scale_workflow_node", `{"scaleWorkflow":"chat-scale-fixed","scaleNode":"reader","scaleSize":"3","scaleMode":"fixed","title":"Review fixed replicas"}`
	case "Set the reader autoscale maximum to two in chat-scale-auto.":
		toolName, arguments = "scale_workflow_node", `{"scaleWorkflow":"chat-scale-auto","scaleNode":"reader","scaleSize":"2","scaleMode":"autoscale","title":"Review autoscale ceiling"}`
	case "Pause future issue intake for Chat issue intake fixture.":
		toolName, arguments = "control_trigger", `{"triggerTarget":"Chat issue intake fixture","triggerAction":"pause","title":"Review issue intake pause"}`
	case "Resume future issue intake for Chat issue intake fixture.":
		toolName, arguments = "control_trigger", `{"triggerTarget":"Chat issue intake fixture","triggerAction":"resume"}`
	case "Start the publication workflow.":
		toolName, arguments = "control_workflow", `{"controlWorkflow":"chat-publication","controlAction":"start","title":"Control publication workflow"}`
	case "Pause new turns for the reviewer node in the publication workflow.":
		toolName, arguments = "control_workflow", `{"controlWorkflow":"chat-publication","controlNode":"reviewer","controlAction":"pause"}`
	case "Prepare a retry of my failed documentation task.":
		toolName, arguments = "retry_task", `{"task":"Failed documentation task fixture","title":"Retry documentation task"}`
	case "Add catalog-reader-e2e version 1 as the reviewer node in chat-add-node.":
		toolName, arguments = "add_workflow_agent", `{"adoptWorkflow":"chat-add-node","adoptNode":"reviewer","nodeCatalogAgent":"catalog-reader-e2e","adoptVersion":"1"}`
	case "Require approval for git.read on the node just added.":
		found := false
		for _, m := range request.Messages {
			if m.Role == llm.RoleAssistant && strings.Contains(m.Content, "workflow chat-add-node at version 2 with node reviewer pinned to catalog agent catalog-reader-e2e at version 1.") {
				found = true
			}
		}
		if !found {
			return nil, errors.New("missing confirmed new node in Chat history")
		}
		toolName, arguments = "publish_agent_version", `{"publishWorkflow":"chat-add-node","publishNode":"reviewer","grant":{"action":"edit","name":"git.read","approval":"required"}}`
	case "Adopt version 2 on reviewer in chat-add-node.":
		toolName, arguments = "adopt_agent_version", `{"adoptWorkflow":"chat-add-node","adoptNode":"reviewer","adoptVersion":"2"}`
	case "Require approval for filesystem.read on reviewer in lagging-workflow.":
		toolName, arguments = "publish_agent_version", `{"publishWorkflow":"lagging-workflow","publishNode":"reviewer","grant":{"action":"edit","name":"filesystem.read","approval":"required"}}`
	case "Review adoption of that version on that node.":
		found := false
		for _, message := range request.Messages {
			if message.Role == llm.RoleAssistant && strings.Contains(message.Content, "catalog agent lagging-catalog at version 3") && strings.Contains(message.Content, "workflow was lagging-workflow, node reviewer") {
				found = true
			}
		}
		if !found {
			return nil, errors.New("missing published version and selected node in verified context")
		}
		toolName, arguments = "adopt_agent_version", `{"adoptWorkflow":"lagging-workflow","adoptNode":"reviewer","adoptVersion":"3"}`
	case "Require per-call approval for filesystem.read on Permission reader.":
		toolName, arguments = "publish_agent_version", `{"publishAgent":"permission-reader","grant":{"name":"filesystem.read","action":"edit","approval":"required"}}`
	case "Adopt version 2 of Permission reader on reviewer in permission-review.":
		toolName, arguments = "adopt_agent_version", `{"adoptWorkflow":"permission-review","adoptNode":"reviewer","adoptVersion":"2"}`
	case "Publish new shared instructions for Publishing reader to check revised notes.":
		toolName, arguments = "publish_agent_version", `{"publishAgent":"publishing-reader","sharedInstructions":"Check the revised notes.","title":"Publish shared reader instructions"}`
	case "Adopt the latest version for the reader node in chat-pinned-reader.":
		toolName, arguments = "adopt_agent_version", `{"adoptWorkflow":"chat-pinned-reader","adoptNode":"reader","adoptVersion":"latest"}`
	case "Adopt version two for the reader node in chat-pinned-reader.":
		toolName, arguments = "adopt_agent_version", `{"adoptWorkflow":"chat-pinned-reader","adoptNode":"reader","adoptVersion":"2"}`
	default:
		id, ok := strings.CutPrefix(last.Content, "Cancel just the delegated execution ")
		if !ok {
			return nil, errors.New("unknown Chat fixture request")
		}
		toolName, arguments = "cancel_execution", fmt.Sprintf(`{"executionId":%q,"executionScope":"child"}`, id)
	}
	return &llm.ChatResponse{
		Message: llm.ChatMessage{Role: llm.RoleAssistant, ToolCalls: []llm.ToolCall{{
			ID: "operation-fixture", Name: toolName, Arguments: json.RawMessage(arguments),
		}}},
		Usage: llm.Usage{InputTokens: 24, OutputTokens: 18},
	}, nil
}
