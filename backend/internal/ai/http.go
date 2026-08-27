package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type HTTPProvider struct {
	config Config
	client *http.Client
}

func NewHTTPProvider(c Config) *HTTPProvider { return &HTTPProvider{config: c, client: &http.Client{}} }
func (p *HTTPProvider) Name() string         { return p.config.Name }
func (p *HTTPProvider) Protocol() Protocol   { return p.config.Protocol }
func (p *HTTPProvider) Capabilities(context.Context) Capabilities {
	return Capabilities{Chat: true, Stream: true, Embeddings: false, StructuredOutput: p.config.Protocol == ProtocolOpenAICompatible}
}
func (p *HTTPProvider) Complete(ctx context.Context, req CompletionRequest) (CompletionResponse, error) {
	switch p.config.Protocol {
	case ProtocolAnthropic:
		return p.completeAnthropic(ctx, req)
	case ProtocolGemini:
		return p.completeGemini(ctx, req)
	default:
		return p.completeOpenAI(ctx, req)
	}
}
func (p *HTTPProvider) completeOpenAI(ctx context.Context, req CompletionRequest) (CompletionResponse, error) {
	payload := map[string]any{"model": first(req.Model, p.config.Model), "messages": req.Messages}
	return p.postJSON(ctx, p.config.BaseURL+"/chat/completions", payload, func(raw map[string]any) CompletionResponse {
		choice, _ := raw["choices"].([]any)
		content := ""
		if len(choice) > 0 {
			c, _ := choice[0].(map[string]any)
			m, _ := c["message"].(map[string]any)
			content, _ = m["content"].(string)
		}
		return CompletionResponse{ID: stringValue(raw["id"]), Model: stringValue(raw["model"]), Content: content}
	})
}
func (p *HTTPProvider) completeAnthropic(ctx context.Context, req CompletionRequest) (CompletionResponse, error) {
	payload := map[string]any{"model": first(req.Model, p.config.Model), "max_tokens": 4096, "messages": req.Messages}
	return p.postJSON(ctx, p.config.BaseURL+"/messages", payload, func(raw map[string]any) CompletionResponse {
		content := ""
		blocks, _ := raw["content"].([]any)
		if len(blocks) > 0 {
			b, _ := blocks[0].(map[string]any)
			content, _ = b["text"].(string)
		}
		return CompletionResponse{ID: stringValue(raw["id"]), Model: stringValue(raw["model"]), Content: content}
	})
}
func (p *HTTPProvider) completeGemini(ctx context.Context, req CompletionRequest) (CompletionResponse, error) {
	parts := make([]map[string]string, 0, len(req.Messages))
	for _, m := range req.Messages {
		parts = append(parts, map[string]string{"text": m.Content})
	}
	payload := map[string]any{"contents": []any{map[string]any{"role": "user", "parts": parts}}}
	url := strings.TrimRight(p.config.BaseURL, "/") + "/models/" + first(req.Model, p.config.Model) + ":generateContent?key=" + p.config.APIKey
	return p.postJSON(ctx, url, payload, func(raw map[string]any) CompletionResponse {
		content := ""
		candidates, _ := raw["candidates"].([]any)
		if len(candidates) > 0 {
			c, _ := candidates[0].(map[string]any)
			content = fmt.Sprint(c["content"])
		}
		return CompletionResponse{Model: first(req.Model, p.config.Model), Content: content}
	})
}
func (p *HTTPProvider) postJSON(ctx context.Context, url string, payload any, decode func(map[string]any) CompletionResponse) (CompletionResponse, error) {
	body, _ := json.Marshal(payload)
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return CompletionResponse{}, err
	}
	request.Header.Set("Content-Type", "application/json")
	if p.config.Protocol == ProtocolAnthropic {
		request.Header.Set("x-api-key", p.config.APIKey)
		request.Header.Set("anthropic-version", "2023-06-01")
	} else if p.config.Protocol != ProtocolGemini {
		request.Header.Set("Authorization", "Bearer "+p.config.APIKey)
	}
	response, err := p.client.Do(request)
	if err != nil {
		return CompletionResponse{}, err
	}
	defer response.Body.Close()
	if response.StatusCode/100 != 2 {
		return CompletionResponse{}, fmt.Errorf("provider %s returned HTTP %d", p.Name(), response.StatusCode)
	}
	var raw map[string]any
	if err = json.NewDecoder(response.Body).Decode(&raw); err != nil {
		return CompletionResponse{}, err
	}
	return decode(raw), nil
}
func (p *HTTPProvider) Stream(ctx context.Context, req CompletionRequest) (<-chan StreamEvent, error) {
	ch := make(chan StreamEvent)
	go func() {
		defer close(ch)
		result, err := p.Complete(ctx, req)
		if err != nil {
			ch <- StreamEvent{Type: "error", Error: err.Error()}
			return
		}
		for _, part := range strings.Fields(result.Content) {
			select {
			case <-ctx.Done():
				return
			case ch <- StreamEvent{Type: "delta", Delta: part + " "}:
			}
		}
		ch <- StreamEvent{Type: "done", Done: true}
	}()
	return ch, nil
}
func first(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
func stringValue(v any) string { s, _ := v.(string); return s }
