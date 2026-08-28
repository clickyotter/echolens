package collector

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchVideoMapsPublicResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json")
		w.Write([]byte(`{"code":0,"message":"0","data":{"bvid":"BVTEST","title":"测试视频","duration":123,"owner":{"mid":946974}}}`))
	}))
	defer server.Close()
	v, err := NewBilibiliClient(server.URL).FetchVideo(context.Background(), "BVTEST")
	if err != nil {
		t.Fatal(err)
	}
	if v.BVID != "BVTEST" || v.CreatorUID != "946974" || v.Duration != 123 {
		t.Fatalf("unexpected video: %#v", v)
	}
}
func TestFetchVideosMapsList(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json")
		w.Write([]byte(`{"code":0,"message":"0","data":{"list":{"vlist":[{"bvid":"BV1","title":"视频一","length":"03:12","play":99}]}}}`))
	}))
	defer server.Close()
	videos, err := NewBilibiliClient(server.URL).FetchVideos(context.Background(), "9", 1, 30)
	if err != nil || len(videos) != 1 || videos[0].BVID != "BV1" || videos[0].FeedbackCount != 99 {
		t.Fatalf("unexpected videos: %#v %v", videos, err)
	}
}

func TestFetchCommentsUsesAidAndMapsText(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("oid") != "123" {
			t.Fatalf("unexpected oid: %s", r.URL.Query().Get("oid"))
		}
		w.Write([]byte(`{"code":0,"message":"0","data":{"replies":[{"rpid":1,"content":{"message":"好看"},"like":8}]}}`))
	}))
	defer server.Close()
	items, err := NewBilibiliClient(server.URL).FetchComments(context.Background(), "BV1", 123, 1)
	if err != nil || len(items) != 1 || items[0].Content != "好看" {
		t.Fatalf("unexpected comments: %#v %v", items, err)
	}
}

func TestFetchCreatorRejectsAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"code":-404,"message":"not found","data":null}`))
	}))
	defer server.Close()
	if _, err := NewBilibiliClient(server.URL).FetchCreator(context.Background(), "1"); err == nil {
		t.Fatal("expected api error")
	}
}
