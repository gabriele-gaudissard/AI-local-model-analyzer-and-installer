//go:build darwin || linux

package main
import("fmt";"runtime")
func pickPortableDirectory()(string,error){if runtime.GOOS=="darwin"{return runCommand("osascript","-e","POSIX path of (choose folder)"),nil};if p:=runCommand("zenity","--file-selection","--directory");p!=""{return p,nil};return "",fmt.Errorf("Select an absolute portable directory")}
