package api

import (
	"context"
	"time"

	"github.com/woliveiras/weft/server/internal/chat"
	"github.com/woliveiras/weft/server/internal/config"
	"github.com/woliveiras/weft/server/internal/environment"
)

func (s *Server) reviewChatSharedCleanup(ctx context.Context, actor Identity, id string, plan chat.Plan) chat.Interpretation {
	out := chat.Interpretation{Plan: plan}
	if !actor.Role.Allows(config.RoleAdmin) {
		out.Text = "Shared environment cleanup requires an administrator."
		return out
	}
	if s.Environments == nil {
		out.Text = "The environment service is unavailable."
		return out
	}
	ids, err := chat.CleanupSelection(plan.GenerationIDs)
	if err != nil {
		out.Text = "Select the exact shared generation IDs to review."
		return out
	}
	preview, err := s.Environments.CleanupShared(ctx, ids, true, actor.Name)
	if err != nil || len(preview.Generations) != len(ids) {
		out.Text = "Could not verify the selected shared generations. Check the IDs and retry."
		return out
	}
	out.Review, err = chat.NewSharedCleanupReview(actor.chatOwner, id, preview.Generations, time.Now())
	if err != nil {
		out.Text = "At least one selected generation is missing, in use or unavailable for verification. Select eligible generations for a fresh review."
		return out
	}
	out.Text = "Review the images and cache volumes selected for permanent removal."
	return out
}

func (s *Server) applyChatSharedCleanup(ctx context.Context, actor Identity, id string, r *chat.OperationReview) (*chat.Session, error) {
	var session *chat.Session
	for _, item := range r.SharedCleanup {
		result := "unknown"
		if ctx.Err() == nil && s.Environments != nil {
			result = cleanupReviewedGeneration(ctx, s.Environments, item, actor.Name)
		}
		save, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		var err error
		session, err = s.chatStore().RecordCleanupOutcome(save, actor.chatOwner, id, r.ID, item.ID, result)
		cancel()
		if err != nil {
			return nil, err
		}
	}
	return session, nil
}

func cleanupReviewedGeneration(ctx context.Context, m *environment.Manager, item chat.CleanupGeneration, actor string) string {
	result, err := m.CleanupReviewed(ctx, item.ID, item.Revision, actor)
	if err != nil || len(result.Generations) != 1 {
		return "unknown"
	}
	got := result.Generations[0]
	switch {
	case got.Error != "":
		return "incomplete"
	case got.Changed:
		return "changed"
	case got.Missing:
		return "already_absent"
	case got.Removed:
		return "removed"
	case len(got.UsedBy) > 0:
		return "in_use"
	default:
		return "unknown"
	}
}
