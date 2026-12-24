package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"
)

var errUpdatePrepared = errors.New("Update prepared. Close both applications and restart to install it.")

// Manual and automatic Standard updates use the same verified candidate and
// paired app/data transaction. Explicit manual consent does not enable automatic
// checks or downloads in the user's saved policy.
func stageCoordinatedStandardUpdate(ctx context.Context, u *updateInfo, chat bool) error {
	if _, e := standardUpdateTargets(); e != nil {
		return e
	}
	ready, e := prepareVerifiedUpdate(ctx, appDir(), u, true)
	if e != nil {
		return e
	}
	q, stop := context.WithTimeout(ctx, 500*time.Millisecond)
	gate, e := lockStorage(q, filepath.Join(appDir(), "automatic-update-activation.lock"))
	stop()
	if e != nil {
		return errUpdatePrepared
	}
	defer gate.Close()
	if _, e = os.Lstat(standardUpdateActive()); e == nil {
		return errUpdatePrepared
	} else if !os.IsNotExist(e) {
		return e
	}
	other := "chat"
	if chat {
		other = "analyzer"
	}
	q, stop = context.WithTimeout(ctx, 500*time.Millisecond)
	peer, e := lockStorage(q, filepath.Join(appDir(), "sessions", other+".lock"))
	stop()
	if e != nil {
		return errUpdatePrepared
	}
	defer peer.Close()
	// This caller still holds its own session/mutation locks. The helper waits
	// until the controlled exit completes; a live peer is never stopped here.
	return launchStandardActivation(ctx, ready, chat)
}
