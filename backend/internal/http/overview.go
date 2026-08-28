package httpapi

import (
	"context"
	"net/http"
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
	for _, video := range videos {
		s.content.PutVideo(video)
		if s.contentRepo != nil {
			_ = s.contentRepo.SaveVideo(context.Background(), video)
		}
		if video.AID > 0 {
			comments, commentErr := s.bilibili.FetchComments(context.Background(), video.BVID, video.AID, 1)
			if commentErr == nil && s.corpusRepo != nil {
				for _, artifact := range comments {
					_ = s.corpusRepo.Save(context.Background(), artifact)
				}
			}
		}
	}
	s.tasksList(w, r)
}
