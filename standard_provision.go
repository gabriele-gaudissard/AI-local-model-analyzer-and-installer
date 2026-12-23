package main
import("context";"os";"path/filepath";"runtime")
func runtimeExecutableAt(root string)string{dir:=filepath.Join(root,"runtime","ollama",platformKey());if runtime.GOOS=="windows"{return filepath.Join(dir,"ollama.exe")};if runtime.GOOS=="linux"{return filepath.Join(dir,"bin","ollama")};return filepath.Join(dir,"ollama")}
func standardRuntimeExecutable()string{if bootstrapRoot==""{if p:=standardOllamaExecutable();p!=""{return p}};p:=runtimeExecutableAt(appDir());if st,e:=os.Stat(p);e==nil&&st.Mode().IsRegular(){return p};return ""}
func prepareStandardRuntime(ctx context.Context,report func(map[string]any))error{
 if engineURL()==baseURL&&ready(){return nil};if standardRuntimeExecutable()==""{p,e:=runtimeArchive();if e!=nil{return e};if e=installRuntime(ctx,appDir(),p,report);e!=nil{return e}};return startStandardRuntime(ctx)
}
