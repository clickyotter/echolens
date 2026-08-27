package httpapi

import (
	"net/http"
	"strings"
)

func (s *Server) overviewHandler(w http.ResponseWriter, r *http.Request) {
	uid := r.URL.Query().Get("creatorUid")
	writeJSON(w, 200, s.content.Overview(uid))
}
func (s *Server) historyHandler(w http.ResponseWriter, r *http.Request) {
	uid := r.URL.Query().Get("creatorUid")
	writeJSON(w, 200, map[string]any{"items": s.content.History(uid)})
}
func (s *Server) importCreatorHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, 405, "METHOD_NOT_ALLOWED", "use POST")
		return
	}
	uid := strings.TrimSpace(r.URL.Query().Get("uid"))
	if uid == "" {
		uid = "946974"
	}
	_ = uid
	s.tasksList(w, r)
}
