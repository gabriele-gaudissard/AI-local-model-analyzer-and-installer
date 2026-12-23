package main
import("os";"path/filepath";"strings")
var bootstrapRoot string
func detectBootstrap(){
 exe,e:=os.Executable();if e!=nil{return}
 if strings.Contains(strings.ToLower(filepath.Base(exe)),"portable-bootstrap"){
  bootstrapRoot=filepath.Join(filepath.Dir(exe),"bootstrap-data")
  if !contains(os.Args,"--web-advisor"){os.Args=append(os.Args,"--web-advisor")}
  if !contains(os.Args,"--portable-setup"){os.Args=append(os.Args,"--portable-setup")}
 }
}
