package evidence

// Vulnerabilities is the collector's image scan report.
type Vulnerabilities struct {
	DetailHeader
	Completed         *string              `json:"completed"`
	Tool              *VulnerabilityTool   `json:"tool"`
	DatabaseUpdatedAt *string              `json:"database_updated_at"`
	Severities        []string             `json:"severities"`
	Images            []VulnerabilityImage `json:"images"`
	Repeat            *Repeat              `json:"repeat"`
}

// VulnerabilityTool identifies the scanner used for the report.
type VulnerabilityTool struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// VulnerabilityImage is one running image and the scoped results for it.
type VulnerabilityImage struct {
	Image           string                 `json:"image"`
	Digest          string                 `json:"digest"`
	Services        []string               `json:"services"`
	Apps            []string               `json:"apps"`
	Scanned         *bool                  `json:"scanned"`
	Counts          *VulnerabilityCounts   `json:"counts"`
	Findings        []VulnerabilityFinding `json:"findings"`
	FindingsLeftOut *int                   `json:"findings_left_out"`
}

// VulnerabilityCounts are counts within the scan's published severity scope.
type VulnerabilityCounts struct {
	Critical *int `json:"critical"`
	High     *int `json:"high"`
	Fixable  *int `json:"fixable"`
}

// VulnerabilityFinding is one sanitised finding from the image scan.
type VulnerabilityFinding struct {
	ID        string  `json:"id"`
	Title     string  `json:"title"`
	Package   string  `json:"package"`
	Installed string  `json:"installed"`
	Fixed     *string `json:"fixed"`
	Severity  string  `json:"severity"`
	FirstSeen *string `json:"first_seen"`
	URL       *string `json:"url"`
}
