package ai

import "context"

type Route struct {
	Task     string
	Provider string
	Model    string
}
type Router struct {
	registry *Registry
	routes   map[string][]Route
}

func NewRouter(registry *Registry, routes map[string][]Route) *Router {
	return &Router{registry: registry, routes: routes}
}
func (r *Router) Complete(ctx context.Context, task string, req CompletionRequest) (CompletionResponse, string, error) {
	var last error
	for _, route := range r.routes[task] {
		p, ok := r.registry.Get(route.Provider)
		if !ok {
			continue
		}
		req.Model = first(route.Model, req.Model)
		result, err := p.Complete(ctx, req)
		if err == nil {
			return result, p.Name(), nil
		}
		last = err
	}
	if last != nil {
		return CompletionResponse{}, "", last
	}
	return CompletionResponse{}, "", context.Canceled
}
func (r *Router) Stream(ctx context.Context, task string, req CompletionRequest) (<-chan StreamEvent, string, error) {
	for _, route := range r.routes[task] {
		p, ok := r.registry.Get(route.Provider)
		if !ok {
			continue
		}
		req.Model = first(route.Model, req.Model)
		ch, err := p.Stream(ctx, req)
		if err == nil {
			return ch, p.Name(), nil
		}
	}
	return nil, "", context.Canceled
}
