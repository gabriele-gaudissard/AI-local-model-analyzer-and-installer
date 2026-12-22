package main
import("bytes";"embed";"io/fs";"os";"path/filepath")
//go:embed licenses
var bundledLicenses embed.FS
func writeLlamaNotices(root string)error{
 e:=fs.WalkDir(bundledLicenses,"licenses",func(path string,d fs.DirEntry,e error)error{if e!=nil{return e};if d.IsDir(){return nil};raw,e:=bundledLicenses.ReadFile(path);if e!=nil{return e};dest:=filepath.Join(root,filepath.FromSlash(path));if current,e:=os.ReadFile(dest);e==nil&&bytes.Equal(current,raw){return nil};return atomicWrite(dest,raw)});if e!=nil{return e}
 text:=[]byte("Official source: https://github.com/ggml-org/llama.cpp\nPinned runtime: "+llamaRuntimeVersion()+"\nArchive integrity: GitHub published SHA-256 asset digest. Publisher signature not verified by the application.\nCPU and optional Vulkan/Metal variants. Actual GPU use is measured from runtime offload logs.\n")
 path:=filepath.Join(root,"licenses","llama.cpp-SOURCE.txt");if current,e:=os.ReadFile(path);e==nil&&bytes.Equal(current,text){return nil};return atomicWrite(path,text)
}
