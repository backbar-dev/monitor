package evidence

// Updates is updates.json. Its host history and application changes have
// separate status and cut-off times because their sources are independent.
type Updates struct {
	DetailHeader
	Host UpdateHost `json:"host"`
	Apps UpdateApps `json:"apps"`
}

// UpdateHost is the apt history retained by the collector.
type UpdateHost struct {
	Status                string          `json:"status"`
	Reason                string          `json:"reason,omitempty"`
	RecordedSince         *string         `json:"recorded_since"`
	RestartsRecordedSince *string         `json:"restarts_recorded_since"`
	Runs                  []HostUpdateRun `json:"runs"`
	RunsLeftOut           *int            `json:"runs_left_out"`
}

// HostUpdateRun is one joined apt transaction.
type HostUpdateRun struct {
	ID         string              `json:"id"`
	StartedAt  *string             `json:"started_at"`
	FinishedAt *string             `json:"finished_at"`
	By         string              `json:"by"`
	Outcome    string              `json:"outcome"`
	Counts     *UpdateCounts       `json:"counts"`
	Restart    UpdateRestart       `json:"restart"`
	Changes    []HostPackageChange `json:"changes"`
}

// UpdateCounts keeps an unknown count distinct from a measured zero.
type UpdateCounts struct {
	Upgraded    *int `json:"upgraded"`
	Installed   *int `json:"installed"`
	Removed     *int `json:"removed"`
	Downgraded  *int `json:"downgraded"`
	Reinstalled *int `json:"reinstalled"`
}

// UpdateRestart records whether a host update was followed by a restart.
type UpdateRestart struct {
	State *string `json:"state"`
	At    *string `json:"at"`
}

// HostPackageChange is one apt package action.
type HostPackageChange struct {
	Package      string  `json:"package"`
	Architecture string  `json:"architecture"`
	Action       string  `json:"action"`
	From         *string `json:"from"`
	To           *string `json:"to"`
}

// UpdateApps is the application image history kept by the collector.
type UpdateApps struct {
	Status         string            `json:"status"`
	Reason         string            `json:"reason,omitempty"`
	RecordedSince  *string           `json:"recorded_since"`
	Changes        []AppUpdateChange `json:"changes"`
	ChangesLeftOut *int              `json:"changes_left_out"`
}

// AppUpdateChange records one application image change.
type AppUpdateChange struct {
	At         string          `json:"at"`
	Service    string          `json:"service"`
	App        *string         `json:"app"`
	Title      string          `json:"title"`
	Image      string          `json:"image"`
	From       *AppUpdateImage `json:"from"`
	To         *AppUpdateImage `json:"to"`
	CompareURL *string         `json:"compare_url"`
	Release    *string         `json:"release"`
	Outcome    string          `json:"outcome"`
	Evidence   string          `json:"evidence"`
}

// AppUpdateImage is the identity reported for an image before or after a
// change. Each identifier is optional in collector evidence.
type AppUpdateImage struct {
	Digest    *string `json:"digest"`
	Version   *string `json:"version"`
	Commit    *string `json:"commit"`
	CommitURL *string `json:"commit_url"`
}
