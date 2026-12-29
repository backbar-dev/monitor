package evidence

// Packages is the optional package inventory and its separate update check.
type Packages struct {
	DetailHeader
	UpdatesCheckedAt *string       `json:"updates_checked_at"`
	UpdatesStatus    string        `json:"updates_status"`
	Counts           PackageCounts `json:"counts"`
	Packages         []Package     `json:"packages"`
}

type PackageCounts struct {
	Installed              *int               `json:"installed"`
	UpdatesWaiting         *int               `json:"updates_waiting"`
	SecurityUpdatesWaiting *int               `json:"security_updates_waiting"`
	NotChecked             *int               `json:"not_checked"`
	ByOrigin               PackageOriginCount `json:"by_origin"`
}

type PackageOriginCount struct {
	Ubuntu *int `json:"Ubuntu"`
	Docker *int `json:"Docker"`
	Other  *int `json:"other"`
}

type Package struct {
	Name         string         `json:"name"`
	Version      string         `json:"version"`
	Architecture string         `json:"architecture"`
	Origin       *string        `json:"origin"`
	UpdateState  string         `json:"update_state"`
	Update       *PackageUpdate `json:"update"`
}

type PackageUpdate struct {
	Version  string `json:"version"`
	Security *bool  `json:"security"`
	Phased   *bool  `json:"phased"`
}
