package httpapi

import (
	"context"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/FlashPoint007/echolens/backend/internal/content"
)

func TestFeedbackSampling(t *testing.T) {
	s := NewServer()
	s.corpus.Put(content.NewCorpusArtifact("other", "comment", "test", "other"))
	s.corpus.Put(content.NewCorpusArtifact("video", "subtitle", "test", "subtitle"))
	r := httptest.NewRequest("POST", "/v1/analysis", strings.NewReader(`{"bvid":"video","includeFeedback":true}`))
	w := httptest.NewRecorder()
	s.analysisHandler(w, r)
	if w.Code != 422 {
		t.Fatal("expected missing feedback error")
	}
	for i := 0; i < 24; i++ {
		s.corpus.Put(content.NewCorpusArtifact("video", "comment", "test", fmt.Sprint(i)+strings.Repeat("好", 300)))
	}
	s.corpus.Put(content.NewCorpusArtifact("video", "danmaku", "test", "  精彩  "))
	sample, err := s.feedbackSample(context.Background(), "video")
	if err != nil || len(sample) != 2 || len(sample["comment"]) != 20 || len(sample["danmaku"]) != 1 || sample["danmaku"][0] != "精彩" {
		t.Fatal("unexpected sample")
	}
	for _, text := range sample["comment"] {
		if len([]rune(text)) != 200 {
			t.Fatal("unexpected text length")
		}
	}
}
