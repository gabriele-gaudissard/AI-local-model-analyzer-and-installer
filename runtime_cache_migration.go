package main

import (
	"context"
	"os"
	"path/filepath"
)

func copyVerifiedRuntimeCache(ctx context.Context, target string) error {
	seen := map[string]bool{}
	for _, mode := range []string{"cpu", desiredAcceleration()} {
		asset, e := llamaDistributionMode(mode)
		if e != nil || seen[asset.Name] {
			continue
		}
		seen[asset.Name] = true
		source := filepath.Join(appDir(), "cache", asset.Name)
		if hash, e := fullDigest(ctx, source); e == nil && hash == asset.Hash {
			destination := filepath.Join(target, "cache", asset.Name)
			if old, e := fullDigest(ctx, destination); e == nil && old == asset.Hash {
				continue
			}
			if _, e := os.Stat(destination); e == nil {
				continue
			}
			if e = copyVerified(ctx, source, destination, func(int64) {}); e != nil {
				return e
			}
		}
	}
	return nil
}
