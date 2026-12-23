package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type memoryDeletionAck struct {
	Schema             int
	Operation, StoreID string
}

func (s memoryStore) deletionAcks() ([]memoryDeletionAck, error) {
	if e := s.check(); e != nil {
		return nil, e
	}
	files, e := os.ReadDir(filepath.Join(s.Dir, "forgotten-acks"))
	if os.IsNotExist(e) {
		return nil, nil
	}
	if e != nil {
		return nil, e
	}
	if len(files) > 20000 {
		return nil, fmt.Errorf("Invalid memory deletion record")
	}
	out := []memoryDeletionAck{}
	for _, f := range files {
		if f.IsDir() {
			return nil, fmt.Errorf("Invalid memory deletion record")
		}
		raw, e := os.ReadFile(filepath.Join(s.Dir, "forgotten-acks", f.Name()))
		if e != nil {
			return nil, e
		}
		var ack memoryDeletionAck
		if len(raw) > 1024 || json.Unmarshal(raw, &ack) != nil || ack.Schema != 1 || !conversationID.MatchString(ack.Operation) || !conversationID.MatchString(ack.StoreID) || f.Name() != ack.Operation+"-"+ack.StoreID+".json" {
			return nil, fmt.Errorf("Invalid memory deletion record")
		}
		out = append(out, ack)
	}
	return out, nil
}
func (s memoryStore) writeDeletionAck(ack memoryDeletionAck) error {
	if e := s.check(); e != nil {
		return e
	}
	path := filepath.Join(s.Dir, "forgotten-acks", ack.Operation+"-"+ack.StoreID+".json")
	raw, _ := json.Marshal(ack)
	if old, e := os.ReadFile(path); e == nil {
		if string(old) != string(raw) {
			return fmt.Errorf("Conflicting memory deletion record")
		}
		return nil
	} else if !os.IsNotExist(e) {
		return e
	}
	return atomicWrite(path, raw)
}
func exchangeDeletionAcks(stores []memoryStore) error {
	all := map[string]memoryDeletionAck{}
	for _, store := range stores {
		rows, e := store.deletionAcks()
		if e != nil {
			return e
		}
		for _, ack := range rows {
			all[ack.Operation+ack.StoreID] = ack
		}
	}
	for _, store := range stores {
		deletions, e := store.deletions()
		if e != nil {
			return e
		}
		known := map[string]bool{}
		for _, d := range deletions {
			known[d.ID] = true
		}
		for _, ack := range all {
			if known[ack.Operation] {
				if e = store.writeDeletionAck(ack); e != nil {
					return e
				}
			}
		}
	}
	return nil
}
func pendingMemoryDeletionStores(stores []memoryStore) ([]string, error) {
	acknowledged := map[string]bool{}
	known := map[string]bool{}
	for _, store := range stores {
		if store.check() != nil {
			continue
		}
		acks, e := store.deletionAcks()
		if e != nil {
			return nil, e
		}
		for _, ack := range acks {
			acknowledged[ack.Operation+ack.StoreID] = true
		}
		deletions, e := store.deletions()
		if e != nil {
			return nil, e
		}
		for _, d := range deletions {
			for _, record := range d.Records {
				for _, id := range record.Stores {
					known[d.ID+id] = true
				}
			}
		}
	}
	out := []string{}
	for key := range known {
		if !acknowledged[key] {
			out = append(out, key[32:])
		}
	}
	return uniqueIDs(out), nil
}
func validateMemoryAuxiliary(path string) (bool, error) {
	parent := filepath.Base(filepath.Dir(path))
	store := memoryStore{Dir: filepath.Dir(filepath.Dir(path))}
	switch parent {
	case "copy-origins":
		_, e := store.migrationOrigins()
		return true, e
	case "forgotten":
		_, e := store.deletions()
		return true, e
	case "forgotten-acks":
		_, e := store.deletionAcks()
		return true, e
	case "copies":
		_, e := store.copyLocations(strings.TrimSuffix(filepath.Base(path), ".json"))
		return true, e
	}
	return false, nil
}
