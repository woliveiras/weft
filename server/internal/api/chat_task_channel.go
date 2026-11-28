package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/woliveiras/weft/server/internal/chat"
)

func (s *Server) chooseChatChannelPayload(w http.ResponseWriter, r *http.Request) error {
	actor, err := s.chatOwner(r)
	if err != nil {
		return err
	}
	var in struct{ Digest, Choice, Replacement string }
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 6*chat.MaxRequestBytes+512))
	dec.DisallowUnknownFields()
	if dec.Decode(&in) != nil || dec.Decode(new(any)) != io.EOF || !reviewDigest.MatchString(in.Digest) {
		return badRequest("provide the reviewed digest and a payload choice")
	}
	result, err := s.chatStore().ChooseChannelPayload(r.Context(), actor.chatOwner, r.PathValue("chatID"), r.PathValue("operationID"), in.Digest, in.Choice, in.Replacement)
	if errors.Is(err, chat.ErrInvalidPlan) {
		return badRequest("choose keep, default or a safe JSON replacement")
	}
	if err != nil {
		return chatError(err)
	}
	writeChatSession(w, actor, result)
	return nil
}
