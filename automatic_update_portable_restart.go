package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func readPreparedAutomaticUpdate(root string) (preparedAutomaticUpdate, string, error) {
	var p preparedAutomaticUpdate
	b, e := readUpdatePolicyBytes(filepath.Join(root, "automatic-updates", "current.json"))
	if e != nil {
		return p, "", e
	}
	hash := string(b)
	if !hashPattern.MatchString(hash) {
		return p, "", fmt.Errorf("Invalid prepared update reference")
	}
	dir := filepath.Join(root, "automatic-updates", hash)
	b, e = readUpdatePolicyBytes(filepath.Join(dir, "state.json"))
	if e != nil {
		return p, "", e
	}
	if json.Unmarshal(b, &p) != nil || p.Schema != 1 || p.Phase != "prepared" || p.Hash != hash || p.Asset != updateAsset() || p.Size < 1 || p.Size > maxUpdateSize || canonicalVersion(p.Version) == "" {
		return p, "", fmt.Errorf("Invalid prepared update state")
	}
	b, e = readUpdatePolicyBytes(filepath.Join(dir, "manifest.json"))
	if e != nil {
		return p, "", e
	}
	m, e := checkPortableUpdateCompatibility(b, p.Version)
	if e != nil {
		return p, "", e
	}
	var provenance struct{ Channel, SourceCommit string }
	if json.Unmarshal(b, &provenance) != nil || provenance.Channel != "stable" || provenance.SourceCommit != p.SourceCommit {
		return p, "", fmt.Errorf("Prepared update provenance changed")
	}
	a := m.Assets[platformKey()]
	if a.Hash != p.Hash || a.Size != p.Size {
		return p, "", fmt.Errorf("Prepared update metadata disagrees")
	}
	path, st, e := regularBelow(dir, "candidate")
	if e != nil {
		return p, "", e
	}
	if st.Size() != p.Size {
		return p, "", fmt.Errorf("Prepared update size changed")
	}
	if h, e := fileDigest(path); e != nil || h != p.Hash || !isAppBinary(path) {
		return p, "", fmt.Errorf("Prepared update integrity check failed")
	}
	return p, path, nil
}

// Reuse the portable app/data/shell rollback engine, after all interface roles
// have exited. No peer is interrupted and no download is performed here.
func activatePreparedPortableUpdate(ctx context.Context, root string, chat bool) error {
	if !isPortable() || root != appDir() {
		return fmt.Errorf("Portable update destination is invalid")
	}
	if e := verifyPortablePresence(); e != nil {
		return e
	}
	policy, e := readAutomaticUpdatePolicy(root)
	if e != nil {
		return e
	}
	if !policy.Enabled || policy.Apply != "restart" {
		return fmt.Errorf("Automatic update application is disabled")
	}
	p, source, e := readPreparedAutomaticUpdate(root)
	if e != nil {
		return e
	}
	if !newer(p.Version, appVersion) {
		return fmt.Errorf("Prepared update is not newer")
	}
	gate, e := lockStorage(ctx, filepath.Join(portableRoot, "updates", "stage.lock"))
	if e != nil {
		return e
	}
	defer gate.Close()
	if _, e = os.Lstat(filepath.Join(portableRoot, "updates", "active.json")); e == nil {
		return fmt.Errorf("A portable update needs recovery before another update")
	} else if !os.IsNotExist(e) {
		return e
	}
	probe, stopProbe := context.WithTimeout(ctx, 500*time.Millisecond)
	sessions, e := waitUpdateSessions(probe)
	stopProbe()
	if e != nil {
		return e
	}
	defer func() {
		for _, f := range sessions {
			f.Close()
		}
	}()
	id := digest([]byte(portableIdentity + p.Hash + p.Version))[:32]
	dir := portableUpdateDir(id)
	if e = os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	target := portableExecutable(portableRoot)
	old, e := fileDigest(target)
	if e != nil {
		return e
	}
	if e = copyVerified(ctx, source, filepath.Join(dir, "candidate"), func(int64) {}); e != nil {
		return e
	}
	// Verify the destination before handing ownership to the existing helper.
	if h, e := fileDigest(filepath.Join(dir, "candidate")); e != nil || h != p.Hash {
		return fmt.Errorf("Prepared portable copy verification failed")
	}
	helper := filepath.Join(dir, "updater")
	if strings.HasSuffix(target, ".exe") {
		helper += ".exe"
	}
	if e = copyVerified(ctx, target, helper, func(int64) {}); e != nil {
		return e
	}
	token, e := newConversationID()
	if e != nil {
		return e
	}
	s := portableUpdateState{Schema: 1, ID: id, InstallationID: portableIdentity, Version: p.Version, Target: filepath.ToSlash(relativePortableExecutable()), OldHash: old, NewHash: p.Hash, Phase: "prepared", MemorySchema: memorySchema, ConversationSchema: conversationSchema, Chat: chat, TrialToken: token}
	if e = savePortableUpdate(s); e != nil {
		return e
	}
	if e = atomicWrite(filepath.Join(portableRoot, "updates", "active.json"), []byte(id)); e != nil {
		return e
	}
	c := exec.Command(helper, "--portable-apply", id)
	configureUpdateProcess(c)
	if e = c.Start(); e != nil {
		return e
	}
	return c.Process.Release()
}

func handleAutomaticPortableRestart() bool {
	if !isPortable() || skipAutoUpdate() || portableTrialID() != "" {
		return false
	}
	root := appDir()
	p, _, e := readPreparedAutomaticUpdate(root)
	if e != nil || !newer(p.Version, appVersion) {
		return false
	}
	// A running peer defers application. Its generation or transfer is preserved.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if e = activatePreparedPortableUpdate(ctx, root, chatLaunchMode()); e != nil {
		fmt.Fprintln(os.Stderr, e)
		return false
	}
	return true
}

func recordAutomaticActivation(root, hash, phase, detail string) error {
	index := filepath.Join(root, "automatic-updates", "current.json")
	b, e := readUpdatePolicyBytes(index)
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	if string(b) != hash {
		return nil
	}
	dir := filepath.Join(root, "automatic-updates", hash)
	if phase == "rolled-back" {
		raw, _ := json.Marshal(struct {
			Schema int
			Reason string
		}{1, detail})
		if e = atomicWrite(filepath.Join(dir, "blocked.json"), raw); e != nil {
			return e
		}
	}
	// Retain the verified candidate and diagnostics for an explicit recovery.
	return os.Remove(index)
}
