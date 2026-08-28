package collector

import (
	"context"
	"encoding/xml"
	"fmt"
	"github.com/FlashPoint007/echolens/backend/internal/content"
	"io"
	"net/http"
)

type danmakuItem struct {
	Text string `xml:",chardata"`
}
type danmakuDoc struct {
	Items []danmakuItem `xml:"d"`
}

func (c *BilibiliClient) FetchDanmaku(ctx context.Context, bvid string, cid int64) ([]content.CorpusArtifact, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/x/v1/dm/list.so?oid="+fmt.Sprint(cid), nil)
	if err != nil {
		return nil, err
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode/100 != 2 {
		return nil, fmt.Errorf("bilibili danmaku HTTP %d", res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	var doc danmakuDoc
	if err = xml.Unmarshal(body, &doc); err != nil {
		return nil, err
	}
	out := make([]content.CorpusArtifact, 0, len(doc.Items))
	for _, item := range doc.Items {
		if item.Text != "" {
			out = append(out, content.NewCorpusArtifact(bvid, "danmaku", "bilibili", item.Text))
		}
	}
	return out, nil
}
