package livemonitor

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	streamWriteLimit = 2 * time.Second
)

// Only process counters are public. No request or container metadata
// enters the stream. Register both GETs explicitly in the app router.
func (h *Hub) Snapshot(w http.ResponseWriter, r *http.Request) {
	if r.URL.RawQuery != "" || r.URL.ForceQuery {
		http.NotFound(w, r)
		return
	}
	h.serveSnapshot(w, r)
}

func (h *Hub) Stream(w http.ResponseWriter, r *http.Request) {
	if r.URL.RawQuery != "" || r.URL.ForceQuery {
		http.NotFound(w, r)
		return
	}
	h.serveLive(w, r)
}

func (h *Hub) serveSnapshot(w http.ResponseWriter, r *http.Request) {
	sample := h.Latest()
	tag := sampleETag(sample)
	w.Header().Set("ETag", tag)
	w.Header().Set("Cache-Control", "no-cache")
	for _, line := range r.Header.Values("If-None-Match") {
		for _, part := range strings.Split(line, ",") {
			match := strings.TrimSpace(part)
			if match == "*" || strings.TrimPrefix(match, "W/") == tag {
				w.WriteHeader(http.StatusNotModified)
				return
			}
		}
	}
	writeJSON(w, sample)
}

func sampleETag(sample Sample) string {
	return strconv.Quote(strconv.FormatUint(sample.Seq, 10) + "-" + sample.MeasuredAt.UTC().Format(time.RFC3339Nano))
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}

func (h *Hub) serveLive(w http.ResponseWriter, r *http.Request) {
	samples, unsubscribe := h.Subscribe()
	if samples == nil {
		http.Error(w, "live monitor unavailable", http.StatusServiceUnavailable)
		return
	}
	defer unsubscribe()

	controller := http.NewResponseController(w)
	if err := controller.SetWriteDeadline(time.Time{}); err != nil {
		http.Error(w, "live monitor unavailable", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no")

	streamEvents(r.Context(), w, controller, samples, h.recordSSE)
}

func streamEvents(ctx context.Context, w http.ResponseWriter, controller *http.ResponseController, samples <-chan Sample, record func(int)) {
	var last uint64
	first := true
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return
		case sample := <-samples:
			name := "change"
			if first || sample.Seq != last+1 {
				name = "snapshot"
			}
			if !writeEvent(w, controller, name, sample, record) {
				return
			}
			last, first = sample.Seq, false
		}
	}
}

func writeEvent(w http.ResponseWriter, controller *http.ResponseController, name string, sample Sample, record func(int)) bool {
	data, err := json.Marshal(sample)
	if err != nil || controller.SetWriteDeadline(time.Now().Add(streamWriteLimit)) != nil {
		return false
	}
	frame := fmt.Appendf(nil, "id: %d\nevent: %s\ndata: %s\n\n", sample.Seq, name, data)
	n, err := w.Write(frame)
	if n > 0 {
		record(n)
	}
	if err != nil || n != len(frame) {
		return false
	}
	if err := controller.Flush(); err != nil {
		return false
	}
	return controller.SetWriteDeadline(time.Time{}) == nil
}
