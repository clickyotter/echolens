package collector

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/FlashPoint007/echolens/backend/internal/content"
	"io"
	"net/http"
	"net/url"
	"strings"
)

type SubtitleTrack struct {
	ID  int64  `json:"id"`
	URL string `json:"subtitle_url"`
	Lan string `json:"lan_doc"`
}

func (c *BilibiliClient) FetchSubtitleTracks(ctx context.Context, bvid string, cid int64) ([]SubtitleTrack, error) {
	var data struct {
		Subtitle struct {
			List []SubtitleTrack `json:"list"`
		} `json:"subtitle"`
	}
	if err := c.get(ctx, "/x/player/v2", url.Values{"bvid": {bvid}, "cid": {fmt.Sprint(cid)}}, &data); err != nil {
		return nil, err
	}
	return data.Subtitle.List, nil
}
func (c *BilibiliClient) FetchSubtitleText(ctx context.Context, bvid string, track SubtitleTrack) (content.CorpusArtifact, error) {
	rawURL := strings.TrimSpace(track.URL)
	if strings.HasPrefix(rawURL, "//") {
		rawURL = "https:" + rawURL
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return content.CorpusArtifact{}, err
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return content.CorpusArtifact{}, err
	}
	defer res.Body.Close()
	if res.StatusCode/100 != 2 {
		return content.CorpusArtifact{}, fmt.Errorf("subtitle HTTP %d", res.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return content.CorpusArtifact{}, err
	}
	var data struct {
		Body []struct {
			Content string `json:"content"`
		} `json:"body"`
	}
	if err = json.Unmarshal(raw, &data); err != nil {
		return content.CorpusArtifact{}, err
	}
	lines := make([]string, 0, len(data.Body))
	for _, line := range data.Body {
		if line.Content != "" {
			lines = append(lines, line.Content)
		}
	}
	return content.NewCorpusArtifact(bvid, "subtitle", track.Lan, strings.Join(lines, "\n")), nil
}
