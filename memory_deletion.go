package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Deletion controls contain identifiers and fingerprints, never memory text.
// They survive restart/restore and travel only between explicitly authorized stores.
type forgottenMemory struct {
	ID, Fingerprint string
	Stores, Sources []string
}
type memoryDeletion struct {
	Schema  int
	ID      string
	Records []forgottenMemory
}
type memoryTarget struct{ Origin, ID, Revision string }
type memoryEffect struct {
	Target    memoryTarget
	Content   string
	Exclusive bool
}
type memoryDeletionResult struct {
	Deleted int
	Pending []string
	Errors  []string
}

func (s memoryStore) identity() (string, error) {
	if e := s.check(); e != nil {
		return "", e
	}
	p := filepath.Join(s.Dir, ".store-id")
	b, e := os.ReadFile(p)
	if e == nil {
		v := strings.TrimSpace(string(b))
		if !conversationID.MatchString(v) {
			return "", fmt.Errorf("Invalid memory storage identity")
		}
		return v, nil
	}
	if !os.IsNotExist(e) {
		return "", e
	}
	id, e := newConversationID()
	if e != nil {
		return "", e
	}
	if e = atomicWrite(p, []byte(id)); e != nil {
		return "", e
	}
	return id, nil
}
func (s memoryStore) copyLocations(id string) ([]string, error) {
	b, e := os.ReadFile(filepath.Join(s.Dir, "copies", id+".json"))
	var ids []string
	if e != nil && !os.IsNotExist(e) {
		return nil, e
	}
	if e == nil {
		if len(b) > 32768 || json.Unmarshal(b, &ids) != nil || len(ids) > 200 {
			return nil, fmt.Errorf("Invalid memory copy inventory")
		}
		for _, id := range ids {
			if !conversationID.MatchString(id) {
				return nil, fmt.Errorf("Invalid memory copy inventory")
			}
		}
	}
	origins, e := s.migrationOrigins()
	if e != nil {
		return nil, e
	}
	for _, origin := range origins {
		if origin.ID == id {
			ids = append(ids, origin.StoreID)
		}
	}
	if raw, e := os.ReadFile(filepath.Join(s.Dir, ".store-id")); e == nil {
		own := strings.TrimSpace(string(raw))
		if !conversationID.MatchString(own) {
			return nil, fmt.Errorf("Invalid memory storage identity")
		}
		ids = append(ids, own)
	} else if !os.IsNotExist(e) {
		return nil, e
	}
	return uniqueIDs(ids), nil
}
func uniqueIDs(ids []string) []string {
	m := map[string]bool{}
	out := []string{}
	for _, id := range ids {
		if !m[id] {
			out = append(out, id)
			m[id] = true
		}
	}
	sort.Strings(out)
	return out
}

// Caller holds both store locks. Register ownership before making a new copy.
func rememberCopyLocations(src, dst memoryStore, r *memoryRecord) error {
	a, e := src.identity()
	if e != nil {
		return e
	}
	b, e := dst.identity()
	if e != nil {
		return e
	}
	ids, e := src.copyLocations(r.ID)
	if e != nil {
		return e
	}
	other, e := dst.copyLocations(r.ID)
	if e != nil {
		return e
	}
	ids = uniqueIDs(append(append(ids, other...), a, b))
	raw, _ := json.Marshal(ids)
	for _, s := range []memoryStore{src, dst} {
		if e = atomicWrite(filepath.Join(s.Dir, "copies", r.ID+".json"), raw); e != nil {
			return e
		}
	}
	return nil
}
func (s memoryStore) deletions() ([]memoryDeletion, error) {
	if e := s.check(); e != nil {
		return nil, e
	}
	files, e := os.ReadDir(filepath.Join(s.Dir, "forgotten"))
	if os.IsNotExist(e) {
		return nil, nil
	}
	if e != nil {
		return nil, e
	}
	out := []memoryDeletion{}
	for _, f := range files {
		if f.IsDir() {
			continue
		}
		if len(out) >= 10000 {
			return nil, fmt.Errorf("Too many memory deletion records")
		}
		b, e := os.ReadFile(filepath.Join(s.Dir, "forgotten", f.Name()))
		if e != nil {
			return nil, e
		}
		var d memoryDeletion
		if len(b) > 1<<20 || json.Unmarshal(b, &d) != nil || (d.Schema != 1 && d.Schema != 2) || !conversationID.MatchString(d.ID) || f.Name() != d.ID+".json" || len(d.Records) > 400 {
			return nil, fmt.Errorf("Invalid memory deletion record")
		}
		for _, r := range d.Records {
			if !conversationID.MatchString(r.ID) || !hashPattern.MatchString(r.Fingerprint) {
				return nil, fmt.Errorf("Invalid memory deletion record")
			}
			if len(r.Stores) > 200 || len(r.Sources) > 100 {
				return nil, fmt.Errorf("Invalid memory deletion record")
			}
			for _, id := range r.Sources {
				if !conversationID.MatchString(id) {
					return nil, fmt.Errorf("Invalid memory deletion record")
				}
			}
			for _, id := range r.Stores {
				if !conversationID.MatchString(id) {
					return nil, fmt.Errorf("Invalid memory deletion record")
				}
			}
		}
		out = append(out, d)
	}
	return out, nil
}
func (s memoryStore) forgotten(r memoryRecord) (bool, error) {
	index, e := s.deletionIndex()
	return index.blocks(r), e
}
func lockMemories(ctx context.Context, stores []memoryStore) (func(), error) {
	byDir := map[string]memoryStore{}
	for _, s := range stores {
		if e := s.check(); e != nil {
			return nil, e
		}
		byDir[s.Dir] = s
	}
	dirs := []string{}
	for d := range byDir {
		dirs = append(dirs, d)
	}
	sort.Strings(dirs)
	var held []*os.File
	done := func() {
		for _, f := range held {
			f.Close()
		}
	}
	for _, d := range dirs {
		f, e := lockStorage(ctx, filepath.Join(d, "write.lock"))
		if e != nil {
			done()
			return nil, e
		}
		held = append(held, f)
	}
	return done, nil
}

// No timestamp resolution: only an explicit user command, stable IDs and revisions
// authorize a new deletion. Reconciliation applies durable tombstones after reconnect.
func reconcileMemoryDeletions(stores []memoryStore) error {
	available := []memoryStore{}
	for _, s := range stores {
		if s.check() == nil {
			if _, e := os.Stat(s.Dir); e == nil {
				available = append(available, s)
			}
		}
	}
	if len(available) == 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	done, e := lockMemories(ctx, available)
	if e != nil {
		return e
	}
	defer done()
	all := map[string]memoryDeletion{}
	for _, s := range available {
		ds, e := s.deletions()
		if e != nil {
			return e
		}
		for _, d := range ds {
			d.Schema = 2
			if prior, ok := all[d.ID]; ok {
				a, _ := json.Marshal(prior)
				b, _ := json.Marshal(d)
				if string(a) != string(b) {
					return fmt.Errorf("Conflicting memory deletion record")
				}
			}
			all[d.ID] = d
		}
	}
	records := []memoryDeletion{}
	for _, d := range all {
		records = append(records, d)
	}
	index := indexMemoryDeletions(records)
	for _, s := range available {
		for _, d := range all {
			raw, _ := json.Marshal(d)
			path := filepath.Join(s.Dir, "forgotten", d.ID+".json")
			if prior, err := os.ReadFile(path); err == nil {
				var legacy memoryDeletion
				if json.Unmarshal(prior, &legacy) != nil {
					return fmt.Errorf("Invalid memory deletion record")
				}
				oldSchema := legacy.Schema
				legacy.Schema = 2
				normalized, _ := json.Marshal(legacy)
				if string(normalized) != string(raw) {
					return fmt.Errorf("Conflicting memory deletion record")
				}
				if oldSchema == 2 {
					continue
				}
				if e = atomicWrite(filepath.Join(s.Dir, "backups", "deletion-controls", d.ID+"-schema1.json"), prior); e != nil {
					return e
				}
			} else if !os.IsNotExist(err) {
				return err
			}
			if e = atomicWrite(path, raw); e != nil {
				return e
			}
		}
		rows, issues := s.list()

		for _, r := range rows {
			if r.Deleted {
				continue
			}
			blocked := index.blocks(r)
			if blocked {
				next, e := reviseMemory(r, "", r.Category, true)
				if e != nil {
					return e
				}
				if e = s.writeLocked(next, r.Revision); e != nil {
					return e
				}
			}
		}
		if len(all) > 0 && len(issues) == 0 {
			id, e := s.identity()
			if e != nil {
				return e
			}
			for _, d := range all {
				if e = s.writeDeletionAck(memoryDeletionAck{1, d.ID, id}); e != nil {
					return e
				}
			}
		}
	}
	return exchangeDeletionAcks(available)
}
func (m *memoryManager) forget(ctx context.Context, targets []memoryTarget) (memoryDeletionResult, error) {
	result := memoryDeletionResult{Pending: []string{}, Errors: []string{}}
	if len(targets) == 0 || len(targets) > 400 {
		return result, fmt.Errorf("Select the memories to forget")
	}
	stores := m.stores()
	available := []memoryStore{}
	for _, s := range stores {
		if e := s.check(); e != nil {
			result.Errors = append(result.Errors, s.Origin+": "+e.Error())
			continue
		}
		available = append(available, s)
	}
	done, e := lockMemories(ctx, available)
	if e != nil {
		return result, e
	}
	defer done()
	d := memoryDeletion{Schema: 2}
	d.ID, e = newConversationID()
	if e != nil {
		return result, e
	}
	selected := map[string]bool{}
	for _, t := range targets {
		store, e := m.store(t.Origin)
		if e != nil {
			return result, e
		}
		r, e := store.read(t.ID)
		if e != nil {
			return result, e
		}
		if r.Deleted || r.Revision != t.Revision {
			return result, fmt.Errorf("Memory changed; refresh and try again")
		}
		key := r.ID + ":" + r.Fingerprint
		if selected[key] {
			continue
		}
		selected[key] = true
		known, e := store.copyLocations(r.ID)
		if e != nil {
			return result, e
		}
		d.Records = append(d.Records, forgottenMemory{r.ID, r.Fingerprint, known, append([]string{}, r.ConversationIDs...)})
	}
	selectedTargets := map[memoryTarget]bool{}
	for _, target := range targets {
		selectedTargets[target] = true
	}
	for _, store := range available {
		for _, item := range d.Records {
			r, err := store.read(item.ID)
			if err == nil && !r.Deleted && r.Fingerprint != item.Fingerprint && !selectedTargets[memoryTarget{store.Origin, r.ID, r.Revision}] {
				return result, fmt.Errorf("Select all conflicting versions before deleting this identity")
			}
		}
	}
	serialized, _ := json.Marshal(d)
	if len(serialized) > 1<<20 {
		return result, fmt.Errorf("Invalid memory deletion record")
	}
	// Persist the suppression first. A crash can delay tombstones, never reactivate data.
	for _, s := range available {
		raw, _ := json.Marshal(d)
		if e = atomicWrite(filepath.Join(s.Dir, "forgotten", d.ID+".json"), raw); e != nil {
			return result, e
		}
	}
	for _, s := range available {
		id, e := s.identity()
		if e != nil {
			return result, e
		}
		index, e := s.deletionIndex()
		if e != nil {
			return result, e
		}
		errorsBefore := len(result.Errors)
		rows, issues := s.list()
		if len(issues) > 0 {
			result.Errors = append(result.Errors, issues...)
		}
		for _, r := range rows {
			if r.Deleted {
				continue
			}
			blocked := index.blocks(r)
			if !blocked {
				continue
			}
			next, e := reviseMemory(r, "", r.Category, true)
			if e == nil {
				e = s.writeLocked(next, r.Revision)
			}
			if e != nil {
				result.Errors = append(result.Errors, s.Origin+": "+e.Error())
			} else {
				result.Deleted++
			}
		}
		if errorsBefore == len(result.Errors) {
			if e = s.writeDeletionAck(memoryDeletionAck{1, d.ID, id}); e != nil {
				result.Errors = append(result.Errors, e.Error())
			}
		}
	}
	if e = exchangeDeletionAcks(available); e != nil {
		result.Errors = append(result.Errors, e.Error())
	}
	if pending, e := pendingMemoryDeletionStores(available); e != nil {
		result.Errors = append(result.Errors, e.Error())
	} else {
		result.Pending = pending
	}
	return result, nil
}
func (m *memoryManager) chatMemoryEffects(id string) []memoryEffect {
	effects := []memoryEffect{}
	if !conversationID.MatchString(id) {
		return effects
	}
	rows := mergeMemory(m.stores())
	fingerprints := map[string]bool{}
	for _, entry := range rows.Entries {
		for _, c := range entry.Copies {
			if memoryHasChat(c.Record, id) {
				fingerprints[c.Record.Fingerprint] = true
			}
		}
	}
	for _, entry := range rows.Entries {
		for _, c := range entry.Copies {
			r := c.Record
			if !memoryHasChat(r, id) && !fingerprints[r.Fingerprint] {
				continue
			}
			effects = append(effects, memoryEffect{memoryTarget{c.Origin, r.ID, r.Revision}, r.Content, memoryHasChat(r, id) && len(r.ConversationIDs) == 1 && !r.Autonomous})
		}
	}
	shared := map[string]bool{}
	for _, effect := range effects {
		if !effect.Exclusive {
			shared[effect.Target.ID] = true
		}
	}
	for i := range effects {
		if shared[effects[i].Target.ID] {
			effects[i].Exclusive = false
		}
	}
	return effects
}
func (m *memoryManager) deleteChatMemory(ctx context.Context, id string, remove bool, chosen []memoryTarget, explicit ...bool) (memoryDeletionResult, error) {
	result := memoryDeletionResult{}
	effects := m.chatMemoryEffects(id)
	targets := []memoryTarget{}
	allowed := map[memoryTarget]bool{}
	for _, v := range effects {
		allowed[v.Target] = true
		if remove && v.Exclusive && (len(explicit) == 0 || !explicit[0]) {
			targets = append(targets, v.Target)
		}
	}
	if len(chosen) > 0 && !remove {
		return result, fmt.Errorf("Select the memories to forget")
	}
	for _, t := range chosen {
		if !allowed[t] {
			return result, fmt.Errorf("Memory changed; refresh and try again")
		}
		targets = append(targets, t)
	}
	if len(targets) > 0 {
		var e error
		result, e = m.forget(ctx, targets)
		if e != nil {
			return result, e
		}
	}
	// Keep provenance on preserved memories, without an active reference to a deleted chat.
	for _, s := range m.stores() {
		if s.check() != nil {
			continue
		}
		rows, issues := s.list()
		if len(issues) > 0 {
			result.Errors = append(result.Errors, issues...)
		}
		for _, r := range rows {
			if r.Deleted || !memoryHasChat(r, id) {
				continue
			}
			next, e := reviseMemory(r, r.Content, r.Category, false)
			if e != nil {
				return result, e
			}
			next.ConversationIDs = nil
			for _, v := range r.ConversationIDs {
				if v != id {
					next.ConversationIDs = append(next.ConversationIDs, v)
				}
			}
			next.DeletedConversationIDs = uniqueIDs(append(next.DeletedConversationIDs, id))
			if len(next.ConversationIDs) == 0 {
				next.Autonomous = true
			}
			if e = s.write(next, r.Revision); e != nil {
				return result, e
			}
		}
	}
	return result, nil
}

func presentMemoryDeletion(result memoryDeletionResult) memoryDeletionResult {
	for i, issue := range result.Errors {
		result.Errors[i] = localizedError(issue)
	}
	return result
}
