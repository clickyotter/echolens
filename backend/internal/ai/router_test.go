package ai

import (
	"context"
	"testing"
)

func TestRouterUsesConfiguredProvider(t *testing.T) {
	r := NewRegistry()
	r.Register(NewMockProvider(Config{Name: "mock", Protocol: ProtocolOpenAICompatible}))
	router := NewRouter(r, map[string][]Route{"analysis": {{Provider: "mock", Model: "test"}}})
	result, name, err := router.Complete(context.Background(), "analysis", CompletionRequest{Messages: []Message{{Role: "user", Content: "hello"}}})
	if err != nil || name != "mock" || result.Content == "" {
		t.Fatalf("unexpected route result: %#v %s %v", result, name, err)
	}
}
