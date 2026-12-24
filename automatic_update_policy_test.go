package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAutomaticUpdatePolicyMissingStorageIsNotRecreated(t *testing.T) {
	root := filepath.Join(t.TempDir(), "disconnected")
	if e := saveAutomaticUpdatePolicy(root, defaultAutomaticUpdatePolicy()); e == nil {
		t.Fatal("missing storage accepted")
	}
	if _, e := os.Stat(root); !os.IsNotExist(e) {
		t.Fatal("missing drive was recreated")
	}
}

func TestAutomaticUpdatePolicyDefaultsWithoutWriting(t *testing.T) {
	root := filepath.Join(t.TempDir(), "portable USB-é", "data")
	p, e := readAutomaticUpdatePolicy(root)
	if e != nil || !p.Enabled || !p.Download || p.Apply != "restart" {
		t.Fatal(p, e)
	}
	if _, e = os.Stat(root); !os.IsNotExist(e) {
		t.Fatal("reading defaults wrote to storage")
	}
}
func TestAutomaticUpdatePolicyPreservesExplicitChoiceAndBackup(t *testing.T) {
	root := t.TempDir()
	p := defaultAutomaticUpdatePolicy()
	p.Enabled = false
	p.Download = false
	if e := saveAutomaticUpdatePolicy(root, p); e != nil {
		t.Fatal(e)
	}
	original, _ := os.ReadFile(filepath.Join(root, "automatic-updates.json"))
	p.IntervalMinutes = 60
	if e := saveAutomaticUpdatePolicy(root, p); e != nil {
		t.Fatal(e)
	}
	got, e := readAutomaticUpdatePolicy(root)
	if e != nil || got.Enabled || got.Download || got.IntervalMinutes != 60 {
		t.Fatal(got, e)
	}
	backup, _ := os.ReadFile(filepath.Join(root, "automatic-updates.json.previous"))
	if string(backup) != string(original) {
		t.Fatal("original preference backup lost")
	}
}
func TestAutomaticUpdatePolicyFailsClosedOnCorruptionOrFutureSchema(t *testing.T) {
	for _, raw := range []string{`broken`, `{"Schema":2}`, `{"Schema":1,"Enabled":false,"Channel":"development"}`} {
		root := t.TempDir()
		path := filepath.Join(root, "automatic-updates.json")
		os.WriteFile(path, []byte(raw), 0600)
		if _, e := readAutomaticUpdatePolicy(root); e == nil {
			t.Fatal("invalid policy accepted")
		}
		if e := saveAutomaticUpdatePolicy(root, defaultAutomaticUpdatePolicy()); e == nil {
			t.Fatal("invalid original overwritten")
		}
		b, _ := os.ReadFile(path)
		if string(b) != raw {
			t.Fatal("original damaged")
		}
	}
}
