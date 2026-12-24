package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// A prepared download is not an installed update. Activation and paired health
// verification are deliberately separate from this installation-wide stage.
type preparedAutomaticUpdate struct {
	Schema                                    int
	Version, Asset, Hash, SourceCommit, Phase string
	Size                                      int64
	Manual                                    bool
}

func prepareAutomaticUpdate(ctx context.Context, root string, u *updateInfo) (preparedAutomaticUpdate, error) {
	return prepareVerifiedUpdate(ctx, root, u, false)
}

func prepareVerifiedUpdate(ctx context.Context, root string, u *updateInfo, manual bool) (preparedAutomaticUpdate, error) {
	var ready preparedAutomaticUpdate
	policy, e := readAutomaticUpdatePolicy(root)
	if e != nil {
		return ready, e
	}
	if !manual && (!policy.Enabled || !policy.Download) {
		return ready, fmt.Errorf("Automatic update downloads are disabled")
	}
	st, e := os.Lstat(root)
	if e != nil {
		return ready, e
	}
	if !st.IsDir() {
		return ready, fmt.Errorf("Update storage is unavailable")
	}
	if isPortable() {
		if e = verifyPortablePresence(); e != nil {
			return ready, e
		}
	}
	if u == nil || canonicalVersion(u.Tag) != canonicalVersion(u.Version) || !newer(u.Version, appVersion) || u.Asset != updateAsset() || u.Size < 1 || u.Size > maxUpdateSize || !hashPattern.MatchString(u.Hash) {
		return ready, fmt.Errorf("Invalid automatic update metadata")
	}
	gate, e := lockStorage(ctx, filepath.Join(root, "automatic-update.lock"))
	if e != nil {
		return ready, e
	}
	defer gate.Close()
	free, _, e := portableDisk(root)
	if e != nil {
		return ready, e
	}
	if free < uint64(u.Size)+64<<20 {
		return ready, fmt.Errorf("Insufficient storage for update preparation")
	}
	raw, e := updateRead(ctx, updateURL(u.Tag, "UPDATE-MANIFEST.json"), 1<<20)
	if e != nil {
		return ready, e
	}
	m, e := checkPortableUpdateCompatibility(raw, u.Version)
	if e != nil {
		return ready, e
	}
	if m.UpdateProtocol != 1 || m.MemoryDeletionSchema != 2 {
		return ready, fmt.Errorf("Update application protocol or deletion controls are incompatible")
	}
	var provenance struct{ Channel, SourceCommit string }
	if json.Unmarshal(raw, &provenance) != nil || provenance.Channel != "stable" || len(provenance.SourceCommit) != 40 {
		return ready, fmt.Errorf("Update is not an approved stable artifact")
	}
	for _, c := range provenance.SourceCommit {
		if !((c >= 'a' && c <= 'f') || (c >= '0' && c <= '9')) {
			return ready, fmt.Errorf("Invalid update source commit")
		}
	}
	asset := m.Assets[platformKey()]
	if asset.Hash != u.Hash || asset.Size != u.Size {
		return ready, fmt.Errorf("Update manifest and release checksums disagree")
	}
	dir := filepath.Join(automaticUpdatePlatformDir(root), u.Hash)
	if _, e = os.Lstat(filepath.Join(dir, "blocked.json")); e == nil && !manual {
		return ready, fmt.Errorf("This update previously failed startup verification; manual recovery is required")
	} else if e != nil && !os.IsNotExist(e) {
		return ready, e
	}
	if e = os.MkdirAll(dir, 0700); e != nil {
		return ready, e
	}
	path := filepath.Join(dir, "candidate")
	if e = downloadVerified(ctx, updateURL(u.Tag, u.Asset), path, u.Hash, u.Size, func(int64, int64) {}); e != nil {
		return ready, e
	}
	if !isAppBinary(path) {
		return ready, fmt.Errorf("Prepared update is not the expected application")
	}
	if e = os.Chmod(path, 0700); e != nil {
		return ready, e
	}
	ready = preparedAutomaticUpdate{1, canonicalVersion(u.Version), u.Asset, u.Hash, provenance.SourceCommit, "prepared", u.Size, manual}
	raw, e = json.Marshal(ready)
	if e != nil {
		return preparedAutomaticUpdate{}, e
	}
	if e = atomicWrite(filepath.Join(dir, "state.json"), raw); e != nil {
		return preparedAutomaticUpdate{}, e
	}
	if e = atomicWrite(filepath.Join(dir, "manifest.json"), manifestForPreparedUpdate(m, provenance.Channel, provenance.SourceCommit)); e != nil {
		return preparedAutomaticUpdate{}, e
	}
	if manual {
		blocked := filepath.Join(dir, "blocked.json")
		if b, e := readUpdatePolicyBytes(blocked); e == nil {
			if e = atomicWrite(blocked+".previous", b); e != nil {
				return ready, e
			}
			if e = os.Remove(blocked); e != nil {
				return ready, e
			}
		} else if !os.IsNotExist(e) {
			return ready, e
		}
	}
	if e = atomicWrite(automaticUpdateIndexPath(root), []byte(u.Hash)); e != nil {
		return preparedAutomaticUpdate{}, e
	}
	return ready, nil
}

func manifestForPreparedUpdate(m portableUpdateManifest, channel, source string) []byte {
	// Retain the checked metadata for an offline restart; no network fallback is
	// needed to activate a completely prepared portable update.
	raw, _ := json.Marshal(struct {
		portableUpdateManifest
		Channel, SourceCommit string
	}{m, channel, source})
	return raw
}
