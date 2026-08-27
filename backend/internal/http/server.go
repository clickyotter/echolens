package httpapi

import (
	"encoding/json"
	"github.com/FlashPoint007/echolens/backend/internal/ai"
	"github.com/FlashPoint007/echolens/backend/internal/tasks"
	"net/http"
	"time"
)

type Server struct {
	tasks     *tasks.Store
	providers *ai.Registry
}

func NewServer() *Server {
	r := ai.NewRegistry()
	r.Register(ai.NewMockProvider(ai.Config{Name: "mock", Protocol: ai.ProtocolOpenAICompatible, Model: "echolens-mock"}))
	for _, config := range ai.ProviderFromEnv() {
		if config.APIKey != "" || config.Protocol == ai.ProtocolOllama {
			r.Register(ai.NewHTTPProvider(config))
		}
	}
	return &Server{tasks: tasks.NewStore(), providers: r}
}
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.health)
	mux.HandleFunc("/v1/providers", s.providersList)
	mux.HandleFunc("/v1/tasks", s.tasksList)
	mux.HandleFunc("/v1/tasks/", s.taskGet)
	return mux
}
func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, 200, map[string]string{"status": "ok"})
}
func (s *Server) providersList(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, 200, map[string]any{"items": s.providers.Names()})
}
func (s *Server) tasksList(w http.ResponseWriter, _ *http.Request) {
	id := fmtID()
	p := tasks.Progress{ID: id, Type: "creator_import", State: tasks.Collecting, Total: 300, Completed: 216, Failed: 3, Percent: 72, CurrentItem: "BV1-echo", CurrentStage: "extracting_subtitles", EstimatedSeconds: 480, Comments: 12480, Danmaku: 3210, Subtitles: 184}
	s.tasks.Put(p)
	writeJSON(w, 202, p)
}
func (s *Server) taskGet(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/v1/tasks/"):]
	if p, ok := s.tasks.Get(id); ok {
		writeJSON(w, 200, p)
		return
	}
	writeJSON(w, 404, map[string]string{"error": "task not found"})
}
func fmtID() string { return "task-" + time.Now().Format("20060102150405") }
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
