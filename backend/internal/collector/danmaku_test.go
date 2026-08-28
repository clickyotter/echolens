package collector

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchDanmakuXML(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("oid") != "7" {
			t.Fatal("missing cid")
		}
		w.Write([]byte(`<?xml version="1.0"?><i><d p="">第一条弹幕</d><d p="">第二条弹幕</d></i>`))
	}))
	defer s.Close()
	items, err := NewBilibiliClient(s.URL).FetchDanmaku(context.Background(), "BV1", 7)
	if err != nil || len(items) != 2 || items[0].Content != "第一条弹幕" {
		t.Fatalf("unexpected: %#v %v", items, err)
	}
}
