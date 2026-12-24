package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUpdateJournalRejectsNonregularAndOversizedFiles(t *testing.T) {
	root := t.TempDir()
	if _, e := readUpdateJournal(root, 100); e == nil {
		t.Fatal("directory accepted as journal")
	}
	path := filepath.Join(root, "oversized")
	f, e := os.Create(path)
	if e != nil {
		t.Fatal(e)
	}
	if e = f.Truncate(17 << 20); e != nil {
		t.Fatal(e)
	}
	f.Close()
	if _, e = readUpdateJournal(path, 16<<20); e == nil {
		t.Fatal("unbounded journal accepted")
	}
}
func TestStandardUpdateRejectsUnknownRecoveryPhase(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	hash := strings.Repeat("a", 64)
	token, _ := newConversationID()
	s := standardUpdateState{Schema: 1, Version: "4.6.1", Hash: hash, Phase: "unknown-future-phase", Token: token, Targets: []standardUpdateTarget{{filepath.Join(t.TempDir(), "app"), strings.Repeat("b", 64)}}}
	b, _ := json.Marshal(s)
	path := filepath.Join(standardUpdateDir(hash), "standard-state.json")
	if e := atomicWrite(path, b); e != nil {
		t.Fatal(e)
	}
	if _, e := readStandardUpdate(hash); e == nil {
		t.Fatal("future recovery phase accepted")
	}
	if got, e := os.ReadFile(path); e != nil || string(got) != string(b) {
		t.Fatal("unsupported journal was overwritten")
	}
}
