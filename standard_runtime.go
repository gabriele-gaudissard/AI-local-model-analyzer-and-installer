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
 if !isPortable(){overrides:=map[string]string{"OLLAMA_HOST":addr,"OLLAMA_NO_CLOUD":"1"};if p:=os.Getenv("OLLAMA_MODELS");p!=""{overrides["OLLAMA_MODELS"]=p};return childEnv(overrides)}
 root:=managedRuntimeRoot();home:=filepath.Join(root,"runtime-home");temp:=filepath.Join(root,"temp");cache:=filepath.Join(root,"cache")
 return childEnv(map[string]string{"OLLAMA_HOST":addr,"OLLAMA_MODELS":portableModels(),"OLLAMA_NO_CLOUD":"1","HOME":home,"USERPROFILE":home,"LOCALAPPDATA":home,"APPDATA":home,"XDG_CACHE_HOME":cache,"XDG_CONFIG_HOME":home,"XDG_DATA_HOME":home,"TEMP":temp,"TMP":temp,"TMPDIR":temp})
}
