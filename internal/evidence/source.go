package evidence

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"time"
)

// Bounds on what Monitor reads, matching the collector's own.
const (
	MaxManifestBytes = 1 << 20
	MaxFileBytes     = 2 << 20
	MaxSnapshotBytes = 16 << 20
	MaxFiles         = 400
	MaxRecordBytes   = 64 << 10
)

var (
	snapRe = regexp.MustCompile(`^snapshots/(\d{4}-\d{2}-\d{2}T\d{2}-\d{2}-\d{2}Z)$`)
	fileRe = regexp.MustCompile(`^(?:summary|history|services|deployments|timeline|traffic)\.json$|^assurance/index\.json$|^assurance/([a-z0-9-]{1,40})/([A-Za-z0-9-]{1,100})\.json$|^records/index\.json$|^records/([a-z0-9][a-z0-9._-]{2,119})\.json$`)
	// SuiteRe and RunIDRe bound the path parameters of the run pages.
	SuiteRe = regexp.MustCompile(`^[a-z0-9-]{1,40}$`)
	RunIDRe = regexp.MustCompile(`^[a-z0-9-]{1,40}-\d{4}-\d{2}-\d{2}T\d{2}-\d{2}-\d{2}Z-[0-9a-f]{6}$`)
)

// Snapshot is one verified snapshot, decoded.
type Snapshot struct {
	IncompleteServiceCounts bool
	ID                      string
	GeneratedAt             time.Time
	Summary                 Summary
	History                 History
	Services                Services
	Deployments             Deployments
	Index                   Index
	// Records is records/index.json, nil when the snapshot has none, and
	// Recs every record it lists, by ID.
	Records *Records
	Recs    map[string]*Record
	// Timeline and Traffic are nil when the collector published neither.
	Timeline *Timeline
	Traffic  *Traffic
	// Catalogues holds verified descriptions keyed by suite. The recorded
	// outcome still comes from the dated run, never the reference text.
	Catalogues map[string]*Catalogue
	// These sections are nil when the collector did not publish a
	// verified optional file for them.
	System          *System
	Packages        *Packages
	Updates         *Updates
	Jobs            *Jobs
	Vulnerabilities *Vulnerabilities
	// Runs holds every run file by "suite/run_id", and Hashes each file's
	// SHA-256 from the manifest, for ETags.
	Runs   map[string]*Run
	Hashes map[string]string
	// PriorServices is the adjacent verified collection for local comparisons.
	PriorServices *Services `json:"-"`
}

// Run returns a run by suite and ID.
func (s *Snapshot) Run(suite, id string) (*Run, string, bool) {
	r, ok := s.Runs[suite+"/"+id]
	if !ok {
		return nil, "", false
	}
	return r, s.Hashes["assurance/"+suite+"/"+id+".json"], true
}

// Source reads the collector's output folder, which holds a current link to
// the newest snapshot. It checks the link at most every CheckEvery, verifies
// a new snapshot against its manifest before using it, and keeps serving the
// last verified snapshot when a newer one is refused.
type Source struct {
	Dir        string
	CheckEvery time.Duration
	Log        *slog.Logger
	Now        func() time.Time

	mu        sync.Mutex
	cur       *Snapshot
	checked   time.Time
	refusedID string
	problem   string
}

// ErrNoSnapshot means no snapshot has ever been verified.
var ErrNoSnapshot = errors.New("no evidence snapshot is available")

// Current returns the newest verified snapshot and, when the newest one on
// disk could not be used, a sentence saying so for the page.
func (s *Source) Current() (*Snapshot, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	if s.cur == nil || now.Sub(s.checked) >= s.every() {
		s.checked = now
		s.refresh()
	}
	if s.cur == nil {
		return nil, s.problem, ErrNoSnapshot
	}
	return s.cur, s.problem, nil
}

func (s *Source) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Source) every() time.Duration {
	if s.CheckEvery > 0 {
		return s.CheckEvery
	}
	return 5 * time.Second
}

func (s *Source) refresh() {
	if s.Dir == "" {
		s.problem = "No evidence folder is configured."
		return
	}
	target, err := os.Readlink(filepath.Join(s.Dir, "current"))
	if err != nil {
		if s.cur == nil {
			s.problem = "The collector has not published any evidence yet."
		}
		return
	}
	m := snapRe.FindStringSubmatch(target)
	if m == nil {
		s.refuse(target, "the current link points outside the snapshots folder")
		return
	}
	id := m[1]
	if s.cur != nil && s.cur.ID == id {
		return
	}
	if id == s.refusedID {
		return
	}
	snap, err := loadSnapshot(filepath.Join(s.Dir, target), id, s.Log, true)
	if err != nil {
		s.refuse(id, err.Error())
		return
	}
	snap.PriorServices = loadPriorServices(s.Dir, snap)
	s.cur, s.problem, s.refusedID = snap, "", ""
}

func (s *Source) refuse(id, why string) {
	s.refusedID = id
	if s.Log != nil {
		s.Log.Warn("evidence snapshot refused", "snapshot", id, "reason", why)
	}
	if s.cur != nil {
		s.problem = "The newest evidence could not be verified, so the previous snapshot is still shown."
	} else {
		s.problem = "The newest evidence could not be verified, so none is shown."
	}
}

// Load reads and verifies the snapshot folder dir, whose name is id.
func Load(dir, id string) (*Snapshot, error) {
	return loadSnapshot(dir, id, nil, false)
}

func loadSnapshot(dir, id string, logger *slog.Logger, includeOptional bool) (*Snapshot, error) {
	gen, err := time.Parse("2006-01-02T15-04-05Z", id)
	if err != nil {
		return nil, fmt.Errorf("snapshot name %q", id)
	}
	mdata, err := readRegular(filepath.Join(dir, "manifest.json"), MaxManifestBytes)
	if err != nil {
		return nil, fmt.Errorf("manifest: %w", err)
	}
	var man Manifest
	if err := json.Unmarshal(mdata, &man); err != nil {
		return nil, fmt.Errorf("manifest: %w", err)
	}
	if man.Schema != ManifestSchema || man.RunSchema != Schema {
		return nil, fmt.Errorf("manifest schema %q, run schema %q", man.Schema, man.RunSchema)
	}
	if len(man.Files) == 0 || len(man.Files) > MaxFiles {
		return nil, fmt.Errorf("manifest lists %d files", len(man.Files))
	}
	snap := &Snapshot{ID: id, GeneratedAt: gen, Runs: map[string]*Run{}, Hashes: map[string]string{}, Recs: map[string]*Record{}}
	var total int64
	seen := map[string]bool{}
	for _, f := range man.Files {
		m := fileRe.FindStringSubmatch(f.Path)
		if m == nil || seen[f.Path] {
			return nil, fmt.Errorf("manifest names %q", f.Path)
		}
		seen[f.Path] = true
		if f.Size < 0 || f.Size > MaxFileBytes {
			return nil, fmt.Errorf("%s is over the size limit", f.Path)
		}
		total += f.Size
		if total > MaxSnapshotBytes {
			return nil, errors.New("the snapshot is over the size limit")
		}
		data, err := readRegular(filepath.Join(dir, filepath.FromSlash(f.Path)), MaxFileBytes)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f.Path, err)
		}
		sum := sha256.Sum256(data)
		if int64(len(data)) != f.Size || hex.EncodeToString(sum[:]) != f.SHA256 {
			return nil, fmt.Errorf("%s does not match the manifest", f.Path)
		}
		snap.Hashes[f.Path] = f.SHA256
		if m[3] != "" && f.Path != "records/index.json" {
			r, err := decodeRecord(data, m[3])
			if err != nil {
				return nil, fmt.Errorf("%s: %w", f.Path, err)
			}
			snap.Recs[r.ID] = r
			continue
		}
		if m[1] != "" {
			var r Run
			if err := decode(data, &r, KindAssuranceRun); err != nil {
				return nil, fmt.Errorf("%s: %w", f.Path, err)
			}
			if r.Suite != m[1] || r.RunID != m[2] || !RunIDRe.MatchString(r.RunID) {
				return nil, fmt.Errorf("%s names another run", f.Path)
			}
			snap.Runs[r.Suite+"/"+r.RunID] = &r
			continue
		}
		switch f.Path {
		case "summary.json":
			err = decode(data, &snap.Summary, KindLive)
		case "history.json":
			err = decode(data, &snap.History, KindLive)
		case "services.json":
			err = decode(data, &snap.Services, KindLive)
			// Distinguish omitted counts from measured zero without changing the API.
			var fields struct {
				Apps *[]struct {
					Running *int `json:"containers_running"`
					Total   *int `json:"containers_total"`
				} `json:"apps"`
				Other struct {
					Running *int `json:"containers_running"`
				} `json:"other"`
			}
			if err == nil && snap.Services.Status == Measured {
				if err = json.Unmarshal(data, &fields); err == nil {
					snap.IncompleteServiceCounts = fields.Other.Running == nil || fields.Apps == nil
					if fields.Apps != nil {
						for _, a := range *fields.Apps {
							if a.Running == nil || a.Total == nil {
								snap.IncompleteServiceCounts = true
							}
						}
					}
				}
			}
		case "deployments.json":
			err = decode(data, &snap.Deployments, KindDeployments)
		case "assurance/index.json":
			err = decode(data, &snap.Index, KindAssuranceIndex)
		case "timeline.json":
			snap.Timeline = &Timeline{}
			err = decode(data, snap.Timeline, KindTimeline)
		case "traffic.json":
			snap.Traffic = &Traffic{}
			err = decode(data, snap.Traffic, KindLive)
		case "records/index.json":
			snap.Records = &Records{}
			err = decode(data, snap.Records, KindRecords)
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f.Path, err)
		}
	}
	for _, need := range []string{"summary.json", "history.json", "services.json", "deployments.json", "assurance/index.json"} {
		if !seen[need] {
			return nil, fmt.Errorf("the snapshot has no %s", need)
		}
	}
	// Every run the index names must be in the snapshot.
	for _, s := range snap.Index.Suites {
		if !SuiteRe.MatchString(s.Suite) {
			return nil, fmt.Errorf("index names suite %q", s.Suite)
		}
		for _, r := range s.Runs {
			if _, ok := snap.Runs[s.Suite+"/"+r.RunID]; !ok {
				return nil, fmt.Errorf("index names run %s, which is not in the snapshot", r.RunID)
			}
		}
	}
	// Every record the index names must be in the snapshot. A record file
	// the index does not name is verified but never shown.
	named := map[string]bool{}
	if snap.Records != nil {
		for _, ref := range snap.Records.Records {
			if !RecordIDRe.MatchString(ref.ID) || ref.Path != "records/"+ref.ID+".json" || snap.Recs[ref.ID] == nil || named[ref.ID] {
				return nil, fmt.Errorf("records index names %q, which is not in the snapshot", ref.ID)
			}
			named[ref.ID] = true
		}
	}
	for id := range snap.Recs {
		if !named[id] {
			delete(snap.Recs, id)
		}
	}
	if includeOptional {
		loadOptional(dir, &man, snap, total, logger, id)
	}
	return snap, nil
}

// decodeRecord reads one record, which must be in one of the two formats,
// carry the ID its file is named by, and fit the record size limit.
func decodeRecord(data []byte, id string) (*Record, error) {
	if len(data) > MaxRecordBytes {
		return nil, errors.New("over the record size limit")
	}
	var r Record
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, err
	}
	if r.Schema != RecordSchema && r.Schema != CostSchema {
		return nil, fmt.Errorf("schema %q", r.Schema)
	}
	if r.ID != id {
		return nil, errors.New("the record's id differs from its file name")
	}
	// A cost line must be in one of the two ledgers and carry a known
	// status, or a page could total it with the wrong ledger.
	if r.Schema == CostSchema && ((r.Ledger != "ordinary" && r.Ledger != "demonstration") ||
		(r.Status != "recorded" && r.Status != "not recorded")) {
		return nil, errors.New("a cost line names an unknown ledger or status")
	}
	return &r, nil
}

// decode reads one file, checking its schema and kind.
func decode(data []byte, v any, kind string) error {
	var head struct {
		Schema string `json:"schema"`
		Kind   string `json:"kind"`
	}
	if err := json.Unmarshal(data, &head); err != nil {
		return err
	}
	if head.Schema != Schema || head.Kind != kind {
		return fmt.Errorf("schema %q and kind %q, want %q and %q", head.Schema, head.Kind, Schema, kind)
	}
	return json.Unmarshal(data, v)
}

// readRegular reads a regular file, not a link, no larger than limit.
func readRegular(path string, limit int64) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("not a regular file")
	}
	if info.Size() > limit {
		return nil, errors.New("over the size limit")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var buf bytes.Buffer
	if _, err := io.Copy(&buf, io.LimitReader(f, limit+1)); err != nil {
		return nil, err
	}
	if int64(buf.Len()) > limit {
		return nil, errors.New("over the size limit")
	}
	return buf.Bytes(), nil
}
