package httpapi

import (
	"context"
	"github.com/FlashPoint007/echolens/backend/internal/tasks"
)

func (s *Server) ProcessQueuedTask(ctx context.Context, p tasks.Progress) error {
	return s.processor.ProcessQueued(ctx, p)
}
