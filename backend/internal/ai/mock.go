package ai

import (
	"context"
	"fmt"
)

type MockProvider struct{ config Config }

func NewMockProvider(c Config) *MockProvider { return &MockProvider{config: c} }
func (p *MockProvider) Name() string         { return p.config.Name }
func (p *MockProvider) Protocol() Protocol   { return p.config.Protocol }
func (p *MockProvider) Capabilities(context.Context) Capabilities {
	return Capabilities{Chat: true, Stream: true, Embeddings: true, StructuredOutput: true}
}
func (p *MockProvider) Complete(ctx context.Context, req CompletionRequest) (CompletionResponse, error) {
	select {
	case <-ctx.Done():
		return CompletionResponse{}, ctx.Err()
	default:
	}
	return CompletionResponse{ID: "mock-1", Model: req.Model, Content: fmt.Sprintf("EchoLens mock response for %d messages", len(req.Messages)), InputTokens: 12, OutputTokens: 8}, nil
}
func (p *MockProvider) Stream(ctx context.Context, req CompletionRequest) (<-chan StreamEvent, error) {
	out := make(chan StreamEvent, 3)
	go func() {
		defer close(out)
		for _, d := range []string{"正在理解观众语料", "，整理内容反馈", "，这是一个 mock 回复。"} {
			select {
			case <-ctx.Done():
				out <- StreamEvent{Type: "error", Error: ctx.Err().Error()}
				return
			case out <- StreamEvent{Type: "delta", Delta: d}:
			}
		}
		out <- StreamEvent{Type: "done", Done: true}
	}()
	return out, nil
}
