package collector

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/FlashPoint007/echolens/backend/internal/content"
	"net/http"
	"net/url"
	"time"
)

type BilibiliClient struct {
	BaseURL string
	HTTP    *http.Client
}

func NewBilibiliClient(base string) *BilibiliClient {
	if base == "" {
		base = "https://api.bilibili.com"
	}
	return &BilibiliClient{BaseURL: base, HTTP: &http.Client{Timeout: 15 * time.Second}}
}

type envelope struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func (c *BilibiliClient) get(ctx context.Context, path string, q url.Values, out any) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+path+"?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	response, err := c.HTTP.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode/100 != 2 {
		return fmt.Errorf("bilibili HTTP %d", response.StatusCode)
	}
	var e envelope
	if err = json.NewDecoder(response.Body).Decode(&e); err != nil {
		return err
	}
	if e.Code != 0 {
		return fmt.Errorf("bilibili API %d: %s", e.Code, e.Message)
	}
	return json.Unmarshal(e.Data, out)
}
func (c *BilibiliClient) FetchVideo(ctx context.Context, bvid string) (content.Video, error) {
	var data struct {
		BVID  string `json:"bvid"`
		AID   int64  `json:"aid"`
		Pages []struct {
			CID int64 `json:"cid"`
		} `json:"pages"`
		Title    string `json:"title"`
		Duration int    `json:"duration"`
		Owner    struct {
			MID int64 `json:"mid"`
		} `json:"owner"`
	}
	if err := c.get(ctx, "/x/web-interface/view", url.Values{"bvid": {bvid}}, &data); err != nil {
		return content.Video{}, err
	}
	return content.Video{BVID: data.BVID, AID: data.AID, CID: firstCID(data.Pages), CreatorUID: fmt.Sprint(data.Owner.MID), Title: data.Title, Duration: data.Duration, Status: "pending"}, nil
}
func firstCID(pages []struct {
	CID int64 `json:"cid"`
}) int64 {
	if len(pages) == 0 {
		return 0
	}
	return pages[0].CID
}

func (c *BilibiliClient) FetchVideos(ctx context.Context, uid string, page, pageSize int) ([]content.Video, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 50 {
		pageSize = 30
	}
	var data struct {
		List struct {
			VList []struct {
				BVID   string `json:"bvid"`
				AID    int64  `json:"aid"`
				Title  string `json:"title"`
				Length string `json:"length"`
				Play   int    `json:"play"`
			} `json:"vlist"`
		} `json:"list"`
	}
	if err := c.get(ctx, "/x/space/arc/search", url.Values{"mid": {uid}, "pn": {fmt.Sprint(page)}, "ps": {fmt.Sprint(pageSize)}}, &data); err != nil {
		return nil, err
	}
	videos := make([]content.Video, 0, len(data.List.VList))
	for _, item := range data.List.VList {
		videos = append(videos, content.Video{BVID: item.BVID, AID: item.AID, CreatorUID: uid, Title: item.Title, FeedbackCount: item.Play, Status: "pending"})
	}
	return videos, nil
}

func (c *BilibiliClient) FetchCreator(ctx context.Context, uid string) (content.Creator, error) {
	var data struct {
		Name string `json:"name"`
		Face string `json:"face"`
		Mid  int64  `json:"mid"`
	}
	if err := c.get(ctx, "/x/space/wbi/acc/info", url.Values{"mid": {uid}}, &data); err != nil {
		return content.Creator{}, err
	}
	return content.Creator{UID: fmt.Sprint(data.Mid), Name: data.Name, AvatarURL: data.Face, Readiness: "initializing"}, nil
}
