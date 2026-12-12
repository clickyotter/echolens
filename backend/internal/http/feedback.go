package httpapi

import (
	"context"
	"strings"
)

func (s *Server) feedbackSample(ctx context.Context, bvid string) (map[string][]string, error) {
	sample := make(map[string][]string)
	for _, kind := range []string{"comment", "danmaku"} {
		items := s.corpus.List(bvid, kind)
		if len(items) == 0 && s.corpusRepo != nil {
			var err error
			items, err = s.corpusRepo.List(ctx, bvid, kind)
			if err != nil {
				return nil, err
			}
		}
		for _, item := range items {
			text := []rune(strings.TrimSpace(item.Content))
			if len(text) == 0 {
				continue
			}
			if len(text) > 200 {
				text = text[:200]
			}
			sample[kind] = append(sample[kind], string(text))
			if len(sample[kind]) == 20 {
				break
			}
		}
	}
	return sample, nil
}
