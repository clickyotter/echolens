package httpapi

import (
	"context"
	"encoding/json"
	"github.com/FlashPoint007/echolens/backend/internal/tasks"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakeQueue struct{ items []tasks.Progress }

func (q *fakeQueue) Enqueue(_ context.Context, p tasks.Progress) error {
	q.items = append(q.items, p)
	return nil
}
func TestTaskCreationEnqueuesWhenConfigured(t *testing.T) {
	q := &fakeQueue{}
	s := newServerWithRepos(nil, nil, nil, q)
	req := httptest.NewRequest(http.MethodPost, "/v1/tasks", nil)
	res := httptest.NewRecorder()
	s.Routes().ServeHTTP(res, req)
	if res.Code != http.StatusAccepted || len(q.items) != 1 {
		t.Fatalf("status=%d queued=%d", res.Code, len(q.items))
	}
	var p tasks.Progress
	if err := json.Unmarshal(res.Body.Bytes(), &p); err != nil || p.ID == "" {
		t.Fatalf("invalid task response: %v %s", err, res.Body.String())
	}
}
func TestCorsAllowsChromeExtensionOrigin(t *testing.T) {
	req := httptest.NewRequest(http.MethodOptions, "/healthz", nil)
	req.Header.Set("Origin", "chrome-extension://test-extension")
	res := httptest.NewRecorder()
	NewServer().Routes().ServeHTTP(res, req)
	if res.Code != http.StatusNoContent || res.Header().Get("Access-Control-Allow-Origin") != "chrome-extension://test-extension" {
		t.Fatalf("unexpected cors: %d %q", res.Code, res.Header().Get("Access-Control-Allow-Origin"))
	}
}

func TestTaskCreationUsesLocalProcessorWithoutQueue(t *testing.T) {
	s := NewServer()
	req := httptest.NewRequest(http.MethodPost, "/v1/tasks", nil)
	res := httptest.NewRecorder()
	s.Routes().ServeHTTP(res, req)
	if res.Code != http.StatusAccepted {
		t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
	}
}

func TestVaultKeyDefaultsAndConfiguration(t *testing.T) {
	first, second := vaultKey(""), vaultKey("")
	if len(first) != 32 || len(second) != 32 || string(first) == string(second) {
		t.Fatal("expected distinct 32-byte keys")
	}
	if string(vaultKey(string(first))) != string(first) {
		t.Fatal("configured key was not preserved")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("invalid configuration should stop startup")
		}
	}()
	vaultKey("short")
}
