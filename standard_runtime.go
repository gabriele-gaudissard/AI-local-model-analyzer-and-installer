package main
import("context";"os";"path/filepath")
func managedRuntimeRoot()string{if isPortable(){return portableRoot};return appDir()}
func startStandardRuntime(ctx context.Context)error{
 // A responding fixed-port service is external. It is never registered as ours.
 if engineURL()==baseURL&&ready(){return nil}
 return startPortableRuntime(ctx)
}
func ownRuntimeExecutable()string{if isPortable(){return bundledOllama()};return standardRuntimeExecutable()}
func ownedRuntimeEnv(addr string)[]string{
 if isolatedStorageRoot()==""{overrides:=map[string]string{"OLLAMA_HOST":addr,"OLLAMA_NO_CLOUD":"1","OLLAMA_NOHISTORY":"1","OLLAMA_DEBUG_LOG_REQUESTS":"0","OLLAMA_KV_CACHE_DISK_SIZE":"0"};if p:=os.Getenv("OLLAMA_MODELS");p!=""{overrides["OLLAMA_MODELS"]=p};return childEnv(overrides)}
 root:=managedRuntimeRoot();home:=filepath.Join(root,"runtime-home");temp:=filepath.Join(root,"temp");cache:=filepath.Join(root,"cache")
 models:=portableModels();if bootstrapRoot!=""{models=filepath.Join(root,"models")};return childEnv(map[string]string{"OLLAMA_HOST":addr,"OLLAMA_MODELS":models,"OLLAMA_NO_CLOUD":"1","OLLAMA_NOHISTORY":"1","OLLAMA_DEBUG_LOG_REQUESTS":"0","OLLAMA_KV_CACHE_DISK_SIZE":"0","HOME":home,"USERPROFILE":home,"LOCALAPPDATA":home,"APPDATA":home,"XDG_CACHE_HOME":cache,"XDG_CONFIG_HOME":home,"XDG_DATA_HOME":home,"XDG_STATE_HOME":home,"CUDA_CACHE_PATH":filepath.Join(cache,"cuda"),"MESA_SHADER_CACHE_DIR":filepath.Join(cache,"mesa"),"OLLAMA_KV_CACHE_DIR":filepath.Join(cache,"ollama"),"TEMP":temp,"TMP":temp,"TMPDIR":temp})
}
