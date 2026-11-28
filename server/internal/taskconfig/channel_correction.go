package taskconfig

import (
	"context"
	"fmt"
	"time"

	"github.com/woliveiras/weft/server/internal/domain"
)

// InputChannelReceiver resolves the single ingress recipient using the same
// routing restrictions applied at task admission.
func InputChannelReceiver(g *domain.Graph, channel, messageType string) (string, error) {
	c := g.Channel(channel)
	if c == nil || c.From != "" || (c.Type != "" && c.Type != domain.ChannelQueue) || len(c.To) != 1 || c.When != "" {
		return "", fmt.Errorf("%w: select an external queue channel with one receiver and no routing condition", ErrInvalid)
	}
	if len(c.Types) > 0 {
		for _, filter := range c.Types {
			if domain.GlobMatch(filter, messageType) {
				return c.To[0], nil
			}
		}
		return "", fmt.Errorf("%w: message type does not match the channel", ErrInvalid)
	}
	return c.To[0], nil
}

func (d Draft) DefaultChannelPayload() string { return taskRequestPayload(d.Title, d.Request) }

func (d Draft) RoutedInput(g *domain.Graph, channel, messageType, payload string) (Input, error) {
	if !d.editableDraftInput() || d.ChannelID == "" || g.Metadata.ID != d.GraphID || g.Metadata.Version != d.GraphVersion {
		return Input{}, fmt.Errorf("%w: a bound editable channel draft is required", ErrInvalid)
	}
	node, err := InputChannelReceiver(g, channel, messageType)
	if err != nil {
		return Input{}, err
	}
	if n := g.Node(node); n == nil || n.Disabled {
		return Input{}, fmt.Errorf("%w: select an enabled receiver", ErrInvalid)
	}
	in := d.Input
	in.ChannelID, in.MessageType, in.NodeID, in.PayloadJSON = channel, messageType, node, payload
	return in, Validate(in)
}

func (m Manager) RouteForOperation(ctx context.Context, d *Draft, g *domain.Graph, channel, messageType, payload, actor, operation string) error {
	if operation == "" {
		return fmt.Errorf("%w: missing reviewed operation", ErrInvalid)
	}
	in, err := d.RoutedInput(g, channel, messageType, payload)
	if err != nil {
		return err
	}
	next := *d
	next.Input = in
	next.CorrectionOperation, next.CorrectionRevision = operation, d.Revision+1
	next.UpdatedAt, next.UpdatedBy = time.Now().UTC(), actor
	_, err = m.persistDraft(ctx, &next, d.Revision, actor)
	return err
}
