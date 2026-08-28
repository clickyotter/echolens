package httpapi

import (
	"context"
	"github.com/FlashPoint007/echolens/backend/internal/content"
	"github.com/FlashPoint007/echolens/backend/internal/tasks"
)

func (s *Server) ProcessQueuedTask(ctx context.Context, p tasks.Progress) error {
	if p.CreatorUID != "" {
		creator, err := s.bilibili.FetchCreator(ctx, p.CreatorUID)
		if err != nil {
			return err
		}
		s.content.PutCreator(creator)
		if s.contentRepo != nil {
			if err = s.contentRepo.SaveCreator(ctx, creator); err != nil {
				return err
			}
		}
		videos, err := s.bilibili.FetchVideos(ctx, p.CreatorUID, 1, 30)
		if err != nil {
			return err
		}
		for _, video := range videos {
			if detail, e := s.bilibili.FetchVideo(ctx, video.BVID); e == nil {
				video.AID = detail.AID
				video.CID = detail.CID
				video.Duration = detail.Duration
			}
			s.content.PutVideo(video)
			if s.contentRepo != nil {
				if err = s.contentRepo.SaveVideo(ctx, video); err != nil {
					return err
				}
			}
			if video.AID > 0 {
				items, _ := s.bilibili.FetchComments(ctx, video.BVID, video.AID, 1)
				s.saveQueuedCorpus(ctx, items)
			}
			if video.CID > 0 {
				items, _ := s.bilibili.FetchDanmaku(ctx, video.BVID, video.CID)
				s.saveQueuedCorpus(ctx, items)
			}
		}
	}
	return s.processor.ProcessQueued(ctx, p)
}
func (s *Server) saveQueuedCorpus(ctx context.Context, items []content.CorpusArtifact) {
	for _, item := range items {
		if s.corpus.Put(item) && s.corpusRepo != nil {
			_ = s.corpusRepo.Save(ctx, item)
		}
	}
}
