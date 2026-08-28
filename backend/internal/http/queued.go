package httpapi

import (
	"context"
	"fmt"
	"github.com/FlashPoint007/echolens/backend/internal/ai"
	"github.com/FlashPoint007/echolens/backend/internal/content"
	"github.com/FlashPoint007/echolens/backend/internal/tasks"
	"time"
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
	if p.CreatorUID != "" {
		videos := s.content.Videos(p.CreatorUID)
		comments, danmaku, subtitles := 0, 0, 0
		for _, video := range videos {
			comments += s.corpus.Count(video.BVID, "comment")
			danmaku += s.corpus.Count(video.BVID, "danmaku")
			subtitles += s.corpus.Count(video.BVID, "subtitle")
		}
		if updated, ok := s.tasks.Update(p.ID, func(item *tasks.Progress) {
			item.Comments = comments
			item.Danmaku = danmaku
			item.Subtitles = subtitles
			item.Total = len(videos)
			item.Completed = len(videos)
			item.Percent = 100
		}); ok && s.persister != nil {
			_ = s.persister.Save(ctx, updated)
		}
		if len(videos) > 0 {
			result, provider, err := s.router.Complete(ctx, "analysis", ai.CompletionRequest{Messages: []ai.Message{{Role: "user", Content: fmt.Sprintf("请分析视频 %s 的观众反馈并输出结构化报告。", videos[0].BVID)}}})
			if err != nil {
				return err
			}
			report := content.Report{RunID: fmt.Sprintf("run-%d", time.Now().UnixNano()), BVID: videos[0].BVID, Summary: result.Content, Strengths: []string{}, Weaknesses: []string{}, Suggestions: []string{}, Sentiment: map[string]float64{}}
			if generated, valid, _ := content.ParseGeneratedReport(result.Content); valid {
				report.Score = generated.Score
				report.Summary = generated.Summary
				report.Strengths = generated.Strengths
				report.Weaknesses = generated.Weaknesses
				report.Suggestions = generated.Suggestions
				report.Sentiment = generated.Sentiment
			}
			s.content.PutReport(report)
			if s.contentRepo != nil {
				if err := s.contentRepo.SaveReport(ctx, report); err != nil {
					return err
				}
			}
			_ = provider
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
