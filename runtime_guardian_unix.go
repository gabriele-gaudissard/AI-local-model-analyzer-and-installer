//go:build darwin || linux
package main
import("os";"os/exec";"syscall")
func stopGuardianRuntime(c *exec.Cmd){
 // The parent created this guardian's own process group. Never signal a group
 // inherited from a shell or another application.
 if group,e:=syscall.Getpgid(0);e==nil&&group==os.Getpid(){_ = syscall.Kill(-group,syscall.SIGKILL)}
 _ = c.Process.Kill()
}
