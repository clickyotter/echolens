package ai

import "context"

type Protocol string

const (
	ProtocolOpenAICompatible Protocol = "openai-compatible"
	ProtocolAnthropic        Protocol = "anthropic"
	ProtocolGemini           Protocol = "gemini"
	ProtocolOllama           Protocol = "ollama"
)

type Capabilities struct{ Chat, Stream, Embeddings, StructuredOutput bool }
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}
type CompletionRequest struct {
	Model       string         `json:"model"`
	Messages    []Message      `json:"messages"`
	Temperature *float64       `json:"temperature,omitempty"`
	JSONSchema  map[string]any `json:"json_schema,omitempty"`
}
type CompletionResponse struct {
	ID           string `json:"id"`
	Model        string `json:"model"`
	Content      string `json:"content"`
	InputTokens  int    `json:"input_tokens"`
	OutputTokens int    `json:"output_tokens"`
}
type StreamEvent struct {
	Type  string `json:"type"`
	Delta string `json:"delta,omitempty"`
	Done  bool   `json:"done,omitempty"`
	Error string `json:"error,omitempty"`
}

type Provider interface {
	Name() string
	Protocol() Protocol
	Capabilities(context.Context) Capabilities
	Complete(context.Context, CompletionRequest) (CompletionResponse, error)
	Stream(context.Context, CompletionRequest) (<-chan StreamEvent, error)
}

type Config struct {
	Name     string
	Protocol Protocol
	BaseURL  string
	APIKey   string
	Model    string
}
type Registry struct{ providers map[string]Provider }

func NewRegistry() *Registry                         { return &Registry{providers: map[string]Provider{}} }
func (r *Registry) Register(p Provider)              { r.providers[p.Name()] = p }
func (r *Registry) Get(name string) (Provider, bool) { p, ok := r.providers[name]; return p, ok }
func (r *Registry) Names() []string {
	names := make([]string, 0, len(r.providers))
	for n := range r.providers {
		names = append(names, n)
	}
	return names
}
