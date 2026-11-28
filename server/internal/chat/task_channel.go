package chat

import (
	"context"
	"time"

	"github.com/woliveiras/weft/server/internal/domain"
	"github.com/woliveiras/weft/server/internal/storage"
	"github.com/woliveiras/weft/server/internal/taskconfig"
)

type TaskChannelChange struct {
	FromChannel string `json:"fromChannel"`
	FromType    string `json:"fromType"`
	FromNode    string `json:"fromNode"`
	ToChannel   string `json:"toChannel"`
	ToType      string `json:"toType"`
	ToNode      string `json:"toNode"`
	Before      string `json:"before"`
	Default     string `json:"default"`
	Choice      string `json:"choice,omitempty"`
	After       string `json:"after,omitempty"`
}

func NewTaskChannelCorrection(owner, session string, d *taskconfig.Draft, g *domain.Graph, channel, messageType, digest string, now time.Time) (*OperationReview, error) {
	if d == nil || g == nil {
		return nil, ErrInvalidPlan
	}
	if channel == "" {
		channel = d.ChannelID
	}
	if messageType == "" {
		messageType = d.MessageType
	}
	if !shortLabel(channel) || !shortLabel(messageType) || !shortLabel(d.ChannelID) || !shortLabel(d.MessageType) || !shortLabel(d.NodeID) || digest == "" || d.Revision < 1 ||
		(channel == d.ChannelID && messageType == d.MessageType) || !validTaskPayload(d.PayloadJSON) || !validTaskPayload(d.DefaultChannelPayload()) {
		return nil, ErrInvalidPlan
	}
	in, err := d.RoutedInput(g, channel, messageType, d.PayloadJSON)
	if err != nil || !shortLabel(in.NodeID) {
		return nil, ErrInvalidPlan
	}
	c := &TaskChannelChange{FromChannel: d.ChannelID, FromType: d.MessageType, FromNode: d.NodeID, ToChannel: channel, ToType: messageType, ToNode: in.NodeID, Before: d.PayloadJSON, Default: d.DefaultChannelPayload()}
	if c.Before == c.Default {
		c.Choice, c.After = "default", c.Default
	}
	return newReview(owner, session, now, OperationReview{TaskCorrection: &TaskCorrection{Task: d.ID, Revision: d.Revision, Workflow: d.GraphID, WorkflowVersion: d.GraphVersion, WorkflowDigest: digest, Channel: c}})
}

func (s Sessions) ChooseChannelPayload(ctx context.Context, owner, id, operation, digest, choice, replacement string) (*Session, error) {
	return s.update(ctx, owner, id, func(session *Session) (bool, error) {
		for _, m := range session.Messages {
			r := m.Review
			if r == nil || r.ID != operation {
				continue
			}
			if session.Archived || r.State != ReviewAwaiting || r.TaskCorrection == nil || r.TaskCorrection.Channel == nil {
				return false, storage.ErrConflict
			}
			if err := r.ValidateConfirmation(owner, id, digest, time.Now()); err != nil {
				return false, storage.ErrConflict
			}
			c := r.TaskCorrection.Channel
			if choice != "replace" && replacement != "" {
				return false, ErrInvalidPlan
			}
			switch choice {
			case "keep":
				c.After = c.Before
			case "default":
				c.After = c.Default
			case "replace":
				if !validTaskPayload(replacement) {
					return false, ErrInvalidPlan
				}
				c.After = replacement
			default:
				return false, ErrInvalidPlan
			}
			c.Choice = choice
			seal, err := r.digest(owner, id)
			if err != nil {
				return false, err
			}
			r.Digest = seal
			return true, nil
		}
		return false, storage.ErrNotFound
	})
}
