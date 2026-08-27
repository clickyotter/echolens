package httpapi

import (
	"encoding/json"
	"fmt"
	"github.com/FlashPoint007/echolens/backend/internal/tasks"
	"net/http"
	"time"
)

func streamTask(w http.ResponseWriter, r *http.Request, p tasks.Progress) {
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
	send("task.snapshot", p)
	for i := 0; i < 3; i++ {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			send("task.snapshot", p)
		}
	}
	send("task.keepalive", map[string]bool{"done": true})
}
