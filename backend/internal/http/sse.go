package httpapi

import (
	"encoding/json"
	"fmt"
	"github.com/FlashPoint007/echolens/backend/internal/tasks"
	"net/http"
	"time"
)

func streamTask(w http.ResponseWriter, r *http.Request, get func() (tasks.Progress, bool)) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, 500, "SSE_UNSUPPORTED", "streaming is not supported")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	send := func(event string, value any) {
		data, _ := json.Marshal(value)
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, data)
		flusher.Flush()
	}
	if p, ok := get(); ok {
		send("task.snapshot", p)
	}
	for i := 0; i < 12; i++ {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			p, ok := get()
			if !ok {
				return
			}
			send("task.snapshot", p)
			if p.State == tasks.Completed || p.State == tasks.Cancelled || p.State == tasks.Failed {
				send("task.done", p)
				return
			}
		}
	}
	send("task.keepalive", map[string]bool{"done": true})
}
