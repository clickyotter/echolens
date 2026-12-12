package httpapi

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"github.com/FlashPoint007/echolens/backend/internal/ai"
	"github.com/FlashPoint007/echolens/backend/internal/collector"
	"github.com/FlashPoint007/echolens/backend/internal/content"
	"github.com/FlashPoint007/echolens/backend/internal/tasks"
	"net/http"
	"os"
	"strings"
	"time"
)

type Server struct {
	tasks            *tasks.Store
	providers        *ai.Registry
	keys             *ai.KeyStore
	persister        tasks.Persister
	content          *content.Store
	contentRepo      *content.Repository
	corpusRepo       *content.CorpusRepository
	conversationRepo *content.ConversationRepository
	corpus           *content.CorpusStore
	processor        *tasks.Processor
	router           *ai.Router
	bilibili         *collector.BilibiliClient
	enqueuer         interface {
		Enqueue(context.Context, tasks.Progress) error
	}
}

func NewServer() *Server                               { return newServer(nil, nil) }
func NewServerWithPersister(p tasks.Persister) *Server { return newServer(p, nil) }
func NewServerWithDB(db *sql.DB) *Server {
	s := newServerWithRepos(tasks.NewRepository(db), content.NewRepository(db), content.NewCorpusRepository(db), nil)
	s.conversationRepo = content.NewConversationRepository(db)
	return s
}
func NewServerWithQueue(queue interface {
	Enqueue(context.Context, tasks.Progress) error
}) *Server {
	return newServerWithRepos(nil, nil, nil, queue)
}
func NewServerWithDBAndQueue(db *sql.DB, queue interface {
	Enqueue(context.Context, tasks.Progress) error
}) *Server {
	s := newServerWithRepos(tasks.NewRepository(db), content.NewRepository(db), content.NewCorpusRepository(db), queue)
	s.conversationRepo = content.NewConversationRepository(db)
	return s
}
func newServer(persister tasks.Persister, contentRepo *content.Repository) *Server {
	return newServerWithRepos(persister, contentRepo, nil, nil)
}
func newServerWithRepos(persister tasks.Persister, contentRepo *content.Repository, corpusRepo *content.CorpusRepository, enqueuer interface {
	Enqueue(context.Context, tasks.Progress) error
}) *Server {
	r := ai.NewRegistry()
	r.Register(ai.NewMockProvider(ai.Config{Name: "mock", Protocol: ai.ProtocolOpenAICompatible, Model: "echolens-mock"}))
	routes := []ai.Route{}
	for _, c := range ai.ProviderFromEnv() {
		if c.APIKey != "" {
			r.Register(ai.NewHTTPProvider(c))
			routes = append(routes, ai.Route{Provider: c.Name, Model: c.Model})
		}
	}
	routes = append(routes, ai.Route{Provider: "mock", Model: "echolens-mock"})
	vault, err := ai.NewKeyVault(vaultKey(os.Getenv("ECHOLENS_KEY_ENCRYPTION_SECRET")))
	if err != nil {
		panic("cannot initialize the EchoLens key vault")
	}
	store := tasks.NewStore()
	router := ai.NewRouter(r, map[string][]ai.Route{"conversation": routes, "analysis": routes})
	return &Server{tasks: store, providers: r, router: router, keys: ai.NewKeyStore(vault), persister: persister, content: content.NewStore(), contentRepo: contentRepo, corpusRepo: corpusRepo, corpus: content.NewCorpusStore(), processor: &tasks.Processor{Store: store, Persist: persister}, bilibili: collector.NewBilibiliClient(os.Getenv("ECHOLENS_BILIBILI_API_URL")), enqueuer: enqueuer}
}
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.health)
	mux.HandleFunc("/v1/providers", s.providersList)
	mux.HandleFunc("/v1/ai/keys", s.keysHandler)
	mux.HandleFunc("/v1/tasks", s.tasksList)
	mux.HandleFunc("/v1/tasks/", s.taskAction)
	mux.HandleFunc("/v1/creators", s.creatorsHandler)
	mux.HandleFunc("/v1/creators/", s.creatorsHandler)
	mux.HandleFunc("/v1/analysis", s.analysisHandler)
	mux.HandleFunc("/v1/analysis/", s.analysisHandler)
	mux.HandleFunc("/v1/conversations", s.conversationsHandler)
	mux.HandleFunc("/v1/conversations/stream", s.conversationStream)
	mux.HandleFunc("/v1/conversations/", s.conversationHistory)
	mux.HandleFunc("/v1/overview", s.overviewHandler)
	mux.HandleFunc("/v1/history", s.historyHandler)
	mux.HandleFunc("/v1/import", s.importCreatorHandler)
	mux.HandleFunc("/v1/videos/", s.corpusHandler)
	return withCORS(mux)
}
func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, 200, map[string]string{"status": "ok"})
}
func (s *Server) providersList(w http.ResponseWriter, _ *http.Request) {
	items := make([]map[string]any, 0)
	for _, name := range s.providers.Names() {
		p, _ := s.providers.Get(name)
		items = append(items, map[string]any{"name": name, "protocol": p.Protocol(), "capabilities": p.Capabilities(nil)})
	}
	writeJSON(w, 200, map[string]any{"items": items})
}
func (s *Server) keysHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, 200, map[string]any{"items": s.keys.List()})
	case http.MethodPost:
		var body struct{ ID, Provider, DisplayName, BaseURL, Model, APIKey string }
		if json.NewDecoder(r.Body).Decode(&body) != nil || body.APIKey == "" || body.Provider == "" {
			writeError(w, 400, "INVALID_KEY", "provider and apiKey are required")
			return
		}
		if body.ID == "" {
			body.ID = fmtID()
		}
		record, err := s.keys.Put(body.ID, body.Provider, body.DisplayName, body.BaseURL, body.Model, body.APIKey)
		if err != nil {
			writeError(w, 500, "KEY_ENCRYPTION_FAILED", err.Error())
			return
		}
		writeJSON(w, 201, record)
	case http.MethodDelete:
		id := r.URL.Query().Get("id")
		if !s.keys.Delete(id) {
			writeError(w, 404, "KEY_NOT_FOUND", "provider key not found")
			return
		}
		writeJSON(w, 204, nil)
	default:
		writeError(w, 405, "METHOD_NOT_ALLOWED", "use GET, POST, or DELETE")
	}
}
func (s *Server) tasksList(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeError(w, 405, "METHOD_NOT_ALLOWED", "use POST to create a task")
		return
	}
	id := fmtID()
	var input struct {
		CreatorUID string `json:"creatorUid"`
	}
	_ = json.NewDecoder(r.Body).Decode(&input)
	if input.CreatorUID == "" {
		input.CreatorUID = r.URL.Query().Get("creatorUid")
	}
	p := tasks.Progress{ID: id, CreatorUID: input.CreatorUID, Type: "creator_import", State: tasks.Collecting, Total: 300, Completed: 216, Failed: 3, Percent: 72, CurrentItem: "BV1-echo", CurrentStage: "extracting_subtitles", EstimatedSeconds: 480, Comments: 12480, Danmaku: 3210, Subtitles: 184}
	s.tasks.Put(p)
	if s.persister != nil {
		_ = s.persister.Save(r.Context(), p)
	}
	if s.enqueuer != nil {
		if err := s.enqueuer.Enqueue(context.Background(), p); err != nil {
			writeError(w, 503, "QUEUE_UNAVAILABLE", err.Error())
			return
		}
	} else {
		s.processor.Start(context.Background(), id)
	}
	writeJSON(w, 202, p)
}
func (s *Server) taskAction(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v1/tasks/")
	parts := strings.SplitN(strings.TrimSuffix(path, "/"), "/", 2)
	id := parts[0]
	if id == "" {
		writeError(w, 400, "INVALID_TASK_ID", "task id is required")
		return
	}
	action := ""
	if len(parts) == 2 {
		action = "/" + parts[1]
	}
	if r.Method == "GET" && action == "" {
		if p, ok := s.tasks.Get(id); ok {
			writeJSON(w, 200, p)
			return
		}
		writeError(w, 404, "TASK_NOT_FOUND", "task not found")
		return
	}
	if action == "/events" && r.Method == "GET" {
		if _, ok := s.tasks.Get(id); ok {
			streamTask(w, r, func() (tasks.Progress, bool) { return s.tasks.Get(id) })
			return
		}
		writeError(w, 404, "TASK_NOT_FOUND", "task not found")
		return
	}
	state := tasks.Paused
	switch action {
	case "/pause":
		state = tasks.Paused
	case "/resume":
		state = tasks.Collecting
	case "/cancel":
		state = tasks.Cancelled
	case "/retry":
		state = tasks.Collecting
	default:
		writeError(w, 404, "ACTION_NOT_FOUND", "unknown task action")
		return
	}
	if p, ok := s.tasks.Transition(id, state); ok {
		if s.persister != nil {
			_ = s.persister.Save(r.Context(), p)
		}
		writeJSON(w, 200, p)
		return
	}
	writeError(w, 404, "TASK_NOT_FOUND", "task not found")
}
func fmtID() string { return "task-" + time.Now().Format("20060102150405.000") }
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}
func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := os.Getenv("ECHOLENS_ALLOWED_ORIGIN")
		if origin == "" {
			origin = "http://127.0.0.1:5174"
		}
		requestOrigin := r.Header.Get("Origin")
		if requestOrigin == origin || strings.HasPrefix(requestOrigin, "chrome-extension://") {
			w.Header().Set("Access-Control-Allow-Origin", requestOrigin)
			w.Header().Add("Vary", "Origin")
		}
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Idempotency-Key")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// The in-memory store only lives for this process. Never reuse a public example key.
func vaultKey(configured string) []byte {
	if configured == "" {
		key := make([]byte, 32)
		if _, err := rand.Read(key); err != nil {
			panic("cannot generate an ephemeral vault key")
		}
		return key
	}
	if len(configured) != 32 {
		panic("ECHOLENS_KEY_ENCRYPTION_SECRET must be exactly 32 bytes when set")
	}
	return []byte(configured)
}
