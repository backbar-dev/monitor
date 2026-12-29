// Package evidence reads the snapshot that the host's collector publishes:
// a folder of backbar.monitor.run/1 files with a manifest. Monitor reads
// nothing else. The types here are Monitor's own copy of the format; a field
// the collector adds is dropped when a file is decoded, so the API can only
// ever pass on the fields named here.
package evidence

import "encoding/json"

// Schema and ManifestSchema are the only versions Monitor accepts.
const (
	Schema         = "backbar.monitor.run/1"
	ManifestSchema = "backbar.monitor.manifest/1"
)

// The kinds of evidence, one per file.
const (
	KindSystem          = "system facts"
	KindJobs            = "scheduled work"
	KindUpdates         = "update record"
	KindPackages        = "package inventory"
	KindVulnerabilities = "vulnerability scan"
	KindLive            = "live measurement"
	KindAssuranceRun    = "live assurance run"
	KindAssuranceIndex  = "assurance index"
	KindDeployments     = "deployment record"
)

// Metric statuses.
const (
	Measured     = "measured"
	Unavailable  = "unavailable"
	NotMeasured  = "not measured"
	NotPublished = "not published"
)

// Metric is one value with its unit, time and source. Value is nil unless
// Status is measured.
type Metric struct {
	Value         *float64 `json:"value"`
	Unit          string   `json:"unit"`
	Status        string   `json:"status"`
	MeasuredAt    string   `json:"measured_at,omitempty"`
	Source        string   `json:"source"`
	WindowSeconds int      `json:"window_seconds,omitempty"`
	Reason        string   `json:"reason,omitempty"`
}

// OK reports whether the metric holds a measured value.
func (m Metric) OK() bool { return m.Status == Measured && m.Value != nil }

// CollectorCost is what one collector run cost.
type CollectorCost struct {
	Run        string  `json:"run"`
	CPUMillis  float64 `json:"cpu_ms"`
	MaxRSSMiB  float64 `json:"max_rss_mib"`
	WallMillis float64 `json:"wall_ms"`
	MeasuredAt string  `json:"measured_at"`
}

// Collector names the collector and its last cost.
type Collector struct {
	Name    string         `json:"name"`
	Version string         `json:"version"`
	Cost    *CollectorCost `json:"cost"`
}

// UnconfirmedDeployments identifies a collector that could attribute
// successful probes of the restored release to the attempted release.
func (c Collector) UnconfirmedDeployments() bool {
	return c.Version == "0.4.1" || c.Version == "v0.4.1"
}

// Disk is one filesystem, by label.
type Disk struct {
	Label           string `json:"label"`
	UsedShare       Metric `json:"used_share"`
	UsedGiB         Metric `json:"used_gib"`
	TotalGiB        Metric `json:"total_gib"`
	InodesUsedShare Metric `json:"inodes_used_share"`
}

// Backup is one service's backup age.
type Backup struct {
	Service    string `json:"service"`
	AgeHours   Metric `json:"age_hours"`
	Fresh      *bool  `json:"fresh"`
	LimitHours int    `json:"limit_hours"`
}

// Summary is summary.json.
type Summary struct {
	NetworkReceivedKiBPerSecond *Metric   `json:"network_received_kib_per_second,omitempty"`
	NetworkSentKiBPerSecond     *Metric   `json:"network_sent_kib_per_second,omitempty"`
	NetworkReceivedGiB          *Metric   `json:"network_received_gib,omitempty"`
	NetworkSentGiB              *Metric   `json:"network_sent_gib,omitempty"`
	SSHBannedNow                *Metric   `json:"ssh_banned_now,omitempty"`
	SSHBannedTotal              *Metric   `json:"ssh_banned_total,omitempty"`
	FailedUnits                 *Metric   `json:"failed_units,omitempty"`
	Schema                      string    `json:"schema"`
	Kind                        string    `json:"kind"`
	GeneratedAt                 string    `json:"generated_at"`
	TargetClass                 string    `json:"target_class"`
	SampleInterval              int       `json:"sample_interval_seconds"`
	Collector                   Collector `json:"collector"`
	MemoryTotalMiB              Metric    `json:"memory_total_mib"`
	MemoryAvailableMiB          Metric    `json:"memory_available_mib"`
	SwapTotalMiB                Metric    `json:"swap_total_mib"`
	SwapUsedMiB                 Metric    `json:"swap_used_mib"`
	CPUCores                    Metric    `json:"cpu_cores"`
	CPUBusyShare                Metric    `json:"cpu_busy_share"`
	Load1                       Metric    `json:"load_1m"`
	Load5                       Metric    `json:"load_5m"`
	Load15                      Metric    `json:"load_15m"`
	Load1PerCore                Metric    `json:"load_1m_per_core"`
	ContainersRunning           Metric    `json:"containers_running"`
	// ApplicationRolesUsed is absent when the collector did not specify its counting rule.
	ApplicationRolesUsed *bool    `json:"application_roles_used,omitempty"`
	AppsRunning          Metric   `json:"apps_running"`
	RequestRate          Metric   `json:"request_rate"`
	LatencyP95           Metric   `json:"latency_p95_ms"`
	ErrorShare           Metric   `json:"error_share"`
	Disks                []Disk   `json:"disks"`
	BackupsStatus        string   `json:"backups_status"`
	Backups              []Backup `json:"backups"`
	MemoryAccounting     string   `json:"memory_accounting"`
	CPUAccounting        string   `json:"cpu_accounting"`
}

// Series is one downsampled series of [unix seconds, value] points.
type Series struct {
	Unit   string        `json:"unit"`
	Points [][2]*float64 `json:"points"`
}

// Window is one view of the history.
type Window struct {
	Name        string            `json:"name"`
	StepSeconds int               `json:"step_seconds"`
	Aggregation string            `json:"aggregation"`
	Series      map[string]Series `json:"series"`
}

// History is history.json.
type History struct {
	Schema      string   `json:"schema"`
	Kind        string   `json:"kind"`
	GeneratedAt string   `json:"generated_at"`
	TimeUnit    string   `json:"time_unit"`
	Source      string   `json:"source"`
	Windows     []Window `json:"windows"`
}

// Applicability is the inventory's statement of scope. Missing readings
// alone never establish whether a check applies.
type Applicability struct {
	Applies *bool   `json:"applies"`
	Note    *string `json:"note"`
}

func (a *Applicability) Excluded() bool {
	return a != nil && a.Applies != nil && !*a.Applies
}

// App is one allowlisted app.
type App struct {
	Containers        []ServiceContainer  `json:"containers,omitempty"`
	Image             *ServiceImage       `json:"image,omitempty"`
	Hardening         *ContainerHardening `json:"hardening,omitempty"`
	Health            *string             `json:"health"`
	HealthReason      *string             `json:"health_reason,omitempty"`
	HealthAt          *string             `json:"health_at,omitempty"`
	IdentityReason    *string             `json:"identity_reason,omitempty"`
	Purpose           *string             `json:"purpose,omitempty"`
	BackupScope       *Applicability      `json:"backup,omitempty"`
	IdentityScope     *Applicability      `json:"identity,omitempty"`
	Name              string              `json:"name"`
	Title             string              `json:"title"`
	Status            string              `json:"status"`
	ContainersRunning int                 `json:"containers_running"`
	ContainersTotal   int                 `json:"containers_total"`
	MemoryMiB         Metric              `json:"memory_mib"`
	Restarts          Metric              `json:"restarts"`
	OOMKills          Metric              `json:"oom_kills"`
	// From collector 0.2: absent in older snapshots, which the pages then
	// show as not recorded.
	StartedAt *string `json:"started_at"`
	// LastSeen is when the main container stopped, when it is not running.
	LastSeen    *string      `json:"last_seen"`
	Version     Version      `json:"version"`
	Limits      *Limits      `json:"limits"`
	Declaration *Declaration `json:"declaration"`
	// IdentityCheck is whether the app verifies the sign-in service's signed
	// identity (GATEWAY_ASSERTION). Nil until the app reports it.
	IdentityCheck *IdentityCheck `json:"identity_check"`
}

// IdentityCheck is the app's GATEWAY_ASSERTION mode: off, warn or enforce.
type IdentityCheck struct {
	Mode string `json:"mode"`
}

// Version is the app's running release, cut to 12 characters.
type Version struct {
	Status   string  `json:"status"`
	Revision *string `json:"revision"`
	Image    *string `json:"image"`
	Reason   string  `json:"reason,omitempty"`
}

// NotSet is the status of a limit the app's configuration does not set.
const NotSet = "not set"

// Limits are what the app's container configuration sets.
type Limits struct {
	MemoryMiB              Metric `json:"memory_mib"`
	Pids                   Metric `json:"pids"`
	ReadOnlyRoot           *bool  `json:"read_only_root"`
	NoNewPrivileges        *bool  `json:"no_new_privileges"`
	AllCapabilitiesDropped *bool  `json:"all_capabilities_dropped"`
}

// Declaration statuses, as the collector publishes them. Every field but
// Status and Reason is empty unless Status is DeclDeclared.
const (
	// DeclDeclared: the label passed the collector's allowlist.
	DeclDeclared = "declared"
	// DeclNotDeclared: the image carries no label, or the app has no
	// container named after it, so no label was read.
	DeclNotDeclared = "not declared"
	// DeclNotRunning: the app's main container is stopped, so its label is
	// not shown; the app's last_seen says when it stopped.
	DeclNotRunning = "not running"
	// DeclRefused: the label broke a rule of the allowlist and none of it
	// is shown.
	DeclRefused = "refused"
)

// Declaration is the allowlisted part of the app's declaration.
type Declaration struct {
	Status       string   `json:"status"`
	Reason       string   `json:"reason,omitempty"`
	Schema       int      `json:"schema,omitempty"`
	DataClass    string   `json:"data_class,omitempty"`
	Outbound     []string `json:"outbound"`
	SMTP         *bool    `json:"smtp"`
	Roles        *int     `json:"roles"`
	MemberGroups *int     `json:"member_groups"`
	PublicPaths  *int     `json:"public_paths"`
	Webhooks     *int     `json:"webhooks"`
}

// Other is every container not on the allowlist, in aggregate.
type Other struct {
	// Older collectors only supply running count and memory. Missing is not zero.
	ContainersTotal   *int    `json:"containers_total,omitempty"`
	Restarts          *Metric `json:"restarts,omitempty"`
	OOMKills          *Metric `json:"oom_kills,omitempty"`
	ContainersRunning int     `json:"containers_running"`
	MemoryMiB         Metric  `json:"memory_mib"`
}

// Services is services.json.
type Services struct {
	Schema           string `json:"schema"`
	Kind             string `json:"kind"`
	GeneratedAt      string `json:"generated_at"`
	MeasuredAt       string `json:"measured_at"`
	Status           string `json:"status"`
	Source           string `json:"source"`
	MemoryAccounting string `json:"memory_accounting"`
	Apps             []App  `json:"apps"`
	Other            Other  `json:"other"`
}

// Deployment is one switch of the live release.
type Deployment struct {
	At            string  `json:"at"`
	Outcome       string  `json:"outcome"`
	SitesAnswered *int    `json:"sites_answered"`
	Release       *string `json:"release"`
	Interruption  Metric  `json:"interruption_seconds"`
}

// Deployments is deployments.json.
type Deployments struct {
	Schema      string       `json:"schema"`
	Kind        string       `json:"kind"`
	GeneratedAt string       `json:"generated_at"`
	Status      string       `json:"status"`
	Source      string       `json:"source"`
	ReleaseIDs  string       `json:"release_ids"`
	Deployments []Deployment `json:"deployments"`
}

// Counts holds the six result categories, never merged.
type Counts struct {
	Pass              int `json:"pass"`
	Fail              int `json:"fail"`
	Error             int `json:"error"`
	NotChecked        int `json:"not_checked"`
	NotApplicable     int `json:"not_applicable"`
	AcceptedException int `json:"accepted_exception"`
}

// Total is every result counted once.
func (c Counts) Total() int {
	return c.Pass + c.Fail + c.Error + c.NotChecked + c.NotApplicable + c.AcceptedException
}

// Exception names the register entry that accepts a result.
type Exception struct {
	Reason   string `json:"reason,omitempty"`
	URL      string `json:"url,omitempty"`
	Register string `json:"register"`
	Section  string `json:"section"`
	Title    string `json:"title"`
}

// Result is one rule or check.
type Result struct {
	Expected   *string    `json:"expected"`
	Service    string     `json:"service,omitempty"`
	URL        string     `json:"url,omitempty"`
	Section    string     `json:"section,omitempty"`
	Severity   string     `json:"severity,omitempty"`
	Detail     string     `json:"detail,omitempty"`
	ID         string     `json:"id"`
	Title      string     `json:"title"`
	Result     string     `json:"result"`
	Underlying string     `json:"underlying,omitempty"`
	Exception  *Exception `json:"exception"`
}

// Tool names the scanner.
type Tool struct {
	Name    string  `json:"name"`
	Version *string `json:"version"`
}

// Benchmark names the benchmark content.
type Benchmark struct {
	Name            string  `json:"name"`
	Content         *string `json:"content"`
	TailoringSHA256 *string `json:"tailoring_sha256"`
}

// Component is what a run is bound to.
type Component struct {
	Name        string  `json:"name"`
	Commit      *string `json:"commit"`
	ImageDigest *string `json:"image_digest"`
}

// Score is a numerator and denominator, never a percentage alone.
type Score struct {
	Numerator   int    `json:"numerator"`
	Denominator int    `json:"denominator"`
	Excluded    string `json:"excluded"`
}

// Run is one assurance run.
type Run struct {
	Missing        []MissingField `json:"missing,omitempty"`
	TestedOn       string         `json:"tested_on,omitempty"`
	URL            string         `json:"url,omitempty"`
	Schema         string         `json:"schema"`
	Kind           string         `json:"kind"`
	RunID          string         `json:"run_id"`
	Suite          string         `json:"suite"`
	Tool           Tool           `json:"tool"`
	Benchmark      *Benchmark     `json:"benchmark"`
	TargetClass    string         `json:"target_class"`
	Component      Component      `json:"component"`
	ConfigRevision *string        `json:"config_revision"`
	Started        *string        `json:"started"`
	Completed      *string        `json:"completed"`
	Collected      string         `json:"collected"`
	Outcome        string         `json:"outcome"`
	Counts         Counts         `json:"counts"`
	Score          *Score         `json:"score"`
	Results        []Result       `json:"results"`
	DeployedMatch  *bool          `json:"deployed_match"`
	SourceSHA256   string         `json:"source_sha256"`
	Withheld       string         `json:"withheld"`
}

// RunRef is a run as the index lists it.
type RunRef struct {
	RunID      string  `json:"run_id"`
	Completed  *string `json:"completed"`
	Outcome    string  `json:"outcome"`
	Counts     Counts  `json:"counts"`
	Superseded bool    `json:"superseded"`
	Path       string  `json:"path"`
}

// Attempt is the collector's last attempt to read a suite.
type Attempt struct {
	At      string `json:"at"`
	Outcome string `json:"outcome"`
	Reason  string `json:"reason,omitempty"`
}

// SuiteEntry is one suite in the index.
type SuiteEntry struct {
	NextDue       *string       `json:"next_due,omitempty"`
	Catalogue     string        `json:"catalogue,omitempty"`
	About         string        `json:"about,omitempty"`
	Reason        string        `json:"reason,omitempty"`
	Repeat        *Repeat       `json:"repeat,omitempty"`
	Change        *CheckChanges `json:"change,omitempty"`
	Suite         string        `json:"suite"`
	Title         string        `json:"title"`
	EvidenceKind  string        `json:"evidence_kind"`
	TargetClass   string        `json:"target_class"`
	Status        string        `json:"status"`
	ExpectedEvery int           `json:"expected_every_seconds"`
	LastAttempt   *Attempt      `json:"last_attempt"`
	LastSuccess   *RunRef       `json:"last_success"`
	Runs          []RunRef      `json:"runs"`
}

// Index is assurance/index.json.
type Index struct {
	Schema      string       `json:"schema"`
	Kind        string       `json:"kind"`
	GeneratedAt string       `json:"generated_at"`
	Suites      []SuiteEntry `json:"suites"`
}

// ManifestFile is one file in the manifest.
type ManifestFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

// Manifest is manifest.json.
type Manifest struct {
	OptionalFiles json.RawMessage `json:"optional_files,omitempty"`
	Schema        string          `json:"schema"`
	Kind          string          `json:"kind"`
	RunSchema     string          `json:"run_schema"`
	GeneratedAt   string          `json:"generated_at"`
	Collector     string          `json:"collector"`
	Files         []ManifestFile  `json:"files"`
}

// DetailHeader describes an optional reading. The collector can reuse an older
// file across snapshots. MeasuredAt describes the observation, not the page.
type DetailHeader struct {
	Schema      string         `json:"schema"`
	Kind        string         `json:"kind"`
	GeneratedAt string         `json:"generated_at"`
	Status      string         `json:"status"`
	Reason      string         `json:"reason,omitempty"`
	MeasuredAt  string         `json:"measured_at,omitempty"`
	Source      string         `json:"source"`
	Missing     []MissingField `json:"missing"`
}

// MissingField gives the collector's explanation for an unknown value.
type MissingField struct {
	Field  string `json:"field"`
	Reason string `json:"reason"`
}

// Repeat is public guidance for repeating an observation on another server.
// Commands are only ever shown as plain text.
type Repeat struct {
	Text    string `json:"text"`
	Command string `json:"command,omitempty"`
	URL     string `json:"url,omitempty"`
}
