//go:build windows
package main
import("os/exec")
func stopGuardianRuntime(c *exec.Cmd){_ = c.Process.Kill()}
