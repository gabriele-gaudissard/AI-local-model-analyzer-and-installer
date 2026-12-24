package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type standardUpdateTarget struct{ Path, Hash string }
type standardUpdateState struct {
	Schema                             int
	Version, Hash, Phase, Token, Error string
	Targets                            []standardUpdateTarget
	Files                              []updateSnapshotFile
	Chat                               bool
}

func standardUpdateDir(hash string) string {
	return filepath.Join(automaticUpdatePlatformDir(appDir()), hash)
}
func standardUpdateActive() string {
	return filepath.Join(automaticUpdatePlatformDir(appDir()), "standard-active.json")
}
func saveStandardUpdate(s standardUpdateState) error {
	b, _ := json.Marshal(s)
	return atomicWrite(filepath.Join(standardUpdateDir(s.Hash), "standard-state.json"), b)
}
func readStandardUpdate(hash string) (standardUpdateState, error) {
	var s standardUpdateState
	if !hashPattern.MatchString(hash) {
		return s, fmt.Errorf("Invalid Standard update reference")
	}
	b, e := readUpdateJournal(filepath.Join(standardUpdateDir(hash), "standard-state.json"), 16<<20)
	if e != nil {
		return s, e
	}
	if len(b) > 16<<20 || json.Unmarshal(b, &s) != nil || s.Schema != 1 || s.Hash != hash || canonicalVersion(s.Version) == "" || len(s.Targets) < 1 || len(s.Targets) > 2 || !conversationID.MatchString(s.Token) {
		return s, fmt.Errorf("Invalid Standard update state")
	}
	if !contains([]string{"prepared", "snapshotting", "snapshot-ready", "replacing", "trial", "committed", "rolled-back"}, s.Phase) {
		return s, fmt.Errorf("Unsupported Standard update phase")
	}
	seen := map[string]bool{}
	for _, p := range s.Targets {
		if !filepath.IsAbs(p.Path) || filepath.Clean(p.Path) != p.Path || !hashPattern.MatchString(p.Hash) || seen[p.Path] {
			return s, fmt.Errorf("Invalid Standard update target")
		}
		seen[p.Path] = true
	}
	return s, nil
}
func standardUpdateTargets() ([]standardUpdateTarget, error) {
	self, e := os.Executable()
	if e != nil {
		return nil, e
	}
	self, e = filepath.EvalSymlinks(self)
	if e != nil {
		return nil, e
	}
	names := []string{self, chatExecutable()}
	if b, e := readUpdatePolicyBytes(filepath.Join(appDir(), "analyzer-path.txt")); e == nil {
		p := strings.TrimSpace(string(b))
		if !filepath.IsAbs(p) {
			return nil, fmt.Errorf("Invalid installed Analyzer reference")
		}
		names = append(names, p)
	} else if !os.IsNotExist(e) {
		return nil, e
	}
	seen := map[string]bool{}
	targets := []standardUpdateTarget{}
	reference, e := fileDigest(self)
	if e != nil {
		return nil, e
	}
	for _, p := range names {
		p = filepath.Clean(p)
		key := p
		if strings.HasSuffix(updateAsset(), ".exe") {
			key = strings.ToLower(key)
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		st, e := os.Lstat(p)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return nil, e
		}
		if !st.Mode().IsRegular() || !isAppBinary(p) {
			return nil, fmt.Errorf("Installed application target requires manual inspection")
		}
		h, e := fileDigest(p)
		if e != nil {
			return nil, e
		}
		if h != reference {
			return nil, fmt.Errorf("Analyzer and Chat versions differ; repair the installation before automatic activation")
		}
		targets = append(targets, standardUpdateTarget{p, h})
	}
	if len(targets) < 1 || len(targets) > 2 {
		return nil, fmt.Errorf("Installed application set is ambiguous")
	}
	return targets, nil
}
func standardSnapshotExcluded(rel string, s standardUpdateState) bool {
	first := strings.Split(filepath.ToSlash(rel), "/")[0]
	if excludedSnapshotPath(rel) || contains([]string{"automatic-updates", "models", "update-quarantine"}, first) {
		return true
	}
	for _, p := range s.Targets {
		if filepath.Join(appDir(), rel) == p.Path {
			return true
		}
	}
	return false
}
func snapshotStandardData(ctx context.Context, s *standardUpdateState) error {
	s.Files = nil
	root := appDir()
	stage := filepath.Join(standardUpdateDir(s.Hash), "snapshot")
	e := filepath.WalkDir(root, func(path string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(root, path)
		if e != nil || rel == "." {
			return e
		}
		if standardSnapshotExcluded(rel, *s) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		source, st, e := regularBelow(root, rel)
		if e != nil {
			return e
		}
		if st.Size() > 256<<20 {
			return fmt.Errorf("Update data snapshot file exceeds limit")
		}
		free, _, e := portableDisk(root)
		if e != nil {
			return e
		}
		if free < uint64(st.Size())+64<<20 {
			return fmt.Errorf("Insufficient storage for update snapshot")
		}
		h, e := fullDigest(ctx, source)
		if e != nil {
			return e
		}
		if e = copyVerified(ctx, source, filepath.Join(stage, rel), func(int64) {}); e != nil {
			return e
		}
		if got, e := fullDigest(ctx, filepath.Join(stage, rel)); e != nil || got != h {
			return fmt.Errorf("Standard update snapshot verification failed")
		}
		s.Files = append(s.Files, updateSnapshotFile{filepath.ToSlash(rel), h, uint32(st.Mode().Perm()), st.Size()})
		return nil
	})
	if e != nil {
		return e
	}
	s.Phase = "snapshot-ready"
	return saveStandardUpdate(*s)
}
func restoreStandardData(ctx context.Context, s standardUpdateState) error {
	root := appDir()
	snapshot := filepath.Join(standardUpdateDir(s.Hash), "snapshot")
	known := map[string]bool{}
	for _, f := range s.Files {
		src, st, e := regularBelow(snapshot, filepath.FromSlash(f.Path))
		if e != nil || st.Size() != f.Size {
			return fmt.Errorf("Standard update backup is incomplete")
		}
		h, e := fullDigest(ctx, src)
		if e != nil || h != f.Hash {
			return fmt.Errorf("Standard update backup is corrupt")
		}
		known[filepath.FromSlash(f.Path)] = true
	}
	// Retain files created by the failed version in quarantine instead of deleting
	// unknown data. They are excluded from the restored application's active view.
	if e := filepath.WalkDir(root, func(path string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(root, path)
		if e != nil || rel == "." {
			return e
		}
		if standardSnapshotExcluded(rel, s) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() || known[rel] {
			return nil
		}
		if _, _, e = regularBelow(root, rel); e != nil {
			return e
		}
		dest := filepath.Join(root, "update-quarantine", s.Hash, rel)
		if e = os.MkdirAll(filepath.Dir(dest), 0700); e != nil {
			return e
		}
		if _, e = os.Lstat(dest); !os.IsNotExist(e) {
			return fmt.Errorf("Recovery quarantine destination already exists")
		}
		return os.Rename(path, dest)
	}); e != nil {
		return e
	}
	for _, f := range s.Files {
		if e := copyVerified(ctx, filepath.Join(snapshot, filepath.FromSlash(f.Path)), filepath.Join(root, filepath.FromSlash(f.Path)), func(int64) {}); e != nil {
			return e
		}
	}
	return nil
}
func standardTrialHash() string {
	for i, a := range os.Args {
		if a == "--standard-update-trial" && i+1 < len(os.Args) {
			return os.Args[i+1]
		}
	}
	return ""
}
func acknowledgeStandardTrial() error {
	hash := standardTrialHash()
	if hash == "" {
		return nil
	}
	s, e := readStandardUpdate(hash)
	if e != nil {
		return e
	}
	if s.Phase != "trial" || canonicalVersion(appVersion) != canonicalVersion(s.Version) {
		return fmt.Errorf("Invalid Standard trial version")
	}
	if e = validatePortableData(); e != nil {
		return e
	}
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	h, e := fileDigest(exe)
	if e != nil || h != s.Hash {
		return fmt.Errorf("Standard trial executable changed")
	}
	b, _ := json.Marshal(map[string]string{"Token": s.Token, "Hash": h, "Version": appVersion})
	return atomicWrite(filepath.Join(standardUpdateDir(hash), "standard-healthy.json"), b)
}

func standardTrialRequest(ctx context.Context, s standardUpdateState, route string) error {
	role := "analyzer"
	if s.Chat {
		role = "chat"
	}
	b, e := readUpdatePolicyBytes(filepath.Join(appDir(), "sessions", role+".json"))
	if e != nil {
		return e
	}
	var info instanceInfo
	if json.Unmarshal(b, &info) != nil || !instanceURLPattern.MatchString(info.URL) || len(info.Token) != 64 {
		return fmt.Errorf("Invalid Standard trial session")
	}
	req, e := http.NewRequestWithContext(ctx, "POST", info.URL+"api/"+route, strings.NewReader(`{}`))
	if e != nil {
		return e
	}
	req.Header.Set("X-LocalAI-Token", info.Token)
	response, e := localClient.Do(req)
	if e != nil {
		return e
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		return fmt.Errorf("Standard trial interface is not ready")
	}
	return nil
}
func runStandardUpdate(hash string, recovery bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	gate, e := lockStorage(ctx, filepath.Join(appDir(), "automatic-update-activation.lock"))
	if e != nil {
		return e
	}
	defer gate.Close()
	s, e := readStandardUpdate(hash)
	if e != nil {
		return e
	}
	if s.Phase == "committed" || s.Phase == "rolled-back" {
		return clearUpdateMarker(ctx, standardUpdateActive(), hash)
	}
	mutation, e := lockStorage(ctx, filepath.Join(appDir(), "mutation.lock"))
	if e != nil {
		return e
	}
	defer mutation.Close()
	sessions, e := waitUpdateSessions(ctx)
	if e != nil {
		return e
	}
	defer func() {
		for _, f := range sessions {
			f.Close()
		}
	}()
	dir := standardUpdateDir(hash)
	rollback := func(cause error) error {
		if s.Phase != "prepared" && s.Phase != "snapshotting" {
			// Validate all executable backups before changing either application.
			for i, p := range s.Targets {
				if h, e := fileDigest(filepath.Join(dir, fmt.Sprintf("previous-%d", i))); e != nil || h != p.Hash {
					return fmt.Errorf("Standard rollback executable backup is corrupt")
				}
				current, e := fileDigest(p.Path)
				if e != nil || current != p.Hash && current != s.Hash {
					return fmt.Errorf("Standard update target changed outside the transaction")
				}
			}
			if e := restoreStandardData(ctx, s); e != nil {
				return e
			}
			for i, p := range s.Targets {
				h, _ := fileDigest(p.Path)
				if h != p.Hash {
					if e := replaceUpdateFile(ctx, filepath.Join(dir, fmt.Sprintf("previous-%d", i)), p.Path, h); e != nil {
						return e
					}
				}
			}
		}
		s.Phase = "rolled-back"
		s.Error = cause.Error()
		if e := saveStandardUpdate(s); e != nil {
			return e
		}
		if e := recordAutomaticActivation(appDir(), hash, "rolled-back", s.Error); e != nil {
			return e
		}
		return clearUpdateMarker(ctx, standardUpdateActive(), hash)
	}
	if recovery || s.Phase != "prepared" {
		return rollback(fmt.Errorf("Interrupted Standard update recovered"))
	}
	p, candidate, e := readPreparedAutomaticUpdate(appDir())
	if e != nil {
		return e
	}
	if p.Hash != hash || p.Version != s.Version {
		return fmt.Errorf("Standard update preparation changed")
	}
	for i, t := range s.Targets {
		if h, e := fileDigest(t.Path); e != nil || h != t.Hash || !isAppBinary(t.Path) {
			return fmt.Errorf("Standard update destination changed")
		}
		if e = copyVerified(ctx, t.Path, filepath.Join(dir, fmt.Sprintf("previous-%d", i)), func(int64) {}); e != nil {
			return e
		}
	}
	s.Phase = "snapshotting"
	if e = saveStandardUpdate(s); e != nil {
		return e
	}
	if e = snapshotStandardData(ctx, &s); e != nil {
		return e
	}
	s.Phase = "replacing"
	if e = saveStandardUpdate(s); e != nil {
		return e
	}
	for _, t := range s.Targets {
		if e = replaceUpdateFile(ctx, candidate, t.Path, t.Hash); e != nil {
			return rollback(e)
		}
	}
	s.Phase = "trial"
	if e = saveStandardUpdate(s); e != nil {
		return e
	}
	for _, f := range sessions {
		f.Close()
	}
	sessions = nil
	args := []string{"--no-browser", "--skip-update", "--standard-update-trial", hash, "--web-advisor"}
	if s.Chat {
		args[len(args)-1] = "--chat"
	}
	trial := exec.Command(s.Targets[0].Path, args...)
	configureUpdateProcess(trial)
	if e = trial.Start(); e != nil {
		return rollback(e)
	}
	done := make(chan error, 1)
	go func() { done <- trial.Wait() }()
	healthy := false
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		var ack struct{ Token, Version, Hash string }
		b, _ := readUpdatePolicyBytes(filepath.Join(dir, "standard-healthy.json"))
		if json.Unmarshal(b, &ack) == nil && ack.Token == s.Token && ack.Version == s.Version && ack.Hash == hash {
			q, stop := context.WithTimeout(ctx, time.Second)
			ready := standardTrialRequest(q, s, "instance")
			stop()
			if ready == nil {
				healthy = true
				break
			}
		}
		select {
		case <-done:
			deadline = time.Now()
		case <-time.After(100 * time.Millisecond):
		}
	}
	if !healthy {
		_ = trial.Process.Kill()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
		}
		sessions, e = waitUpdateSessions(ctx)
		if e != nil {
			return e
		}
		return rollback(fmt.Errorf("New Standard application failed startup health check"))
	}
	if st, e := os.Stat(chatExecutable()); e == nil && st.Mode().IsRegular() {
		if e = recordChatVersion(chatExecutable(), s.Version); e != nil {
			cause := e
			_ = trial.Process.Kill()
			sessions, e = waitUpdateSessions(ctx)
			if e != nil {
				return e
			}
			return rollback(cause)
		}
	}
	s.Phase = "committed"
	if e = saveStandardUpdate(s); e != nil {
		_ = trial.Process.Kill()
		return e
	}
	if e = recordAutomaticActivation(appDir(), hash, "committed", ""); e != nil {
		return e
	}
	if e = clearUpdateMarker(ctx, standardUpdateActive(), hash); e != nil {
		return e
	}
	if runtime.GOOS == "windows" && !s.Chat && !contains(os.Args, "--no-browser") {
		// Validate through the token-protected trial server, then restore the
		// native Analyzer entry point instead of changing its visual interface.
		if e = standardTrialRequest(ctx, s, "quit"); e != nil {
			return e
		}
		select {
		case <-done:
		case <-time.After(30 * time.Second):
			return fmt.Errorf("Updated Analyzer did not release its trial session")
		}
		c := exec.Command(s.Targets[0].Path, "--advisor", "--skip-update")
		configureUpdateProcess(c)
		if e = c.Start(); e != nil {
			return e
		}
		return c.Process.Release()
	}
	_ = existingInstance(filepath.Join(appDir(), "sessions", map[bool]string{true: "chat.json", false: "analyzer.json"}[s.Chat]), s.Chat)
	return nil
}
func handleStandardAutomaticUpdate() bool {
	if isPortable() || bootstrapRoot != "" || standardTrialHash() != "" {
		return false
	}
	for i, a := range os.Args {
		if a == "--standard-apply-update" && i+1 < len(os.Args) {
			hash := os.Args[i+1]
			self, e := os.Executable()
			if e == nil && filepath.Dir(self) == standardUpdateDir(hash) {
				e = runStandardUpdate(hash, false)
			} else {
				e = fmt.Errorf("Invalid Standard updater location")
			}
			if e != nil {
				fmt.Fprintln(os.Stderr, e)
			} else if restored, x := readStandardUpdate(hash); x == nil && restored.Phase == "rolled-back" {
				reopenAfterVerifiedRollback(restored.Targets[0].Path, restored.Chat, restored.Error)
			}
			return true
		}
	}
	if b, e := readUpdatePolicyBytes(standardUpdateActive()); e == nil {
		if e = runStandardUpdate(string(b), true); e != nil {
			fmt.Fprintln(os.Stderr, e)
			return true
		}
		return false
	} else if !os.IsNotExist(e) {
		fmt.Fprintln(os.Stderr, e)
		return true
	}
	if skipAutoUpdate() {
		return false
	}
	p, e := readAutomaticUpdatePolicy(appDir())
	if e != nil {
		return false
	}
	ready, _, e := readPreparedAutomaticUpdate(appDir())
	if e != nil || !newer(ready.Version, appVersion) {
		return false
	}
	if !ready.Manual && (!p.Enabled || p.Apply != "restart") {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	coord, stopCoord := context.WithTimeout(ctx, 500*time.Millisecond)
	gate, e := lockStorage(coord, filepath.Join(appDir(), "automatic-update-activation.lock"))
	stopCoord()
	if e != nil {
		return false
	}
	defer gate.Close()
	if _, e = os.Lstat(standardUpdateActive()); e == nil {
		return true
	} else if !os.IsNotExist(e) {
		return false
	}
	probe, stop := context.WithTimeout(ctx, 500*time.Millisecond)
	sessions, e := waitUpdateSessions(probe)
	stop()
	if e != nil {
		return false
	}
	defer func() {
		for _, f := range sessions {
			f.Close()
		}
	}()
	if e = launchStandardActivation(ctx, ready, chatLaunchMode()); e != nil {
		fmt.Fprintln(os.Stderr, e)
		return true
	}
	return true
}

func launchStandardActivation(ctx context.Context, ready preparedAutomaticUpdate, chat bool) error {
	targets, e := standardUpdateTargets()
	if e != nil {
		return e
	}
	token, e := newConversationID()
	if e != nil {
		return e
	}
	s := standardUpdateState{Schema: 1, Version: ready.Version, Hash: ready.Hash, Phase: "prepared", Token: token, Targets: targets, Chat: chat}
	dir := standardUpdateDir(ready.Hash)
	helper := filepath.Join(dir, "updater")
	if strings.HasSuffix(updateAsset(), ".exe") {
		helper += ".exe"
	}
	self, e := os.Executable()
	if e != nil {
		return e
	}
	if e = copyVerified(ctx, self, helper, func(int64) {}); e != nil {
		return e
	}
	if e = saveStandardUpdate(s); e != nil {
		return e
	}
	if e = createUpdateMarker(ctx, standardUpdateActive(), ready.Hash); e != nil {
		return e
	}
	c := exec.Command(helper, "--standard-apply-update", ready.Hash)
	configureUpdateProcess(c)
	if e = c.Start(); e != nil {
		return e
	}
	return c.Process.Release()
}

// Used by the authenticated server middleware while the data snapshot is held.
func standardTrialAllows(r *http.Request) bool {
	if standardTrialHash() == "" || contains([]string{"/api/instance", "/api/heartbeat", "/api/quit"}, r.URL.Path) || !strings.HasPrefix(r.URL.Path, "/api/") {
		return true
	}
	_, e := os.Lstat(standardUpdateActive())
	return os.IsNotExist(e)
}
