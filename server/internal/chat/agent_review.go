package chat

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/woliveiras/weft/server/internal/config"
	"github.com/woliveiras/weft/server/internal/domain"
	"github.com/woliveiras/weft/server/internal/engine"
	"github.com/woliveiras/weft/server/internal/executioncontrol"
	"github.com/woliveiras/weft/server/internal/scm"
	"github.com/woliveiras/weft/server/internal/storage"
	"github.com/woliveiras/weft/server/internal/trigger"
)

const (
	ReviewAwaiting = "awaiting_confirmation"
	ReviewApplying = "applying"
	ReviewCreated  = "created"
	ReviewConflict = "conflict"
	ReviewUnknown  = "unknown"
	ReviewDeclined = "declined"
	ReviewAccepted = "accepted"
)

// ExplicitReviewDirective recognizes the confirmation text shown on the
// review card. Other messages continue through normal model interpretation.
func ExplicitReviewDirective(text string) string {
	switch strings.ToLower(strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(text), "."))) {
	case "confirm this proposal", "confirme esta proposta":
		return "confirm"
	case "decline this proposal", "recuse esta proposta":
		return "decline"
	default:
		return ""
	}
}

// SinglePendingReview returns a candidate only when an explicit textual
// action has exactly one currently actionable target in the conversation.
func (s *Session) SinglePendingReview(now time.Time) *OperationReview {
	var pending *OperationReview
	for _, message := range s.Messages {
		review := message.Review
		if review == nil || review.State != ReviewAwaiting {
			continue
		}
		if pending != nil {
			return nil
		}
		pending = review
	}
	if pending != nil && !now.Before(pending.ExpiresAt) {
		return nil
	}
	return pending
}

var (
	ErrReviewMismatch = errors.New("the confirmed review does not match the saved action")
	ErrExpiredReview  = errors.New("the confirmation expired; review the action again")
	agentDraftID      = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)
)

// AgentDraft is the narrow catalog creation intent a model may propose.
// Runtime, model settings, grants and other execution fields are selected by
// the control plane and shown explicitly before the user confirms.
type AgentDraft struct {
	ID           string
	Name         string
	Instructions string
}

func (d AgentDraft) validate() error {
	if !agentDraftID.MatchString(d.ID) || d.ID == "new" || d.ID == "source" || strings.HasPrefix(d.ID, "workflow-agent-") ||
		strings.TrimSpace(d.Name) == "" || !safeText(d.Name, 200) || strings.ContainsAny(d.Name, "\r\n\t") ||
		strings.TrimSpace(d.Instructions) == "" || !safeText(d.Instructions, 3000) {
		return ErrInvalidPlan
	}
	return nil
}

func (d AgentDraft) Definition(model domain.ModelRef) (domain.AgentDefinition, error) {
	if d.validate() != nil || model.Provider == "" || model.Name == "" {
		return domain.AgentDefinition{}, ErrInvalidPlan
	}
	return domain.AgentDefinition{
		Name: strings.TrimSpace(d.Name), Prompt: strings.TrimSpace(d.Instructions),
		Model:   domain.ModelRef{Provider: model.Provider, Name: model.Name},
		Runtime: domain.RuntimeRef{Kind: "native"}, Isolation: domain.IsolationSpec{Mode: domain.IsolationProcess}, ReadOnly: true,
	}, nil
}

type AgentCreation struct {
	AgentID       string                 `json:"agentId"`
	Definition    domain.AgentDefinition `json:"definition"`
	ModelRevision int64                  `json:"modelRevision"`
}

// OperationReview persists the reviewed action. The digest binds the payload
// to the owner and session. Claim state and the result are recorded separately.
type OperationReview struct {
	SharedCleanup       []CleanupGeneration              `json:"sharedCleanup,omitempty"`
	CleanupResults      []string                         `json:"cleanupResults,omitempty"`
	WorkflowEnvironment *WorkflowEnvironment             `json:"workflowEnvironment,omitempty"`
	ExecutionCancel     *executioncontrol.CancelScope    `json:"executionCancel,omitempty"`
	TriggerControl      *trigger.IntakeScope             `json:"triggerControl,omitempty"`
	WorkflowScale       *WorkflowScale                   `json:"workflowScale,omitempty"`
	ScaleResult         *engine.WorkflowScaleObservation `json:"scaleResult,omitempty"`
	BudgetRaise         *BudgetRaise                     `json:"budgetRaise,omitempty"`
	BudgetResult        *BudgetRaiseResult               `json:"budgetResult,omitempty"`
	Environment         *EnvironmentPreparation          `json:"environment,omitempty"`
	TaskCorrection      *TaskCorrection                  `json:"taskCorrection,omitempty"`
	Skill               *SkillChange                     `json:"skill,omitempty"`
	PR                  *PRAnalysis                      `json:"pr,omitempty"`
	PRSummary           string                           `json:"prSummary,omitempty"`
	PRComments          []PRDraftComment                 `json:"prComments,omitempty"`
	PRPublication       *PRCommentPublication            `json:"prPublication,omitempty"`
	PRReceipts          []scm.ReviewCommentResult        `json:"prReceipts,omitempty"`
	Instructions        *InstructionEdit                 `json:"instructions,omitempty"`
	Guidance            *Guidance                        `json:"guidance,omitempty"`
	ConsumedAt          *time.Time                       `json:"consumedAt,omitempty"`
	*AgentCreation
	Publication       *CatalogPublication                `json:"publication,omitempty"`
	Adoption          *AgentAdoption                     `json:"adoption,omitempty"`
	Configuration     *ConfigReview                      `json:"configuration,omitempty"`
	ConfigReceipts    []ConfigReceipt                    `json:"configReceipts,omitempty"`
	Workflow          *WorkflowCreation                  `json:"workflow,omitempty"`
	TaskDraft         *TaskCreation                      `json:"taskDraft,omitempty"`
	TaskStart         *TaskAdmission                     `json:"taskStart,omitempty"`
	TaskCancel        *TaskCancellation                  `json:"taskCancel,omitempty"`
	TaskAuthorization *TaskAuthorization                 `json:"taskAuthorization,omitempty"`
	TaskRetry         *TaskRetry                         `json:"taskRetry,omitempty"`
	Approval          *ApprovalDecision                  `json:"approval,omitempty"`
	WorkflowControl   *WorkflowControl                   `json:"workflowControl,omitempty"`
	ControlResult     *engine.WorkflowControlObservation `json:"controlResult,omitempty"`
	ID                string                             `json:"id"`
	ExpiresAt         time.Time                          `json:"expiresAt"`
	Digest            string                             `json:"digest"`
	State             string                             `json:"state"`
	ClaimedAt         time.Time                          `json:"claimedAt,omitempty"`
	ResultVersion     int                                `json:"resultVersion,omitempty"`
	ResultID          string                             `json:"resultId,omitempty"`
}

// DecisionRole is the minimum role required to view and decide this review.
func (review *OperationReview) DecisionRole() config.Role {
	if a := review.Approval; a != nil && (a.Kind == domain.ApprovalTaskEnvironment || a.Kind == domain.ApprovalEnvironment) {
		return config.RoleAdmin
	}
	if review.WorkflowControl != nil || review.WorkflowScale != nil || review.ExecutionCancel != nil || review.WorkflowEnvironment != nil {
		return config.RoleOperator
	}
	if review.PR != nil || review.PRPublication != nil || review.Guidance != nil {
		return config.RoleOperator
	}
	if review.TaskCorrection != nil || review.TaskDraft != nil || review.TaskRetry != nil || review.Approval != nil {
		return config.RoleOperator
	}
	return config.RoleAdmin
}

func NewAgentReview(owner, session, agent string, definition domain.AgentDefinition, modelRevision int64, now time.Time) (*OperationReview, error) {
	return newReview(owner, session, now, OperationReview{
		AgentCreation: &AgentCreation{AgentID: agent, Definition: definition, ModelRevision: modelRevision},
	})
}

func newReview(owner, session string, now time.Time, action OperationReview) (*OperationReview, error) {
	review := action
	review.ID = domain.NewID("chatop")
	expiry := now.Add(10 * time.Minute)
	if !review.ExpiresAt.IsZero() && review.ExpiresAt.Before(expiry) {
		expiry = review.ExpiresAt
	}
	review.ExpiresAt, review.State = expiry.UTC(), ReviewAwaiting
	digest, err := review.digest(owner, session)
	if err != nil {
		return nil, err
	}
	review.Digest = digest
	return &review, nil
}

func (r OperationReview) digest(owner, session string) (string, error) {
	choices := 0
	for _, exists := range []bool{len(r.SharedCleanup) > 0, r.WorkflowEnvironment != nil, r.ExecutionCancel != nil, r.TriggerControl != nil, r.WorkflowScale != nil, r.BudgetRaise != nil, r.Environment != nil, r.TaskCorrection != nil, r.Skill != nil, r.PR != nil, r.PRPublication != nil, r.AgentCreation != nil, r.Publication != nil, r.Adoption != nil, r.Workflow != nil, r.Configuration != nil, r.TaskDraft != nil, r.TaskStart != nil, r.TaskCancel != nil, r.TaskAuthorization != nil, r.TaskRetry != nil, r.Approval != nil, r.Guidance != nil, r.Instructions != nil, r.WorkflowControl != nil} {
		if exists {
			choices++
		}
	}
	if choices != 1 {
		return "", ErrReviewMismatch
	}
	var payload any
	switch {
	case len(r.SharedCleanup) > 0:
		payload = struct {
			Owner, Session, ID, Operation string
			ExpiresAt                     time.Time
			Generations                   []CleanupGeneration
		}{owner, session, r.ID, CleanSharedGenerations, r.ExpiresAt, r.SharedCleanup}
	case r.WorkflowEnvironment != nil:
		payload = struct {
			Owner, Session, ID, Operation string
			ExpiresAt                     time.Time
			Preparation                   *WorkflowEnvironment
		}{owner, session, r.ID, PrepareWorkflowEnvironment, r.ExpiresAt, r.WorkflowEnvironment}
	case r.TriggerControl != nil:
		payload = struct {
			Owner, Session, ID, Operation string
			ExpiresAt                     time.Time
			Trigger                       *trigger.IntakeScope
		}{owner, session, r.ID, ControlTrigger, r.ExpiresAt, r.TriggerControl}
	case r.ExecutionCancel != nil:
		payload = struct {
			Owner, Session, ID, Operation string
			ExpiresAt                     time.Time
			Scope                         *executioncontrol.CancelScope
		}{owner, session, r.ID, CancelExecution, r.ExpiresAt, r.ExecutionCancel}
	case r.WorkflowScale != nil:
		payload = struct {
			Owner, Session, ID, Operation string
			ExpiresAt                     time.Time
			Scale                         *WorkflowScale
		}{owner, session, r.ID, ScaleWorkflowNode, r.ExpiresAt, r.WorkflowScale}
	case r.BudgetRaise != nil:
		payload = struct {
			Owner, Session, ID, Operation string
			ExpiresAt                     time.Time
			Raise                         *BudgetRaise
		}{owner, session, r.ID, RaiseBudget, r.ExpiresAt, r.BudgetRaise}
	case r.TaskAuthorization != nil:
		payload = struct {
			Owner, Session, ID, Operation string
			ExpiresAt                     time.Time
			TaskAuthorization             *TaskAuthorization
		}{owner, session, r.ID, AuthorizeTask, r.ExpiresAt, r.TaskAuthorization}
	case r.TaskCancel != nil:
		payload = struct {
			Owner, Session, ID, Operation string
			ExpiresAt                     time.Time
			TaskCancel                    *TaskCancellation
		}{owner, session, r.ID, CancelTask, r.ExpiresAt, r.TaskCancel}
	case r.Approval != nil:
		payload = struct {
			Owner, Session, ID, Operation string
			ExpiresAt                     time.Time
			Approval                      *ApprovalDecision
		}{owner, session, r.ID, DecideApproval, r.ExpiresAt, r.Approval}
	case r.Adoption != nil:
		operation := AdoptAgentVersion
		if r.Adoption.NewNode {
			operation = AddWorkflowAgent
		}
		payload = struct {
			Owner, Session, ID, Operation string
			ExpiresAt                     time.Time
			Adoption                      *AgentAdoption
		}{owner, session, r.ID, operation, r.ExpiresAt, r.Adoption}
	case r.Publication != nil:
		payload = struct {
			Owner, Session, ID, Operation string
			ExpiresAt                     time.Time
			Publication                   *CatalogPublication
		}{owner, session, r.ID, PublishAgent, r.ExpiresAt, r.Publication}
	case r.WorkflowControl != nil:
		payload = struct {
			Owner, Session, ID, Operation string
			ExpiresAt                     time.Time
			WorkflowControl               *WorkflowControl
		}{owner, session, r.ID, ControlWorkflow, r.ExpiresAt, r.WorkflowControl}
	case r.Environment != nil:
		payload = struct {
			Owner, Session, ID, Operation string
			ExpiresAt                     time.Time
			Preparation                   *EnvironmentPreparation
		}{owner, session, r.ID, PrepareTaskEnvironment, r.ExpiresAt, r.Environment}
	case r.TaskCorrection != nil:
		payload = struct {
			Owner, Session, ID, Operation string
			ExpiresAt                     time.Time
			Correction                    *TaskCorrection
		}{owner, session, r.ID, CorrectTask, r.ExpiresAt, r.TaskCorrection}
	case r.Skill != nil:
		payload = struct {
			Owner, Session, ID, Operation string
			ExpiresAt                     time.Time
			Skill                         *SkillChange
		}{owner, session, r.ID, SaveSkill, r.ExpiresAt, r.Skill}
	case r.PR != nil:
		payload = struct {
			Owner, Session, ID, Operation string
			ExpiresAt                     time.Time
			PR                            *PRAnalysis
		}{owner, session, r.ID, AnalyzePR, r.ExpiresAt, r.PR}
	case r.PRPublication != nil:
		payload = struct {
			Owner, Session, ID, Operation string
			ExpiresAt                     time.Time
			Publication                   *PRCommentPublication
		}{owner, session, r.ID, PublishPRComments, r.ExpiresAt, r.PRPublication}
	case r.Instructions != nil:
		payload = struct {
			Owner, Session, ID, Operation string
			ExpiresAt                     time.Time
			Instructions                  *InstructionEdit
		}{owner, session, r.ID, EditInstructions, r.ExpiresAt, r.Instructions}
	case r.Guidance != nil:
		payload = struct {
			Owner, Session, ID, Operation string
			ExpiresAt                     time.Time
			Guidance                      *Guidance
		}{owner, session, r.ID, GuideNode, r.ExpiresAt, r.Guidance}
	case r.Configuration != nil:
		payload = struct {
			Owner, Session, ID, Operation string
			ExpiresAt                     time.Time
			Configuration                 *ConfigReview
		}{owner, session, r.ID, PlanInstallation, r.ExpiresAt, r.Configuration}
	case r.Workflow != nil:
		payload = struct {
			Owner, Session, Operation, ID string
			Workflow                      *WorkflowCreation
			ExpectedGraphVersion          int
			ExpiresAt                     time.Time
		}{
			Owner: owner, Session: session, Operation: CreateWorkflow, ID: r.ID,
			Workflow: r.Workflow, ExpectedGraphVersion: 0, ExpiresAt: r.ExpiresAt,
		}
	case r.AgentCreation != nil:
		// Keep the exact digest of already persisted catalog agent reviews.
		payload = struct {
			Owner, Session, Operation, ID, Agent   string
			Definition                             domain.AgentDefinition
			ExpectedCatalogRevision, ModelRevision int64
			ExpiresAt                              time.Time
		}{
			Owner: owner, Session: session, Operation: CreateAgent, ID: r.ID, Agent: r.AgentID,
			Definition: r.Definition, ExpectedCatalogRevision: 0, ModelRevision: r.ModelRevision, ExpiresAt: r.ExpiresAt,
		}
	case r.TaskDraft != nil:
		payload = struct {
			Owner, Session, Operation, ID string
			TaskDraft                     *TaskCreation
			ExpiresAt                     time.Time
		}{owner, session, CreateTask, r.ID, r.TaskDraft, r.ExpiresAt}
	case r.TaskStart != nil:
		payload = struct {
			Owner, Session, Operation, ID string
			TaskStart                     *TaskAdmission
			ExpiresAt                     time.Time
		}{owner, session, StartTask, r.ID, r.TaskStart, r.ExpiresAt}
	case r.TaskRetry != nil:
		payload = struct {
			Owner, Session, Operation, ID string
			TaskRetry                     *TaskRetry
			ExpiresAt                     time.Time
		}{owner, session, RetryTask, r.ID, r.TaskRetry, r.ExpiresAt}
	default:
		return "", ErrReviewMismatch
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	hash := sha256.Sum256(raw)
	return hex.EncodeToString(hash[:]), nil
}

func (r OperationReview) ValidateConfirmation(owner, session, digest string, now time.Time) error {
	if err := r.validateDigest(owner, session, digest); err != nil {
		return err
	}
	if !now.Before(r.ExpiresAt) {
		return ErrExpiredReview
	}
	return nil
}

func (r OperationReview) validateDigest(owner, session, digest string) error {
	expected, err := r.digest(owner, session)
	if err != nil {
		return err
	}
	if expected != r.Digest || expected != digest {
		return ErrReviewMismatch
	}
	return nil
}

func (s Sessions) ClaimReview(ctx context.Context, owner, sessionID, reviewID, digest string) (*Session, *OperationReview, bool, error) {
	var review *OperationReview
	var claimed bool
	session, err := s.update(ctx, owner, sessionID, func(session *Session) (bool, error) {
		claimed = false
		review = nil
		for _, message := range session.Messages {
			if message.Review == nil || message.Review.ID != reviewID {
				continue
			}
			review = message.Review
			if review.State != ReviewAwaiting {
				return false, review.validateDigest(owner, sessionID, digest)
			}
			if err := review.ValidateConfirmation(owner, sessionID, digest, time.Now()); err != nil {
				return false, err
			}
			if review.Adoption != nil && len(review.Adoption.Missing) > 0 {
				return false, storage.ErrConflict
			}
			if edit := review.TaskCorrection; edit != nil && edit.Channel != nil && edit.Channel.Choice == "" {
				return false, storage.ErrConflict
			}
			review.State, review.ClaimedAt = ReviewApplying, time.Now().UTC()
			claimed = true
			return true, nil
		}
		return false, storage.ErrNotFound
	})
	return session, review, claimed && err == nil, err
}

func (s Sessions) FinishReview(ctx context.Context, owner, sessionID, reviewID, state string, version int) (*Session, error) {
	return s.finishReview(ctx, owner, sessionID, reviewID, state, version, "", nil)
}

func (s Sessions) FinishTaskReview(ctx context.Context, owner, sessionID, reviewID, taskID string) (*Session, error) {
	return s.finishReview(ctx, owner, sessionID, reviewID, ReviewCreated, 1, taskID, nil)
}

func (s Sessions) FinishConfigReview(ctx context.Context, owner, sessionID, reviewID string, receipts []ConfigReceipt, ok bool) (*Session, error) {
	state := ReviewApplied
	if !ok {
		state = ReviewIncomplete
	}
	return s.finishReview(ctx, owner, sessionID, reviewID, state, 0, "", receipts)
}

func (s Sessions) finishReview(ctx context.Context, owner, sessionID, reviewID, state string, version int, resultID string, receipts []ConfigReceipt) (*Session, error) {
	return s.update(ctx, owner, sessionID, func(session *Session) (bool, error) {
		for i := range session.Messages {
			message := &session.Messages[i]
			if review := message.Review; review != nil && review.ID == reviewID {
				recovered := state == ReviewCreated || (review.Skill != nil || review.Approval != nil || review.TaskCorrection != nil || review.TaskAuthorization != nil || review.TriggerControl != nil) && state == ReviewApplied
				if review.State != ReviewApplying && !(review.State == ReviewUnknown && recovered) {
					return false, nil
				}
				review.State, review.ResultVersion, review.ResultID = state, version, resultID
				review.ConfigReceipts = receipts
				message.Unread = true
				session.LastActivity = time.Now().UTC()
				return true, nil
			}
		}
		return false, storage.ErrNotFound
	})
}

func (s Sessions) DeclineReview(ctx context.Context, owner, sessionID, reviewID, digest string) (*Session, error) {
	return s.update(ctx, owner, sessionID, func(session *Session) (bool, error) {
		for _, message := range session.Messages {
			if review := message.Review; review != nil && review.ID == reviewID {
				if review.State != ReviewAwaiting {
					return false, review.validateDigest(owner, sessionID, digest)
				}
				if err := review.ValidateConfirmation(owner, sessionID, digest, time.Now()); err != nil {
					return false, err
				}
				review.State = ReviewDeclined
				session.LastActivity = time.Now().UTC()
				return true, nil
			}
		}
		return false, storage.ErrNotFound
	})
}
