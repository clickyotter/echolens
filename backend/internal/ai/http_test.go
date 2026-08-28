package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOpenAICompatibleProvider(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer sk-test" {
			t.Fatalf("unexpected request: %s %s", r.URL.Path, r.Header.Get("Authorization"))
		}
		w.Header().Set("content-type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"id": "x", "model": "m", "choices": []any{map[string]any{"message": map[string]string{"content": "ok"}}}})
	}))
	defer server.Close()
	p := NewHTTPProvider(Config{Name: "openai", Protocol: ProtocolOpenAICompatible, BaseURL: server.URL + "/v1", APIKey: "sk-test", Model: "m"})
	res, err := p.Complete(context.Background(), CompletionRequest{Messages: []Message{{Role: "user", Content: "hi"}}})
	if err != nil || res.Content != "ok" {
		t.Fatalf("unexpected: %#v %v", res, err)
	}
}
func TestAnthropicProvider(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/messages" || r.Header.Get("x-api-key") != "ak-test" || r.Header.Get("anthropic-version") == "" {
			t.Fatal("missing anthropic headers")
		}
		w.Header().Set("content-type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"id": "x", "model": "claude", "content": []any{map[string]string{"text": "reply"}}})
	}))
	defer server.Close()
	p := NewHTTPProvider(Config{Name: "anthropic", Protocol: ProtocolAnthropic, BaseURL: server.URL, APIKey: "ak-test", Model: "claude"})
	res, err := p.Complete(context.Background(), CompletionRequest{Messages: []Message{{Role: "user", Content: "hi"}}})
	if err != nil || res.Content != "reply" {
		t.Fatalf("unexpected: %#v %v", res, err)
	}
}
func TestGeminiProvider(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.RawQuery, "key=gk-test") || r.URL.Path != "/models/gemini:generateContent" {
			t.Fatal("unexpected Gemini request: " + r.URL.String())
		}
		w.Header().Set("content-type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"candidates": []any{map[string]any{"content": "gemini reply"}}})
	}))
	defer server.Close()
	p := NewHTTPProvider(Config{Name: "gemini", Protocol: ProtocolGemini, BaseURL: server.URL, APIKey: "gk-test", Model: "gemini"})
	res, err := p.Complete(context.Background(), CompletionRequest{Messages: []Message{{Role: "user", Content: "hi"}}})
	if err != nil || !strings.Contains(res.Content, "gemini") {
		t.Fatalf("unexpected: %#v %v", res, err)
	}
}
