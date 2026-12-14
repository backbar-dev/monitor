// Package livemonitor broadcasts bounded measurements of the Monitor process.
package livemonitor

import (
	"context"
	"math"
	"runtime/metrics"
	"sync"
	"syscall"
	"time"
)

const (
	historyLimit = 60
	streamLimit  = 100
)

// Sample describes one observation of the Monitor process.
type Sample struct {
	Seq                   uint64    `json:"seq"`
	MeasuredAt            time.Time `json:"measured_at"`
	CPUPercent            *float64  `json:"cpu_percent"`
	MemoryBytes           uint64    `json:"memory_bytes"`
	IntervalMS            int       `json:"interval_ms"`
	SSEBodyBytesPerSecond *float64  `json:"sse_body_bytes_per_second"`
	SSEWindowMS           *float64  `json:"sse_window_ms"`
	SSEBodyBytes          *uint64   `json:"sse_body_bytes"`
}

// Hub samples the process once per interval, independently of its readers.
type Hub struct {
	mu      sync.Mutex
	ring    [historyLimit]Sample
	samples uint64
	drops   uint64
	streams map[chan Sample]struct{}

	sseMu      sync.Mutex
	ssePending uint64
	sseAt      time.Time
}

// New takes one initial sample. The caller runs Run for the lifetime of
// the active server, independently of HTTP requests.
func New() *Hub {
	h := &Hub{streams: make(map[chan Sample]struct{})}
	h.sample(&processSampler{}, time.Second)
	return h
}

func (h *Hub) Run(ctx context.Context) error {
	h.run(ctx, time.Second, &processSampler{})
	return nil
}

func (h *Hub) run(ctx context.Context, base time.Duration, process *processSampler) {
	interval := base
	timer := time.NewTimer(interval)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			if ctx.Err() != nil {
				return
			}
			pressure := h.sample(process, interval)
			interval = nextInterval(base, pressure)
			timer.Reset(interval)
		}
	}
}

func (h *Hub) sample(process *processSampler, interval time.Duration) bool {
	sample := process.sample(interval)
	h.sampleSSE(&sample, time.Now)
	return h.publish(sample)
}

// recordSSE counts body bytes accepted by a writer after its I/O returns.
func (h *Hub) recordSSE(n int) {
	if n <= 0 {
		return
	}
	h.sseMu.Lock()
	h.ssePending += uint64(n)
	h.sseMu.Unlock()
}

func (h *Hub) sampleSSE(sample *Sample, clock func() time.Time) {
	h.sseMu.Lock()
	current := clock()
	previous, accepted := h.sseAt, h.ssePending
	h.sseAt, h.ssePending = current, 0
	h.sseMu.Unlock()

	window := current.Sub(previous)
	if previous.IsZero() || window <= 0 {
		return
	}
	windowMS := float64(window) / float64(time.Millisecond)
	rate := float64(accepted) / window.Seconds()
	sample.SSEBodyBytes, sample.SSEWindowMS, sample.SSEBodyBytesPerSecond = &accepted, &windowMS, &rate
}

func nextInterval(base time.Duration, pressure bool) time.Duration {
	if pressure && base <= time.Duration(math.MaxInt64/2) {
		return 2 * base
	}
	return base
}

// Subscribe registers a one-sample mailbox. A slow subscriber loses its queued
// sample in favour of the latest one. Unsubscribe is safe to call repeatedly.
func (h *Hub) Subscribe() (chan Sample, func()) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.streams) >= streamLimit {
		return nil, nil
	}
	stream := make(chan Sample, 1)
	stream <- clone(h.latest())
	h.streams[stream] = struct{}{}
	return stream, func() {
		h.mu.Lock()
		delete(h.streams, stream)
		h.mu.Unlock()
	}
}

// Latest returns a copy of the current observation.
func (h *Hub) Latest() Sample {
	h.mu.Lock()
	defer h.mu.Unlock()
	return clone(h.latest())
}

func (h *Hub) latest() Sample {
	return h.ring[(h.samples-1)%historyLimit]
}

// Stats returns a snapshot of the sampler and stream counters.
func (h *Hub) Stats() map[string]any {
	h.mu.Lock()
	defer h.mu.Unlock()
	return map[string]any{
		"samples": h.samples,
		"drops":   h.drops,
		"streams": len(h.streams),
		"history": min(h.samples, historyLimit),
	}
}

func (h *Hub) publish(sample Sample) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.samples++
	sample.Seq = h.samples
	h.ring[(h.samples-1)%historyLimit] = sample
	before := h.drops
	for stream := range h.streams {
		next := clone(sample)
		select {
		case stream <- next:
			continue
		default:
		}
		select {
		case <-stream:
			h.drops++
		default:
		}
		// Only the sampler sends after initial registration. The competing
		// receiver may also have emptied the mailbox since the first select.
		select {
		case stream <- next:
		default:
		}
	}
	return h.drops != before
}

func clone(sample Sample) Sample {
	sample.CPUPercent = copyValue(sample.CPUPercent)
	sample.SSEBodyBytesPerSecond = copyValue(sample.SSEBodyBytesPerSecond)
	sample.SSEWindowMS = copyValue(sample.SSEWindowMS)
	sample.SSEBodyBytes = copyValue(sample.SSEBodyBytes)
	return sample
}

func copyValue[T any](value *T) *T {
	if value == nil {
		return nil
	}
	copied := *value
	return &copied
}

type processSampler struct {
	previousAt  time.Time
	previousCPU time.Duration
	hasCPU      bool
}

func (p *processSampler) sample(interval time.Duration) Sample {
	now := time.Now()
	var usage syscall.Rusage
	err := syscall.Getrusage(syscall.RUSAGE_SELF, &usage)
	var percent *float64
	if err == nil {
		used := time.Duration(usage.Utime.Nano()) + time.Duration(usage.Stime.Nano())
		if elapsed := now.Sub(p.previousAt); p.hasCPU && elapsed > 0 && used >= p.previousCPU {
			value := 100 * float64(used-p.previousCPU) / float64(elapsed)
			percent = &value
		}
		p.previousAt, p.previousCPU, p.hasCPU = now, used, true
	} else {
		p.hasCPU = false
	}

	memory := [2]metrics.Sample{
		{Name: "/memory/classes/total:bytes"},
		{Name: "/memory/classes/heap/released:bytes"},
	}
	metrics.Read(memory[:])
	total, released := memory[0].Value.Uint64(), memory[1].Value.Uint64()
	sample := Sample{
		MeasuredAt:  now.UTC(),
		CPUPercent:  percent,
		MemoryBytes: total - min(total, released),
		IntervalMS:  int(interval.Milliseconds()),
	}
	return sample
}
