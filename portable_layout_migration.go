package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

var layoutOwned = []string{"data", "models", "runtime", "launchers", "cache", "temp", "logs", "backups", "licenses", "installation.json", "RELEASE.json", "localai-portable.json"}

type layoutMigrationState struct {
	Schema                           int
	ID, InstallationID, Phase, Error string
	Moved                            map[string]bool
	NoBrowser                        bool
	BackupReady                      bool
}

func layoutStatePath(hidden string) string {
	return filepath.Join(hidden, "repair", "layout-migration.json")
}
func readLayoutState(hidden string) (layoutMigrationState, error) {
	var s layoutMigrationState
	raw, e := os.ReadFile(layoutStatePath(hidden))
	if e != nil {
		return s, e
	}
	if len(raw) > 32768 || json.Unmarshal(raw, &s) != nil || s.Schema != 1 || !conversationID.MatchString(s.ID) || !conversationID.MatchString(s.InstallationID) {
		return s, fmt.Errorf("Invalid portable migration state")
	}
	for key := range s.Moved {
		if !contains(layoutOwned, key) {
			return s, fmt.Errorf("Invalid portable migration state")
		}
	}
	return s, nil
}
func saveLayoutState(hidden string, s layoutMigrationState) error {
	raw, _ := json.MarshalIndent(s, "", "  ")
	return atomicWrite(layoutStatePath(hidden), raw)
}

// A durable journal fences new application processes while handles are released
// for Windows directory renames. The independent helper bypasses initPortable.
func checkLayoutMigration(executable string) error {
	base := filepath.Dir(executable)
	for i := 0; i < 5; i++ {
		hidden := filepath.Join(base, portableInternal)
		if filepath.Base(base) == portableInternal {
			hidden = base
		}
		if _, e := os.Stat(layoutStatePath(hidden)); e == nil {
			state, e := readLayoutState(hidden)
			if e != nil {
				return e
			}
			if state.Phase != "committed" {
				return fmt.Errorf("Portable migration is running. Use Restore Launcher in .local-ai if interrupted.")
			}
			return nil
		} else if !os.IsNotExist(e) {
			return e
		}
		parent := filepath.Dir(base)
		if parent == base {
			break
		}
		base = parent
	}
	return nil
}
func prepareLayoutMigration(root string) (string, error) {
	if filepath.Base(root) == portableInternal {
		return "", fmt.Errorf("Portable storage already uses the internal folder")
	}
	raw, e := os.ReadFile(filepath.Join(root, portableMarker))
	if e != nil {
		return "", e
	}
	var marker portableManifest
	if json.Unmarshal(raw, &marker) != nil || !conversationID.MatchString(marker.ID) {
		return "", fmt.Errorf("Invalid portable installation")
	}
	hidden := filepath.Join(root, portableInternal)
	if st, e := os.Lstat(hidden); e == nil {
		if !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("Invalid migration destination")
		}
		prior, e := readLayoutState(hidden)
		if e != nil || prior.InstallationID != marker.ID {
			return "", fmt.Errorf("Migration destination conflicts with source")
		}
		if prior.Phase == "committed" {
			return "", fmt.Errorf("Portable storage already uses the internal folder")
		}
	} else if !os.IsNotExist(e) {
		return "", e
	}
	free, fs, e := portableDisk(root)
	if e != nil || free < 128<<20 || strings.EqualFold(fs, "FAT32") || strings.EqualFold(fs, "vfat") {
		return "", fmt.Errorf("Insufficient portable storage or unsupported filesystem")
	}
	if _, e = os.Stat(layoutStatePath(hidden)); os.IsNotExist(e) {
		id, _ := newConversationID()
		s := layoutMigrationState{Schema: 1, ID: id, InstallationID: marker.ID, Phase: "prepared", Moved: map[string]bool{}, NoBrowser: contains(os.Args, "--no-browser")}
		if e = saveLayoutState(hidden, s); e != nil {
			return "", e
		}
	}
	exe, e := os.Executable()
	if e != nil {
		return "", e
	}
	helper := filepath.Join(hidden, portableRestoreName())
	if e = copyVerified(context.Background(), exe, helper, func(int64) {}); e != nil {
		return "", e
	}
	if e = hidePortableDirectory(hidden); e != nil {
		return "", e
	}
	return helper, nil
}
func runLayoutMigration(ctx context.Context, hidden string, report func(string)) error {
	if filepath.Base(hidden) != portableInternal {
		return fmt.Errorf("Invalid migration destination")
	}
	legacy := filepath.Dir(hidden)
	s, e := readLayoutState(hidden)
	if e != nil {
		return e
	}
	if s.Phase == "committed" {
		return nil
	}
	lock, e := lockStorage(ctx, filepath.Join(hidden, "repair", "migration.lock"))
	if e != nil {
		return e
	}
	defer lock.Close()
	var held []*os.File
	defer func() {
		for _, f := range held {
			f.Close()
		}
	}()
	sessionRoot := legacy
	if s.Moved["data"] {
		sessionRoot = hidden
	} else if _, e := os.Stat(filepath.Join(legacy, "data")); os.IsNotExist(e) {
		if _, e = os.Stat(filepath.Join(hidden, "data")); e == nil {
			sessionRoot = hidden
		}
	}
	for _, role := range []string{"analyzer", "chat"} {
		f, e := lockStorage(ctx, filepath.Join(sessionRoot, "data", "sessions", role+".lock"))
		if e != nil {
			return e
		}
		held = append(held, f)
	}
	for _, relative := range []string{"mutation.lock", filepath.Join("runtime", "engine.lock")} {
		base := legacy
		if strings.HasPrefix(relative, "runtime") && (s.Moved["runtime"] || sessionRoot == hidden) {
			base = hidden
		}
		f, e := lockStorage(ctx, filepath.Join(base, relative))
		if e != nil {
			return e
		}
		held = append(held, f)
	}
	fail := func(cause error) error {
		s.Phase = "interrupted"
		s.Error = cause.Error()
		_ = saveLayoutState(hidden, s)
		return cause
	}
	// Verify installation identity on either side of an interrupted marker rename.
	valid := false
	for _, base := range []string{legacy, hidden} {
		raw, e := os.ReadFile(filepath.Join(base, portableMarker))
		var m portableManifest
		if e == nil && json.Unmarshal(raw, &m) == nil && m.ID == s.InstallationID {
			valid = true
		}
	}
	if !valid {
		return fail(fmt.Errorf("Portable storage is unavailable"))
	}
	if !s.BackupReady {
		report("Backing up portable settings")
		oldRoot, oldID := portableRoot, portableIdentity
		portableRoot = legacy
		portableIdentity = s.InstallationID
		snapshot := portableUpdateState{ID: s.ID}
		e := snapshotPortableData(ctx, &snapshot)
		portableRoot = oldRoot
		portableIdentity = oldID
		if e != nil {
			return fail(e)
		}
		s.Phase = "moving"
		s.BackupReady = true
		if e = saveLayoutState(hidden, s); e != nil {
			return e
		}
	}
	// The journal blocks all new launches. Windows cannot rename directories
	// containing open Go file handles (FILE_SHARE_DELETE is not enabled).
	for _, f := range held {
		f.Close()
	}
	held = nil
	for _, name := range layoutOwned {
		if e = ctx.Err(); e != nil {
			return fail(e)
		}
		src, dst := filepath.Join(legacy, name), filepath.Join(hidden, name)
		source, se := os.Lstat(src)
		_, de := os.Lstat(dst)
		if s.Moved[name] {
			if !os.IsNotExist(se) {
				return fail(fmt.Errorf("Migration source changed"))
			}
			if de != nil {
				return fail(de)
			}
			continue
		}
		if os.IsNotExist(se) {
			if de == nil {
				s.Moved[name] = true
				if e = saveLayoutState(hidden, s); e != nil {
					return e
				}
			}
			continue
		}
		if se != nil {
			return fail(se)
		}
		if source.Mode()&os.ModeSymlink != 0 {
			return fail(fmt.Errorf("Invalid migration source"))
		}
		if de == nil {
			return fail(fmt.Errorf("Migration destination conflicts with source"))
		}
		if !os.IsNotExist(de) {
			return fail(de)
		}
		report("Migrating portable storage")
		for attempt := 0; attempt < 100; attempt++ {
			e = os.Rename(src, dst)
			if e == nil {
				break
			}
			if ctx.Err() != nil {
				return fail(ctx.Err())
			}
			time.Sleep(100 * time.Millisecond)
		}
		if e != nil {
			return fail(e)
		}
		s.Moved[name] = true
		if e = saveLayoutState(hidden, s); e != nil {
			return e
		}
	}
	oldRoot, oldID := portableRoot, portableIdentity
	portableRoot = hidden
	portableIdentity = s.InstallationID
	defer func() { portableRoot = oldRoot; portableIdentity = oldID }()
	if e = validatePortableData(); e != nil {
		return fail(e)
	}
	for _, model := range llamaModels() {
		for _, part := range []struct{ File, Hash string }{{model.File, model.Hash}, {model.ProjectorFile, model.ProjectorHash}} {
			if part.File == "" {
				continue
			}
			if h, e := fullDigest(ctx, filepath.Join(appDir(), "gguf", part.File)); e != nil || h != part.Hash {
				return fail(fmt.Errorf("Model integrity verification failed"))
			}
		}
	}
	if e = writePortableShell(hidden, s.InstallationID); e != nil {
		return fail(e)
	}
	s.Phase = "committed"
	s.Error = ""
	if e = saveLayoutState(hidden, s); e != nil {
		return e
	}
	// Preserve legacy update/model snapshots under the hidden directory, never delete.
	if _, e = os.Stat(filepath.Join(legacy, "updates")); e == nil {
		if _, e = os.Stat(filepath.Join(hidden, "backups", "legacy-updates")); os.IsNotExist(e) {
			_ = os.Rename(filepath.Join(legacy, "updates"), filepath.Join(hidden, "backups", "legacy-updates"))
		}
	}
	report("Portable storage migration completed")
	return nil
}
func handleLayoutMigration() bool {
	exe, e := os.Executable()
	if e != nil {
		return false
	}
	hidden := filepath.Dir(exe)
	if filepath.Base(hidden) != portableInternal {
		return false
	}
	_, stateError := os.Stat(layoutStatePath(hidden))
	if !contains(os.Args, "--migrate-layout") {
		if stateError != nil {
			return false
		}
		s, e := readLayoutState(hidden)
		if e != nil || s.Phase == "committed" {
			return false
		}
		if !strings.EqualFold(filepath.Base(exe), portableRestoreName()) {
			return false
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	if e = runLayoutMigration(ctx, hidden, func(stage string) { fmt.Println(translateUI(stage)) }); e != nil {
		shellMessage(localizedError(e.Error())+"\n"+e.Error(), true)
		return true
	}
	s, _ := readLayoutState(hidden)
	args := []string{"--advisor"}
	if s.NoBrowser {
		args = append(args, "--no-browser")
	}
	child := exec.Command(portableExecutable(hidden), args...)
	configureUpdateProcess(child)
	if e = child.Start(); e == nil {
		_ = child.Process.Release()
	} else {
		shellMessage(localizedError(e.Error()), true)
	}
	return true
}
func registerLayoutMigration(mux *http.ServeMux, s *session, chatOnly bool, exit func()) {
	mux.HandleFunc("/api/portable/layout", func(w http.ResponseWriter, r *http.Request) {
		var a struct{ Confirm bool }
		if e := decode(w, r, &a); e != nil {
			problem(w, e)
			return
		}
		if !isPortable() {
			problem(w, fmt.Errorf("Portable Edition required"))
			return
		}
		if !a.Confirm {
			jsonOut(w, map[string]any{"Legacy": filepath.Base(portableRoot) != portableInternal, "Root": portableVisibleRoot(portableRoot)})
			return
		}
		if e := settleSession(r.Context(), s, false); e != nil {
			problem(w, e)
			return
		}
		if e := portablePeerRequest(chatOnly, "quit"); e != nil {
			s.Lock()
			s.closing = false
			s.Unlock()
			problem(w, e)
			return
		}
		helper, e := prepareLayoutMigration(portableRoot)
		if e != nil {
			s.Lock()
			s.closing = false
			s.Unlock()
			problem(w, e)
			return
		}
		cmd := exec.Command(helper, "--migrate-layout")
		configureUpdateProcess(cmd)
		if e = cmd.Start(); e != nil {
			s.Lock()
			s.closing = false
			s.Unlock()
			problem(w, e)
			return
		}
		_ = cmd.Process.Release()
		jsonOut(w, map[string]bool{"ok": true})
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		exit()
	})
}
