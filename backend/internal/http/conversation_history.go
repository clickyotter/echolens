package httpapi

import (
	"context"
	"encoding/json"
	"github.com/FlashPoint007/echolens/backend/internal/content"
	"net/http"
	"strings"
)

func (s *Server) conversationHistory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, 405, "METHOD_NOT_ALLOWED", "use GET")
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/v1/conversations/")
	if id == "" || s.conversationRepo == nil {
		writeJSON(w, 200, map[string]any{"items": []any{}})
		return
	}
	items, err := s.conversationRepo.ListMessages(context.Background(), id)
	if err != nil {
		writeError(w, 500, "CONVERSATION_HISTORY_FAILED", err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"items": items})
}

var _ = json.Valid
var _ content.MessageRecord
