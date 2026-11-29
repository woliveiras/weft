package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/woliveiras/weft/server/internal/chat"
	"github.com/woliveiras/weft/server/internal/cost"
	"github.com/woliveiras/weft/server/internal/domain"
	"github.com/woliveiras/weft/server/internal/llm"
	"github.com/woliveiras/weft/server/internal/observability"
	"github.com/woliveiras/weft/server/internal/storage"
	"github.com/woliveiras/weft/server/internal/taskconfig"
	"github.com/woliveiras/weft/server/internal/tools"
)

type chatSubmission struct {
	RequestID string `json:"requestId"`
	Text      string `json:"text"`
}

type chatSessionSummary struct {
	ID           string    `json:"id"`
	Title        string    `json:"title"`
	LastActivity time.Time `json:"lastActivity"`
	Running      int       `json:"running"`
	Unread       int       `json:"unread"`
	Success      int       `json:"unreadSuccess"`
	Fail         int       `json:"unreadFailure"`
	Cancel       int       `json:"unreadCancellation"`
	Decisions    int       `json:"decisions"`
	Unknown      int       `json:"unknown"`
}

var errChatIndexUnavailable = errors.New("Chat history is temporarily unavailable")

func (s *Server) chatOwner(r *http.Request) (Identity, error) {
	identity := identityFrom(r.Context())
	if identity.chatOwner == "" {
		return Identity{}, fmt.Errorf("%w: Chat needs an unambiguous installation identity", tools.ErrDenied)
	}
	if s.ChatIndexErr != nil {
		return Identity{}, errChatIndexUnavailable
	}
	return identity, nil
}

func chatError(err error) error {
	switch {
	case errors.Is(err, chat.ErrInvalidID), errors.Is(err, chat.ErrInvalidMessage), errors.Is(err, chat.ErrMessageLimit):
		return badRequest("%s", err)
	default:
		return err
	}
}

func (s *Server) chatStore() chat.Sessions {
	return chat.Sessions{Store: s.Store}
}

func (s *Server) listChats(w http.ResponseWriter, r *http.Request) error {
	actor, err := s.chatOwner(r)
	if err != nil {
		return err
	}
	archived := r.URL.Query().Get("archived") == "true"
	store := s.chatStore()
	page, err := store.List(r.Context(), actor.chatOwner, archived, r.URL.Query().Get("after"))
	if err != nil {
		return chatError(err)
	}
	items := make([]chatSessionSummary, 0, len(page.Items))
	now := time.Now()
	for _, summary := range page.Items {
		running, unknown := summary.Running, summary.Unknown
		if !summary.RequestActiveUntil.IsZero() {
			if now.Before(summary.RequestActiveUntil) {
				running++
			} else {
				unknown++
			}
		}
		decisions, err := store.DecisionCount(r.Context(), actor.chatOwner, summary, actor.Role, now)
		if err != nil {
			return chatError(err)
		}
		items = append(items, chatSessionSummary{
			ID: summary.ID, Title: summary.Title, LastActivity: summary.LastActivity, Running: running,
			Unread: summary.Unread, Success: summary.UnreadSuccess, Fail: summary.UnreadFailure, Cancel: summary.UnreadCancellation,
			Decisions: decisions, Unknown: unknown,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items": items, "shared": actor.chatOwner == sharedChatOwner, "next": page.Next, "archivedUnread": page.ArchivedUnread,
	})
	return nil
}

func (s *Server) getChat(w http.ResponseWriter, r *http.Request) error {
	actor, err := s.chatOwner(r)
	if err != nil {
		return err
	}
	session, err := s.chatStore().Reconcile(r.Context(), actor.chatOwner, r.PathValue("chatID"), s.observeChatTask)
	if err != nil {
		return chatError(err)
	}
	session, err = s.reconcileChatReviews(r.Context(), actor.chatOwner, session)
	if err != nil {
		return chatError(err)
	}
	writeChatSession(w, actor, session)
	return nil
}

func (s *Server) submitChat(w http.ResponseWriter, r *http.Request) error {
	actor, err := s.chatOwner(r)
	if err != nil {
		return err
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 12<<10))
	decoder.DisallowUnknownFields()
	var input chatSubmission
	if err = decoder.Decode(&input); err != nil || decoder.Decode(new(any)) != io.EOF {
		return badRequest("expected one chat request")
	}
	store := s.chatStore()
	id := r.PathValue("chatID")
	if id == "" {
		id = input.RequestID
		if err := s.validatePickerDraft(r.Context(), actor, input); err != nil {
			return err
		}
		_, _, err = store.Create(r.Context(), actor.chatOwner, id, input.Text)
	} else {
		_, err = store.Append(r.Context(), actor.chatOwner, id, input.RequestID, input.Text)
	}
	if err != nil {
		return chatError(err)
	}
	return s.interpretChat(w, r, actor, id, input.RequestID, false)
}

func (s *Server) retryChat(w http.ResponseWriter, r *http.Request) error {
	actor, err := s.chatOwner(r)
	if err != nil {
		return err
	}
	return s.interpretChat(w, r, actor, r.PathValue("chatID"), r.PathValue("requestID"), true)
}

func (s *Server) interpretChat(w http.ResponseWriter, r *http.Request, actor Identity, id, requestID string, retry bool) error {
	store := s.chatStore()
	session, claim, err := store.ClaimInterpretation(r.Context(), actor.chatOwner, id, requestID, retry)
	if err != nil {
		return chatError(err)
	}
	if !claim.IsZero() {
		ctx, cancel := context.WithTimeout(r.Context(), 50*time.Second)
		defer cancel()
		visibleSession := chatSessionForRole(actor, session)
		history := visibleSession.Context(requestID)
		var answer chat.Interpretation
		directive := ""
		lastInput := ""
		if len(history) > 0 {
			lastInput = history[len(history)-1].Content
			directive = chat.ExplicitReviewDirective(lastInput)
		}
		if selected, ok := chat.PickerCommand(lastInput); ok {
			answer = s.exactPickerReply(ctx, actor, selected)
		} else if find, ok := chat.ExplicitFind(lastInput); ok {
			answer = find
			if find.Plan.Kind == chat.FindResource {
				answer = s.resolveChatPlan(ctx, actor, id, find.Plan)
			}
		} else if choice, ok := s.answerChatChoice(ctx, actor, session, requestID, lastInput); ok {
			answer = choice
		} else if strings.TrimSpace(lastInput) == "/export" {
			answer = chat.ManualHandoff(chat.Plan{Kind: chat.OpenManual, Destination: "configuration-export", Title: "Export configuration"}, actor.Role)
		} else if explicit, ok := chat.ExplicitInspection(lastInput); ok {
			answer = explicit
			if explicit.Plan.Kind == chat.InspectConsole || explicit.Plan.Kind == chat.InspectExecution {
				answer = s.resolveChatPlan(ctx, actor, id, explicit.Plan)
			}
		} else if directive != "" {
			answer, err = s.decideChatReviewFromText(ctx, actor, session, directive)
			if err != nil {
				answer = chat.Interpretation{Text: "The review decision could not be read. Inspect the existing review before trying again."}
			}
		} else {
			var callErr error
			var modelRevision int64
			turn, modelErr := s.ChatTurn(ctx, history, s.chatReadTools(actor), func(ctx context.Context, req *llm.ChatRequest) (*llm.ChatResponse, error) {
				operation := "chat_interpretation"
				if req.Messages[len(req.Messages)-1].Role == llm.RoleTool {
					operation = "chat_answer"
				}
				response, err := s.callTurnModel(ctx, actor, req, operation, &modelRevision)
				callErr = err
				return response, err
			})
			if modelErr != nil {
				answer = chatRecovery(modelErr, callErr)
			} else if turn.Text != "" {
				answer = turn
			} else {
				plan := turn.Plan
				plan, clarification := groundChatPRPlan(plan, lastInput, requestID, session, actor)
				if plan.Kind == chat.CorrectTask && plan.CheckoutAlias != "" {
					plan.DeliveryConnection, plan.DeliveryBranch, clarification = checkoutDestinationChoice(lastInput)
				}
				if plan.Kind == chat.InspectTask && plan.TaskView == chat.TaskLinkView && !chat.MatchesTaskLinkTarget(lastInput, plan.Task, visibleSession.PriorTaskLinkTarget(requestID)) {
					clarification = "Which task should I link? Enter the exact ID of one task."
				}
				if clarification != "" {
					answer = chat.Interpretation{Plan: chat.Plan{Kind: chat.Clarify, Title: plan.Title}, Text: clarification}
				} else {
					answer = s.resolveChatPlan(ctx, actor, id, plan)
				}
			}
		}
		saveCtx, finish := context.WithTimeout(context.WithoutCancel(r.Context()), 5*time.Second)
		defer finish()
		session, err = store.FinishInterpretation(saveCtx, actor.chatOwner, id, requestID, claim, answer)
		if err != nil {
			return chatError(err)
		}
	}
	writeChatSession(w, actor, session)
	return nil
}

func (s *Server) callChatModel(ctx context.Context, actor Identity, req *llm.ChatRequest, operation string) (*llm.ChatResponse, error) {
	return s.callTurnModel(ctx, actor, req, operation, nil)
}

func (s *Server) callTurnModel(ctx context.Context, actor Identity, req *llm.ChatRequest, operation string, revision *int64) (_ *llm.ChatResponse, retErr error) {
	ctx, finish := observeChatOperation(ctx, operation)
	defer func() { finish(retErr) }()
	settings, err := s.readChatModel(ctx)
	if err != nil || settings.Status != "configured" {
		return nil, chat.ErrModelUnavailable
	}
	if revision != nil {
		if *revision != 0 && settings.Revision != *revision {
			return nil, chat.ErrModelUnavailable
		}
		*revision = settings.Revision
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !s.chatInference.acquire(actor.chatOwner) {
		return nil, tools.ErrRateLimited
	}
	defer s.chatInference.release(actor.chatOwner)
	req.Model = settings.Model.Name
	// Use a correlation reference distinct from task executions and transcript IDs.
	req.Metadata = map[string]string{"execution": domain.NewID("chat"), "operation": operation}
	provider := settings.Model.Provider
	typ := s.Models.Type(provider)
	prices := cost.Prices{Store: s.Store}
	budgets := cost.Budgets{Store: s.Store, Bus: s.Bus}
	reservation, err := budgets.Reserve(ctx, cost.Target{User: actor.Name, Execution: req.Metadata["execution"]},
		func(ctx context.Context) (cost.Catalogue, error) {
			catalogue, _, err := prices.Get(ctx)
			return catalogue, err
		}, provider, typ, req)
	if err != nil {
		return nil, err
	}
	if ctx.Err() != nil {
		return nil, errors.Join(ctx.Err(), reservation.Release(context.WithoutCancel(ctx)))
	}
	response, err := s.Models.ChatExplicit(ctx, provider, req)
	saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	if settleErr := reservation.Settle(saveCtx, response); settleErr != nil {
		return nil, settleErr
	}
	return response, err
}

func (s *Server) resolveChatPlan(ctx context.Context, actor Identity, sessionID string, plan chat.Plan) chat.Interpretation {
	if plan.Kind == chat.InspectTask && plan.TaskView == chat.TaskLinkView {
		return s.linkChatTask(ctx, actor, plan)
	}
	return s.discoverChatPlan(ctx, actor, sessionID, plan)
}

func (s *Server) dispatchChatPlan(ctx context.Context, actor Identity, sessionID string, plan chat.Plan) chat.Interpretation {
	reply := chat.Interpretation{Plan: plan}
	switch plan.Kind {
	case chat.AnalyzePR:
		return s.reviewChatPR(ctx, actor, sessionID, plan)
	case chat.CancelExecution:
		return s.reviewChatExecutionCancel(ctx, actor, sessionID, plan)
	case chat.InspectExecution:
		return s.inspectChatExecution(ctx, plan)
	case chat.InspectConsole:
		return s.inspectChatConsole(ctx, actor, plan)
	case chat.SaveSkill:
		return s.reviewChatSkill(ctx, actor, sessionID, plan)
	case chat.EditInstructions:
		return s.reviewChatInstructions(ctx, actor, sessionID, plan)
	case chat.GuideNode:
		return s.reviewChatGuidance(ctx, actor, sessionID, plan)
	case chat.PlanInstallation:
		return s.reviewChatInstallation(ctx, actor, sessionID, plan)
	case chat.OpenManual:
		return chat.ManualHandoff(plan, actor.Role)
	case chat.Clarify:
		reply.Text = plan.Question
	case chat.Unsupported:
		reply.Text = "Chat can inspect or follow a task or propose a catalog agent or workflow. Use the console navigation for other operations."
	case chat.CreateAgent:
		return s.reviewChatAgent(ctx, actor, sessionID, plan)
	case chat.PublishAgent:
		return s.reviewChatCatalogPublication(ctx, actor, sessionID, plan)
	case chat.AdoptAgentVersion, chat.AddWorkflowAgent:
		return s.reviewChatAdoption(ctx, actor, sessionID, plan)
	case chat.CreateWorkflow:
		return s.reviewChatWorkflow(ctx, actor, sessionID, plan)
	case chat.PrepareTaskEnvironment:
		return s.reviewChatEnvironment(ctx, actor, sessionID, plan)
	case chat.CleanSharedGenerations:
		return s.reviewChatSharedCleanup(ctx, actor, sessionID, plan)
	case chat.PrepareWorkflowEnvironment:
		return s.reviewChatWorkflowEnvironment(ctx, actor, sessionID, plan)
	case chat.CorrectTask:
		return s.reviewChatTaskCorrection(ctx, actor, sessionID, plan)
	case chat.CreateTask:
		return s.reviewChatTaskDraft(ctx, actor, sessionID, plan)
	case chat.StartTask:
		return s.reviewChatTaskStart(ctx, actor, sessionID, plan)
	case chat.CancelTask:
		return s.reviewChatTaskCancel(ctx, actor, sessionID, plan)
	case chat.AuthorizeTask:
		return s.reviewChatTaskAuthorization(ctx, actor, sessionID, plan)
	case chat.RaiseBudget:
		return s.reviewChatBudgetRaise(ctx, actor, sessionID, plan)
	case chat.DecideApproval:
		return s.reviewChatApproval(ctx, actor, sessionID, plan)
	case chat.ControlWorkflow:
		return s.reviewChatWorkflowControl(ctx, actor, sessionID, plan)
	case chat.ControlTrigger:
		return s.reviewChatTrigger(ctx, actor, sessionID, plan)
	case chat.ScaleWorkflowNode:
		return s.reviewChatScale(ctx, actor, sessionID, plan)
	case chat.RetryTask:
		return s.reviewChatTaskRetry(ctx, actor, sessionID, plan)
	case chat.InspectTask, chat.WatchTask:
		id, err := s.resolveChatTask(ctx, plan.Task)
		if errors.Is(err, storage.ErrNotFound) {
			reply.Text = "Which task should I use? Enter its exact task ID or a unique task title."
			reply.Plan.Kind = chat.Clarify
			return reply
		}
		if err != nil {
			reply.Text, reply.Retryable = "Task discovery is unavailable. Retry the saved request to check again.", true
			return reply
		}
		snapshot, err := s.observeChatTask(ctx, id)
		if err != nil {
			reply.Text, reply.Retryable = "Task status is temporarily unknown. Retry the saved request to check again.", true
			return reply
		}
		return observedTaskReply(plan, snapshot)
	}
	return reply
}

func observedTaskReply(plan chat.Plan, snapshot chat.TaskSummary) chat.Interpretation {
	reply := chat.Interpretation{Plan: plan, Task: &snapshot}
	if plan.Kind == chat.WatchTask && !snapshot.Terminal() {
		reply.Text = fmt.Sprintf("Following task %s. Last observed state: %s.", snapshot.ID, snapshot.State)
	} else {
		reply.Text = fmt.Sprintf("Task %s: %s.", snapshot.ID, snapshot.State)
	}
	return reply
}

func (s *Server) resolveChatTask(ctx context.Context, selector string) (string, error) {
	manager := taskconfig.Manager{Store: s.Store}
	if task, err := manager.Get(ctx, selector); err == nil {
		return task.ID, nil
	} else if !errors.Is(err, storage.ErrNotFound) {
		return "", err
	}
	page, err := manager.ListRecentlyUpdated(ctx, "", 100)
	if err != nil {
		return "", err
	}
	id := ""
	for _, task := range page.Items {
		if strings.EqualFold(task.Title, selector) {
			if id != "" || page.Next != "" {
				return "", storage.ErrNotFound
			}
			id = task.ID
		}
	}
	if id == "" {
		return "", storage.ErrNotFound
	}
	return id, nil
}

func (s *Server) observeChatTask(ctx context.Context, id string) (chat.TaskSummary, error) {
	view, err := s.taskRunner().View(ctx, id)
	if err != nil {
		return chat.TaskSummary{}, err
	}
	result := chat.TaskSummary{
		ID: id, State: view.State, GraphID: view.Task.ExecutionGraphID,
		DecisionNeeded: len(view.PendingApprovals) > 0,
		SettledBlock:   view.State == "blocked" && view.Task.Status == "blocked",
	}
	if result.State == "cancelled" && view.Task.Status != "cancelled" {
		result.State = view.Task.Status
	}
	chat.ProjectTaskEvidence(&result, view)
	if view.Result != nil && view.Result.GraphID == result.GraphID {
		result.ExecutionID = view.Result.ID
	}
	return result, nil
}

func (s *Server) updateChat(w http.ResponseWriter, r *http.Request) error {
	actor, err := s.chatOwner(r)
	if err != nil {
		return err
	}
	id := r.PathValue("chatID")
	store := s.chatStore()
	var session *chat.Session
	if message := r.PathValue("messageID"); message != "" {
		session, err = store.MarkRead(r.Context(), actor.chatOwner, id, message)
	} else {
		switch r.PathValue("action") {
		case "archive", "restore":
			session, err = store.Archive(r.Context(), actor.chatOwner, id, r.PathValue("action") == "archive")
		default:
			return storage.ErrNotFound
		}
	}
	if err != nil {
		return chatError(err)
	}
	writeChatSession(w, actor, session)
	return nil
}

// RunChatWatches resumes persisted task observation without calling a model.
func (s *Server) RunChatWatches(ctx context.Context) {
	if s.ChatIndexErr != nil {
		return
	}
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	cursor := ""
	for ctx.Err() == nil {
		passCtx, finish := observeChatOperation(ctx, "reconcile")
		next, err := s.chatStore().ReconcilePage(passCtx, cursor, s.Auth.mayObserveChatOwner, s.observeChatTask, s.reconcileChatReviews)
		finish(err)
		if err != nil && ctx.Err() == nil {
			s.Log.Warn("chat watch reconciliation failed", "error", err)
		}
		cursor = next
		select {
		case <-ctx.Done():
			return
		case tick := <-ticker.C:
			observability.ChatWatchDelay.Observe(time.Since(tick).Seconds())
		}
	}
}
