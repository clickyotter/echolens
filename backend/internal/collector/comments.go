package collector

import (
	"context"
	"fmt"
	"github.com/FlashPoint007/echolens/backend/internal/content"
	"net/url"
)

type Comment struct {
	Rpid    int64 `json:"rpid"`
	Content struct {
		Message string `json:"message"`
	} `json:"content"`
	Like int `json:"like"`
}

func (c *BilibiliClient) FetchComments(ctx context.Context, bvid string, aid int64, page int) ([]content.CorpusArtifact, error) {
	if page < 1 {
		page = 1
	}
	var data struct {
		Replies []Comment `json:"replies"`
	}
	if err := c.get(ctx, "/x/v2/reply", url.Values{"type": {"1"}, "oid": {fmt.Sprint(aid)}, "pn": {fmt.Sprint(page)}, "sort": {"2"}}, &data); err != nil {
		return nil, err
	}
	out := make([]content.CorpusArtifact, 0, len(data.Replies))
	for _, item := range data.Replies {
		out = append(out, content.NewCorpusArtifact(bvid, "comment", "bilibili", item.Content.Message))
	}
	return out, nil
}
