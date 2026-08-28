package httpapi

import (
	"context"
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
	items := s.corpus.List(parts[0], kind)
	if len(items) == 0 && s.corpusRepo != nil {
		if stored, err := s.corpusRepo.List(context.Background(), parts[0], kind); err == nil {
			items = stored
		}
	}
	writeJSON(w, 200, map[string]any{"items": items, "count": len(items)})
}
