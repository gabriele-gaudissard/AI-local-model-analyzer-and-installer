//go:build darwin || linux
package main
import "os/exec"
func startInstalledChat()error{c:=exec.Command(chatExecutable(),"--chat");if e:=c.Start();e!=nil{return e};return c.Process.Release()}
