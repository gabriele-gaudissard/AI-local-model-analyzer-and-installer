package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

var applicationRole string

// Production inference holds the shared installation mutation lease. Release an
// idle sibling role's model before loading another, without touching host services.
func releasePeerLlama(ctx context.Context) error {
	if applicationRole == "" {
		return nil
	}
	peer := "analyzer"
	if applicationRole == peer {
		peer = "chat"
	}
	raw, e := os.ReadFile(filepath.Join(appDir(), "sessions", peer+".json"))
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	var info instanceInfo
	if len(raw) > 4096 || json.Unmarshal(raw, &info) != nil {
		return fmt.Errorf("Invalid application session")
	}
	if info.NativePID > 0 {
		// The native Analyzer performs installation/analysis only, never llama inference.
		// It shares the Analyzer role lock but has no HTTP runtime-release endpoint.
		return nil
	}
	if len(info.Token) != 64 || !instanceURLPattern.MatchString(info.URL) {
		return fmt.Errorf("Invalid application session")
	}
	q, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(q, "POST", info.URL+"api/runtime/release", nil)
	req.Header.Set("X-LocalAI-Token", info.Token)
	r, e := localClient.Do(req)
	if e != nil {
		return nil
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return fmt.Errorf("Another operation is running.")
	}
	return nil
}
