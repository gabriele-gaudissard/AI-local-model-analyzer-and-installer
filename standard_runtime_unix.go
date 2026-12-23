//go:build darwin || linux

package main
import("os";"os/exec")
func standardOllamaExecutable()string{
 if p,e:=exec.LookPath("ollama");e==nil{return p}
 for _,p:=range []string{"/usr/local/bin/ollama","/usr/bin/ollama","/opt/homebrew/bin/ollama","/Applications/Ollama.app/Contents/Resources/ollama"}{if st,e:=os.Stat(p);e==nil&&!st.IsDir(){return p}};return ""
}
