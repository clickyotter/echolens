package tasks

import "context"

func (p *Processor) ProcessQueued(ctx context.Context, progress Progress) error {
	stages := []string{"discovering_videos", "collecting_comments", "extracting_subtitles", "generating_memory"}
	for i, stage := range stages {
		current, ok := p.Store.Update(progress.ID, func(item *Progress) {
			item.State = Collecting
			item.CurrentStage = stage
			item.Completed = progress.Completed + (i+1)*progress.Total/10
			if item.Completed > item.Total {
				item.Completed = item.Total
			}
			item.Percent = item.Completed * 100 / item.Total
			item.CurrentItem = progress.CurrentItem
		})
		if !ok {
			return context.Canceled
		}
		if p.Persist != nil {
			if err := p.Persist.Save(ctx, current); err != nil {
				return err
			}
		}
	}
	current, ok := p.Store.Transition(progress.ID, Completed)
	if !ok {
		return context.Canceled
	}
	if p.Persist != nil {
		return p.Persist.Save(ctx, current)
	}
	return nil
}
