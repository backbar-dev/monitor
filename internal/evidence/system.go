package evidence

// System describes the host at collection time. A missing section remains
// distinct from a measured policy with automation turned off.
type System struct {
	DetailHeader
	OS            *OperatingSystem  `json:"os"`
	Kernel        *SystemKernel     `json:"kernel"`
	Components    []SystemComponent `json:"components"`
	Machine       *SystemMachine    `json:"machine"`
	StartedAt     *string           `json:"started_at"`
	Restart       *SystemRestart    `json:"restart"`
	UpdatesPolicy *SystemPolicy     `json:"updates_policy"`
}

type OperatingSystem struct {
	Name        *string `json:"name"`
	Version     *string `json:"version"`
	Codename    *string `json:"codename"`
	SupportEnds *string `json:"support_ends"`
}

type SystemKernel struct {
	Running   *string `json:"running"`
	Installed *string `json:"installed"`
}

type SystemComponent struct {
	Name    string  `json:"name"`
	Title   string  `json:"title"`
	Version *string `json:"version"`
	Source  *string `json:"source"`
}

type SystemMachine struct {
	Release        *string `json:"release"`
	AppliedCommit  *string `json:"applied_commit"`
	AppliedAt      *string `json:"applied_at"`
	CommitURL      *string `json:"commit_url"`
	DeployedCommit *string `json:"deployed_commit"`
}

type SystemRestart struct {
	Needed   *bool    `json:"needed"`
	Packages []string `json:"packages"`
	Since    *string  `json:"since"`
}

type SystemPolicy struct {
	Automatic        *bool    `json:"automatic"`
	Sources          []string `json:"sources"`
	AutomaticRestart *bool    `json:"automatic_restart"`
	RestartTime      *string  `json:"restart_time"`
	RestartTimeZone  *string  `json:"restart_time_zone"`
}

// Jobs keeps systemd's current failures separate from scheduled run outcomes.
// Only a measured, non-nil empty FailedUnits list means no units failed.
type Jobs struct {
	DetailHeader
	Jobs        []ScheduledJob `json:"jobs"`
	FailedUnits []FailedUnit   `json:"failed_units"`
}

type ScheduledJob struct {
	Unit         string  `json:"unit"`
	Title        string  `json:"title"`
	Platform     *bool   `json:"platform"`
	LastRun      *string `json:"last_run"`
	LastFinished *string `json:"last_finished"`
	LastResult   string  `json:"last_result"`
	LastSuccess  *string `json:"last_success"`
	Reason       *string `json:"reason"`
	NextRun      *string `json:"next_run"`
}

type FailedUnit struct {
	Unit  string `json:"unit"`
	Title string `json:"title"`
}
