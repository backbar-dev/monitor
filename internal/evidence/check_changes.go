package evidence

// CheckChanges describes how one suite's latest results differ from its
// previous run. A nil SinceRunID and Since mean there was no earlier run.
type CheckChanges struct {
	SinceRunID *string          `json:"since_run_id"`
	Since      *string          `json:"since"`
	Changed    []CheckChangeRow `json:"changed"`
	Added      []CheckChangeRow `json:"added"`
	Removed    []CheckChangeRow `json:"removed"`
}

// CheckChangeRow is one rule in a suite's change summary. Was or Now is nil
// when that side of the comparison does not apply, as for an added or removed
// rule.
type CheckChangeRow struct {
	Service string  `json:"service,omitempty"`
	ID      string  `json:"id"`
	Title   string  `json:"title"`
	Was     *string `json:"was"`
	Now     *string `json:"now"`
}
