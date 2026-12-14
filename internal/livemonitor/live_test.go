package livemonitor

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSharedSampler(t *testing.T) {
	hub := New()
	a, closeA := hub.Subscribe()
	defer closeA()
	b, closeB := hub.Subscribe()
	defer closeB()
	initial := <-a
	if first := <-b; initial.Seq != first.Seq || initial.IntervalMS != 1000 {
		t.Fatal("different initial snapshots")
	}
	hub.recordSSE(100)
	p := processSampler{}
	hub.sample(&p, time.Second)
	second := <-a
	hub.sample(&p, time.Second)
	latest := <-b
	if second.Seq+1 != latest.Seq || latest.CPUPercent == nil || second.SSEBodyBytes == nil || *second.SSEBodyBytes != 100 || hub.Stats()["drops"] != uint64(1) {
		t.Fatal("invalid interval or slow reader affected other subscriber")
	}
	closeA()
	closeB()
	if hub.Stats()["streams"] != 0 {
		t.Fatal("subscriber leak")
	}
}

func TestConditionalSnapshot(t *testing.T) {
	hub := New()
	r := httptest.NewRequest("GET", "/api/monitor/v1/live/snapshot", nil)
	w := httptest.NewRecorder()
	hub.Snapshot(w, r)
	if w.Code != 200 || w.Header().Get("ETag") == "" || !strings.Contains(w.Body.String(), "memory_bytes") {
		t.Fatal(w)
	}
	r.Header.Set("If-None-Match", w.Header().Get("ETag"))
	w = httptest.NewRecorder()
	hub.Snapshot(w, r)
	if w.Code != http.StatusNotModified || w.Body.Len() != 0 {
		t.Fatal(w)
	}
}

type streamWriter struct {
	*httptest.ResponseRecorder
	cancel context.CancelFunc
}

func (w streamWriter) SetWriteDeadline(time.Time) error { return nil }
func (w streamWriter) FlushError() error                { w.cancel(); return nil }

func TestStreamAndDisconnect(t *testing.T) {
	h := New()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	w := streamWriter{httptest.NewRecorder(), cancel}
	h.Stream(w, httptest.NewRequest("GET", "/api/monitor/v1/live", nil).WithContext(ctx))
	if w.Header().Get("Content-Type") != "text/event-stream" || !strings.Contains(w.Body.String(), "event: snapshot\ndata: {") || h.Stats()["streams"] != 0 {
		t.Fatal(w.Body.String())
	}
}
