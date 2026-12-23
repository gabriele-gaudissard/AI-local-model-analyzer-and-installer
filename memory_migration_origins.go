package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type memoryCopyOrigin struct {
	Schema      int
	ID, StoreID string
}

func (s memoryStore) migrationOrigins() ([]memoryCopyOrigin, error) {
	files, e := os.ReadDir(filepath.Join(s.Dir, "copy-origins"))
	if os.IsNotExist(e) {
		return nil, nil
	}
	if e != nil {
		return nil, e
	}
	if len(files) > 20000 {
		return nil, fmt.Errorf("Invalid memory copy inventory")
	}
	out := []memoryCopyOrigin{}
	for _, f := range files {
		raw, e := os.ReadFile(filepath.Join(s.Dir, "copy-origins", f.Name()))
		if e != nil {
			return nil, e
		}
		var origin memoryCopyOrigin
		if len(raw) > 1024 || json.Unmarshal(raw, &origin) != nil || origin.Schema != 1 || !conversationID.MatchString(origin.ID) || !conversationID.MatchString(origin.StoreID) || f.Name() != origin.StoreID+"-"+origin.ID+".json" {
			return nil, fmt.Errorf("Invalid memory copy inventory")
		}
		out = append(out, origin)
	}
	return out, nil
}

// Register the already known source identity only in the destination. Source data
// is never modified. The sidecar is independent of copied files so retry hashes stay valid.
func recordMigratedMemoryOrigin(source, target string) error {
	id := strings.TrimSuffix(filepath.Base(target), ".json")
	if !conversationID.MatchString(id) || filepath.Base(filepath.Dir(target)) != "default" {
		return nil
	}
	raw, e := os.ReadFile(filepath.Join(filepath.Dir(source), ".store-id"))
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	sourceID := strings.TrimSpace(string(raw))
	if !conversationID.MatchString(sourceID) {
		return fmt.Errorf("Invalid memory storage identity")
	}
	store := memoryStore{Dir: filepath.Dir(target)}
	if _, e = store.identity(); e != nil {
		return e
	}
	body, _ := json.Marshal(memoryCopyOrigin{1, id, sourceID})
	return atomicWrite(filepath.Join(store.Dir, "copy-origins", sourceID+"-"+id+".json"), body)
}
