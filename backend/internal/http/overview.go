package httpapi

import (
	"context"
	"github.com/FlashPoint007/echolens/backend/internal/content"
	"net/http"
	"strconv"
	"strings"
)

func (s *Server) overviewHandler(w http.ResponseWriter, r *http.Request) {
	uid := r.URL.Query().Get("creatorUid")
	writeJSON(w, 200, s.content.Overview(uid))
}
func (s *Server) historyHandler(w http.ResponseWriter, r *http.Request) {
	uid := r.URL.Query().Get("creatorUid")
	writeJSON(w, 200, map[string]any{"items": s.content.History(uid)})
}
func (s *Server) saveCorpus(items []content.CorpusArtifact) {
	for _, item := range items {
		if s.corpus.Put(item) && s.corpusRepo != nil {
			_ = s.corpusRepo.Save(context.Background(), item)
		}
	}
}

func (s *Server) importCreatorHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, 405, "METHOD_NOT_ALLOWED", "use POST")
		return
	}
	uid := strings.TrimSpace(r.URL.Query().Get("uid"))
	if uid == "" {
		uid = "946974"
	}
	creator, err := s.bilibili.FetchCreator(context.Background(), uid)
	if err != nil {
		writeError(w, 502, "CREATOR_FETCH_FAILED", err.Error())
		return
	}
	s.content.PutCreator(creator)
	if s.contentRepo != nil {
		_ = s.contentRepo.SaveCreator(context.Background(), creator)
	}
	videos, err := s.bilibili.FetchVideos(context.Background(), uid, 1, 30)
	if err != nil {
		writeError(w, 502, "VIDEO_LIST_FETCH_FAILED", err.Error())
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("corpusLimit"))
	if limit <= 0 {
		limit = 3
	}
	if limit > 10 {
		limit = 10
	}
	for index, video := range videos {
		if index < limit {
			if detail, detailErr := s.bilibili.FetchVideo(context.Background(), video.BVID); detailErr == nil {
				video.AID = detail.AID
				video.CID = detail.CID
				video.Duration = detail.Duration
			}
		}
		s.content.PutVideo(video)
		if s.contentRepo != nil {
			_ = s.contentRepo.SaveVideo(context.Background(), video)
		}
		if index >= limit {
			continue
		}
		if video.AID > 0 {
			comments, _ := s.bilibili.FetchComments(context.Background(), video.BVID, video.AID, 1)
			s.saveCorpus(comments)
		}
		if video.CID > 0 {
			danmaku, _ := s.bilibili.FetchDanmaku(context.Background(), video.BVID, video.CID)
			s.saveCorpus(danmaku)
			tracks, _ := s.bilibili.FetchSubtitleTracks(context.Background(), video.BVID, video.CID)
			for _, track := range tracks {
				if subtitle, subtitleErr := s.bilibili.FetchSubtitleText(context.Background(), video.BVID, track); subtitleErr == nil {
					s.saveCorpus([]content.CorpusArtifact{subtitle})
				}
			}
		}
	}
	s.tasksList(w, r)
}
