package evidence

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
)

type optionalEntry struct {
	Path   string
	SHA256 string
	Size   int64
	valid  bool
}

type optionalShape struct {
	Path   *string `json:"path"`
	SHA256 *string `json:"sha256"`
	Size   *int64  `json:"size"`
}

// loadOptional is deliberately best-effort. Optional evidence can never make
// an otherwise verified snapshot unavailable.
func loadOptional(dir string, man *Manifest, snap *Snapshot, requiredBytes int64, logger *slog.Logger, id string) {
	raw := man.OptionalFiles
	if len(raw) == 0 || string(raw) == "null" {
		return
	}
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		optionalWarn(logger, id, "optional_files", "invalid list")
		return
	}
	if len(items) == 0 {
		return
	}
	if len(man.Files)+len(items) > MaxFiles {
		optionalWarn(logger, id, "optional_files", "file count limit")
		return
	}

	entries := make([]optionalEntry, len(items))
	counts := make(map[string]int)
	total := requiredBytes
	for i, item := range items {
		var shape optionalShape
		if err := json.Unmarshal(item, &shape); err != nil || shape.Path == nil || shape.SHA256 == nil || shape.Size == nil {
			optionalWarn(logger, id, "optional entry", "invalid entry")
			continue
		}
		e := optionalEntry{Path: *shape.Path, SHA256: *shape.SHA256, Size: *shape.Size}
		if e.Size < 0 || e.Size > MaxFileBytes || len(e.SHA256) != sha256.Size*2 {
			optionalWarn(logger, id, optionalLogName(e.Path), "invalid size or digest")
			continue
		}
		if _, err := hex.DecodeString(e.SHA256); err != nil || strings.ToLower(e.SHA256) != e.SHA256 {
			optionalWarn(logger, id, optionalLogName(e.Path), "invalid size or digest")
			continue
		}
		if e.Size > MaxSnapshotBytes-total {
			optionalWarn(logger, id, "optional_files", "snapshot size limit")
			return
		}
		total += e.Size
		e.valid = true
		entries[i] = e
		if isOptionalName(e.Path) {
			counts[e.Path]++
		}
	}

	for _, e := range entries {
		if !e.valid {
			continue
		}
		if !isOptionalName(e.Path) {
			// Future names count toward the bounds but are never opened.
			optionalWarn(logger, id, "optional entry", "unknown name")
			continue
		}
		if counts[e.Path] != 1 {
			optionalWarn(logger, id, e.Path, "duplicate name")
			continue
		}
		if err := loadOptionalFile(dir, e, snap); err != nil {
			optionalWarn(logger, id, e.Path, err.Error())
		}
	}
}

func isOptionalName(path string) bool {
	switch path {
	case "system.json", "packages.json", "updates.json", "jobs.json", "vulnerabilities.json":
		return true
	default:
		return catalogueSuites[path] != ""
	}
}

func optionalLogName(path string) string {
	if isOptionalName(path) {
		return path
	}
	return "optional entry"
}

func loadOptionalFile(dir string, entry optionalEntry, snap *Snapshot) error {
	// Only fixed optional names reach this point. The catalogue adds one
	// directory to the path. Refuse a link there as well as at the file.
	if !isOptionalName(entry.Path) {
		return errors.New("unknown name")
	}
	if catalogueSuites[entry.Path] != "" {
		info, err := os.Lstat(filepath.Join(dir, "catalogue"))
		if err != nil || !info.IsDir() {
			return errors.New("unavailable catalogue directory")
		}
	}
	data, err := readRegular(filepath.Join(dir, entry.Path), entry.Size)
	if err != nil {
		return errors.New("unavailable")
	}
	sum := sha256.Sum256(data)
	if int64(len(data)) != entry.Size || hex.EncodeToString(sum[:]) != entry.SHA256 {
		return errors.New("manifest mismatch")
	}
	switch entry.Path {
	case "system.json":
		var value System
		if err := decode(data, &value, KindSystem); err != nil {
			return errors.New("invalid data")
		}
		snap.System = &value
	case "packages.json":
		var value Packages
		if err := decode(data, &value, KindPackages); err != nil {
			return errors.New("invalid data")
		}
		snap.Packages = &value
	case "updates.json":
		var value Updates
		if err := decode(data, &value, KindUpdates); err != nil {
			return errors.New("invalid data")
		}
		snap.Updates = &value
	case "jobs.json":
		var value Jobs
		if err := decode(data, &value, KindJobs); err != nil {
			return errors.New("invalid data")
		}
		snap.Jobs = &value
	case "vulnerabilities.json":
		var value Vulnerabilities
		if err := decode(data, &value, KindVulnerabilities); err != nil {
			return errors.New("invalid data")
		}
		snap.Vulnerabilities = &value
	default:
		if err := snap.attachCatalogue(entry.Path, data); err != nil {
			return err
		}
	}
	snap.Hashes[entry.Path] = entry.SHA256
	return nil
}

func optionalWarn(logger *slog.Logger, id, file, reason string) {
	if logger != nil {
		logger.Warn("optional evidence file ignored", "snapshot", id, "file", file, "reason", reason)
	}
}
