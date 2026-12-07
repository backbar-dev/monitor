package evidence

// The operational timeline and request traffic, from collector 0.2. Both
// files are optional: an older collector publishes neither, and the pages
// then say the evidence is not yet collected.

// KindTimeline names timeline.json.
const KindTimeline = "operational timeline"

// TimelineSource is one source of events, and whether it was read.
type TimelineSource struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
}

// EventEvidence names what an event rests on.
type EventEvidence struct {
	Kind string  `json:"kind"`
	Ref  *string `json:"ref"`
}

// Event is one dated operational event. Successes of one kind on one day
// may be merged, with a count; a failure is never merged.
type Event struct {
	ID       string        `json:"id"`
	At       string        `json:"at"`
	FirstAt  *string       `json:"first_at"`
	Count    int           `json:"count"`
	Kind     string        `json:"kind"`
	Detail   *string       `json:"detail"`
	Outcome  string        `json:"outcome"`
	App      *string       `json:"app"`
	Release  *string       `json:"release"`
	Evidence EventEvidence `json:"evidence"`
	Reason   *string       `json:"reason"`
}

// Timeline is timeline.json.
type Timeline struct {
	Schema      string           `json:"schema"`
	Kind        string           `json:"kind"`
	GeneratedAt string           `json:"generated_at"`
	Sources     []TimelineSource `json:"sources"`
	Events      []Event          `json:"events"`
}

// TrafficRow is one app's (or other's, or the total's) requests in a window.
type TrafficRow struct {
	Name             string `json:"name"`
	Requests         Metric `json:"requests"`
	RatePerMinute    Metric `json:"rate_per_minute"`
	ErrorShare       Metric `json:"error_share"`
	ClientErrorShare Metric `json:"client_error_share"`
	P50              Metric `json:"p50_ms"`
	P95              Metric `json:"p95_ms"`
	P99              Metric `json:"p99_ms"`
}

// TrafficWindow is one view of the traffic.
type TrafficWindow struct {
	Name        string                   `json:"name"`
	From        string                   `json:"from"`
	To          string                   `json:"to"`
	StepSeconds int                      `json:"step_seconds"`
	Apps        []TrafficRow             `json:"apps"`
	Other       TrafficRow               `json:"other"`
	Total       TrafficRow               `json:"total"`
	Series      map[string][][2]*float64 `json:"series"`
}

// Traffic is traffic.json: live, organic requests through the proxy.
type Traffic struct {
	Schema             string          `json:"schema"`
	Kind               string          `json:"kind"`
	GeneratedAt        string          `json:"generated_at"`
	Status             string          `json:"status"`
	Reason             string          `json:"reason,omitempty"`
	Source             string          `json:"source"`
	Traffic            string          `json:"traffic"`
	LowVolumeThreshold int             `json:"low_volume_threshold"`
	SkippedLines       int             `json:"skipped_lines"`
	Windows            []TrafficWindow `json:"windows"`
}
