package store

import (
	"context"
	"path/filepath"
	"testing"
)

func open(t *testing.T) *Store {
	t.Helper()
	s, err := Open(context.Background(), filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

// The starter's notes table is dropped by 0002, and Monitor keeps no table
// of its own.
func TestNoNotesTable(t *testing.T) {
	s := open(t)
	var n int
	if err := s.db.QueryRow(`SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = 'notes'`).Scan(&n); err != nil || n != 0 {
		t.Errorf("notes table present: %d %v", n, err)
	}
}
