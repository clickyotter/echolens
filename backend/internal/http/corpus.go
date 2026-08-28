package httpapi

import (
	"net/http"
	"strings"
)

func (s *Server) corpusHandler(w http.ResponseWriter, r *http.Request) {
	path := strings.Trim(strings.TrimPrefix(r.URL.Path, "/v1/videos/"), "/")
	parts := strings.Split(path, "/")
	if len(parts) < 2 || parts[1] != "corpus" {
		writeError(w, 404, "CORPUS_NOT_FOUND", "corpus resource not found")
		return
	}
	kind := ""
	if len(parts) > 2 {
		kind = parts[2]
	}
	writeJSON(w, 200, map[string]any{"items": s.corpus.List(parts[0], kind), "count": s.corpus.Count(parts[0], kind)})
}
