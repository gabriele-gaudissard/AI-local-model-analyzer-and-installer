//go:build !windows

package main

import "context"

func ensureLlamaDependencies(context.Context, string, string, func(int64, int64)) error { return nil }
