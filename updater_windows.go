package main
import("os/exec";"syscall")
// Suppress a console without hiding a user-facing native GUI after relaunch.
func configureUpdateProcess(c *exec.Cmd){c.SysProcAttr=&syscall.SysProcAttr{CreationFlags:0x08000000}}
