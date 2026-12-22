//go:build darwin || linux

package main
import("os/exec";"syscall")
type processTree struct{pid int}
func configureOwnedProcess(c *exec.Cmd){c.SysProcAttr=&syscall.SysProcAttr{Setpgid:true}}
func ownProcess(c *exec.Cmd)(*processTree,error){return &processTree{c.Process.Pid},nil}
func(t *processTree)stop(){if t!=nil{_ = syscall.Kill(-t.pid,syscall.SIGTERM);_ = syscall.Kill(-t.pid,syscall.SIGKILL)}}

func(t *processTree)closeAfterExit(){}
