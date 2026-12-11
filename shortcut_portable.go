//go:build darwin || linux

package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Copy the executable to a stable per-user location. Use an atomic rename
// so an interrupted update cannot leave a partial executable.
func installChatShortcut() (string, error) {
	src,err:=os.Executable();if err!=nil{return "",err}
	dir:=appDir()
	if err=os.MkdirAll(dir,0700);err!=nil{return "",err}
	target:=filepath.Join(dir,"LocalAI-Chat")
	if filepath.Clean(src)!=filepath.Clean(target){
		in,e:=os.Open(src);if e!=nil{return "",e};defer in.Close()
		f,e:=os.CreateTemp(dir,".localai-*");if e!=nil{return "",e}
		defer os.Remove(f.Name())
		_,e=io.Copy(f,in)
		if e==nil{e=f.Chmod(0700)}
		if e==nil{e=f.Sync()}
		ce:=f.Close();if e==nil{e=ce};if e!=nil{return "",e}
		if e=os.Rename(f.Name(),target);e!=nil{return "",e}
	}
	home,e:=os.UserHomeDir();if e!=nil{return "",e}
	desktop:=filepath.Join(home,"Desktop")
	if runtime.GOOS=="darwin" {
		if e=os.MkdirAll(desktop,0700);e!=nil{return "",e}
		link:=filepath.Join(desktop,"Local AI Chat.command")
		script:="#!/bin/sh\nexec "+shellQuote(target)+" --chat\n"
		if e=os.WriteFile(link,[]byte(script),0700);e!=nil{return "",e}
		if e=os.Chmod(link,0700);e!=nil{return "",e}
		return link,nil
	}
	// Desktop Entry specification: quote arguments, escape reserved characters
	// and double percent signs to prevent field-code interpretation.
	escaped:=strings.NewReplacer("\\","\\\\\\\\","\"","\\\\\"","`","\\\\`","$","\\\\$","%","%%").Replace(target)
	if strings.ContainsAny(target,"\r\n"){return "",fmt.Errorf("Unsupported shortcut path")}
	entry:="[Desktop Entry]\nType=Application\nName=Local AI Chat\nComment=Open your local model chat\nExec=\""+escaped+"\" --chat\nIcon=utilities-terminal\nTerminal=false\nCategories=Utility;\n"
	dataHome:=os.Getenv("XDG_DATA_HOME");if !filepath.IsAbs(dataHome){dataHome=filepath.Join(home,".local","share")}
	applications:=filepath.Join(dataHome,"applications")
	if e=os.MkdirAll(applications,0700);e!=nil{return "",e}
	link:=filepath.Join(applications,"localai-chat.desktop")
	if e=os.WriteFile(link,[]byte(entry),0755);e!=nil{return "",e}
	if p:=runCommand("xdg-user-dir","DESKTOP");filepath.IsAbs(p){desktop=p}
	// Never write a shortcut directly into the home directory if Desktop
	// has been disabled. The application-menu entry remains available.
	if desktop!=home {if st,e:=os.Stat(desktop);e==nil&&st.IsDir(){
		dest:=filepath.Join(desktop,"Local AI Chat.desktop")
		if e=os.WriteFile(dest,[]byte(entry),0755);e==nil{_ = os.Chmod(dest,0755);return dest,nil}
	}}
	return link,nil
}
func shellQuote(s string) string {return "'"+strings.ReplaceAll(s,"'","'\"'\"'")+"'"}
