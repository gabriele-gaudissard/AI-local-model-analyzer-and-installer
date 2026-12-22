package main
import(_ "embed";"path/filepath")
//go:embed licenses/llama.cpp-LICENSE
var llamaLicense []byte
func writeLlamaNotices(root string)error{
 if e:=atomicWrite(filepath.Join(root,"licenses","llama.cpp-LICENSE"),llamaLicense);e!=nil{return e}
 return atomicWrite(filepath.Join(root,"licenses","llama.cpp-SOURCE.txt"),[]byte("Official source: https://github.com/ggml-org/llama.cpp\nPinned runtime: "+llamaVersion+"\nArchive integrity: GitHub published SHA-256 asset digest. Publisher signature not verified.\nCPU runtime on Windows/Linux. No GPU validation.\n"))
}
