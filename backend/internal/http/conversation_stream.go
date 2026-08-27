package httpapi

import (
	"encoding/json"
	"fmt"
	"github.com/FlashPoint007/echolens/backend/internal/ai"
	"net/http"
)

func (s *Server) conversationStream(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, 405, "METHOD_NOT_ALLOWED", "use POST")
		return
	}
	var body struct {
		Message string `json:"message"`
	}
	if json.NewDecoder(r.Body).Decode(&body) != nil || body.Message == "" {
		writeError(w, 400, "INVALID_MESSAGE", "message is required")
		return
	}
	events, provider, err := s.router.Stream(r.Context(), "conversation", ai.CompletionRequest{Messages: []ai.Message{{Role: "user", Content: body.Message}}})
	if err != nil {
		writeError(w, 502, "AI_PROVIDER_FAILED", err.Error())
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, 500, "SSE_UNSUPPORTED", "streaming is not supported")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	send := func(kind string, value any) {
		data, _ := json.Marshal(value)
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", kind, data)
		flusher.Flush()
	}
	send("conversation.started", map[string]string{"provider": provider})
	for event := range events {
		if event.Type == "error" {
			send("conversation.error", event)
			return
		}
		if event.Delta != "" {
			send("conversation.delta", map[string]string{"delta": event.Delta})
		}
		if event.Done {
			send("conversation.done", map[string]bool{"done": true})
			return
		}
	}
}
