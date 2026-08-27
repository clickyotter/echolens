package tasks

import (
	"context"
	"time"
)

type Processor struct {
	Store   *Store
	Persist Persister
}

func (p *Processor) Start(ctx context.Context, id string) {
	go func() {
		ticker := time.NewTicker(700 * time.Millisecond)
		defer ticker.Stop()
		for step := 0; step < 4; step++ {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				progress, ok := p.Store.Update(id, func(item *Progress) {
					item.Completed += item.Total / 10
					if item.Completed > item.Total {
						item.Completed = item.Total
					}
					item.Percent = item.Completed * 100 / item.Total
					item.CurrentStage = []string{"discovering_videos", "collecting_comments", "extracting_subtitles", "generating_memory"}[step]
					item.CurrentItem = "BV1ECHO-" + string(rune('A'+step))
				})
				if ok && p.Persist != nil {
					_ = p.Persist.Save(ctx, progress)
				}
			}
		}
		progress, ok := p.Store.Transition(id, Completed)
		if ok && p.Persist != nil {
			_ = p.Persist.Save(ctx, progress)
		}
	}()
}
