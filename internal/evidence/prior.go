package evidence

import (
	"io"
	"os"
	"path/filepath"
	"time"
)

// The collector keeps at most 50 snapshots. Allow space for temporary
// directories, but stop the comparison if the directory is larger.
const maxSnapshotEntries = 64

func loadPriorServices(root string, current *Snapshot) *Services {
	if !alignedServices(current) {
		return nil
	}
	snapshots := filepath.Join(root, "snapshots")
	if !realDirectory(snapshots) || !realDirectory(filepath.Join(snapshots, current.ID)) {
		return nil
	}
	dir, err := os.Open(snapshots)
	if err != nil {
		return nil
	}
	defer dir.Close()
	entries, err := dir.ReadDir(maxSnapshotEntries + 1)
	if (err != nil && err != io.EOF) || len(entries) > maxSnapshotEntries {
		return nil
	}

	// Choose by name before checking the candidate. If the adjacent snapshot
	// cannot be used, an older snapshot must not take its place.
	var id string
	for _, entry := range entries {
		name := entry.Name()
		if name < current.ID && name > id && snapRe.MatchString("snapshots/"+name) {
			id = name
		}
	}
	if id == "" {
		return nil
	}
	priorTime, err := time.Parse("2006-01-02T15-04-05Z", id)
	if err != nil {
		return nil
	}
	gap := current.GeneratedAt.Sub(priorTime)
	if gap <= 0 || gap > StaleAfter(current) {
		return nil
	}
	path := filepath.Join(snapshots, id)
	if !realDirectory(path) {
		return nil
	}
	prior, err := Load(path, id)
	if err != nil || !alignedServices(prior) || current.Summary.TargetClass == "" || current.Summary.TargetClass != prior.Summary.TargetClass {
		return nil
	}
	return &prior.Services
}

func alignedServices(s *Snapshot) bool {
	stamp := s.GeneratedAt.UTC().Format(time.RFC3339)
	return !s.IncompleteServiceCounts && s.Services.Status == Measured && s.Summary.GeneratedAt == stamp &&
		s.Services.GeneratedAt == stamp && s.Services.MeasuredAt == stamp
}

func realDirectory(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.IsDir()
}
