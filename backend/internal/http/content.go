package httpapi

import (
	"encoding/json"
	"fmt"
	"github.com/FlashPoint007/echolens/backend/internal/ai"
	"net/http"
	"strings"
	"time"
)

func (s *Server) creatorsHandler(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v1/creators")
	if path == "" || path == "/" {
		writeJSON(w, 200, map[string]any{"items": s.content.Creators()})
		return
	}
	parts := strings.Split(strings.Trim(path, "/"), "/")
	uid := parts[0]
	if len(parts) == 2 && parts[1] == "videos" {
		writeJSON(w, 200, map[string]any{"items": s.content.Videos(uid)})
		return
	}
	if len(parts) == 2 && parts[1] == "personas" {
		writeJSON(w, 200, map[string]any{"items": s.content.Personas(uid)})
		return
	}
	writeError(w, 404, "CONTENT_NOT_FOUND", "creator resource not found")
}
func (s *Server) analysisHandler(w http.ResponseWriter, r *http.Request) {
	path := strings.Trim(strings.TrimPrefix(r.URL.Path, "/v1/analysis/"), "/")
	parts := strings.Split(path, "/")
	if len(parts) == 2 && parts[1] == "report" {
		if report, ok := s.content.Report(parts[0]); ok {
			writeJSON(w, 200, report)
			return
		}
	}
	writeError(w, 404, "REPORT_NOT_FOUND", "report not found")
}
func (s *Server) conversationsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, 405, "METHOD_NOT_ALLOWED", "use POST")
		return
	}
	var body struct {
		CreatorUID string `json:"creatorUid"`
		PersonaID  string `json:"personaId"`
		Message    string `json:"message"`
	}
	if json.NewDecoder(r.Body).Decode(&body) != nil || body.CreatorUID == "" {
		writeError(w, 400, "INVALID_CONVERSATION", "creatorUid is required")
		return
	}
	personas := s.content.Personas(body.CreatorUID)
	opening := "我已经准备好聊聊这位创作者的内容。"
	for _, p := range personas {
		if p.ID == body.PersonaID {
			opening = p.Opening
			break
		}
	}
	if body.Message != "" {
		provider, _ := s.providers.Get("mock")
		result, err := provider.Complete(r.Context(), ai.CompletionRequest{Messages: []ai.Message{{Role: "user", Content: body.Message}}})
		if err == nil {
			opening = result.Content
		}
	}
	writeJSON(w, 201, map[string]any{"conversationId": fmt.Sprintf("conv-%d", time.Now().UnixNano()), "reply": opening})
}
