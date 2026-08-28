package collector

import (
	"context"
	"fmt"
	"github.com/FlashPoint007/echolens/backend/internal/content"
	"net/url"
)

type SubtitleTrack struct {
	ID  int64  `json:"id"`
	URL string `json:"subtitle_url"`
	Lan string `json:"lan_doc"`
}

func (c *BilibiliClient) FetchSubtitleTracks(ctx context.Context, bvid string, cid int64) ([]content.CorpusArtifact, error) {
	var data struct {
		Subtitle struct {
			List []SubtitleTrack `json:"list"`
		} `json:"subtitle"`
	}
	if err := c.get(ctx, "/x/player/v2", url.Values{"bvid": {bvid}, "cid": {fmt.Sprint(cid)}}, &data); err != nil {
		return nil, err
	}
	out := make([]content.CorpusArtifact, 0, len(data.Subtitle.List))
	for _, track := range data.Subtitle.List {
		if track.URL != "" {
			out = append(out, content.NewCorpusArtifact(bvid, "subtitle", track.Lan, track.URL))
		}
	}
	return out, nil
}
