package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestReleaseConfigurationMatchesApplication(t *testing.T) {
	b, e := os.ReadFile("release-config.json")
	if e != nil {
		t.Fatal(e)
	}
	var c struct {
		Schema, UpdateProtocol, MemorySchema, MemoryDeletionSchema, ConversationSchema, ConfigSchema int
		Version, Tag, Channel, NotesFile                                                             string
		ApprovedPlatforms                                                                            []string
	}
	if json.Unmarshal(b, &c) != nil || c.Schema != 1 || c.Version != appVersion || c.Tag != "v"+appVersion || c.Channel != "stable" || c.UpdateProtocol != 1 || c.MemorySchema != memorySchema || c.MemoryDeletionSchema != 2 || c.ConversationSchema != conversationSchema || c.ConfigSchema != profileSchema {
		t.Fatal("release metadata does not match executable/data protocols", c)
	}
	if c.NotesFile != filepath.ToSlash(filepath.Join("docs", "RELEASE-v"+appVersion+".md")) {
		t.Fatal("release notes reference mismatch")
	}
	if _, e = os.Stat(c.NotesFile); e != nil {
		t.Fatal(e)
	}
	known := map[string]bool{"windows-amd64": true, "linux-amd64": true, "linux-arm64": true, "darwin-amd64": true}
	if len(c.ApprovedPlatforms) != len(known) {
		t.Fatal("unapproved platform scope")
	}
	for _, key := range c.ApprovedPlatforms {
		if !known[key] {
			t.Fatal(key)
		}
		delete(known, key)
	}
}
