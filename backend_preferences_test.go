package main
import("os";"path/filepath";"testing")
func TestBackendSelectionsRemainIndependent(t *testing.T){t.Setenv("LOCALAPPDATA",t.TempDir());if e:=atomicWrite(filepath.Join(appDir(),"backend.txt"),[]byte("ollama"));e!=nil{t.Fatal(e)};if e:=atomicWrite(filepath.Join(appDir(),"chat-model.txt"),[]byte("old-ollama:latest"));e!=nil{t.Fatal(e)};if preferredBackendModel()!="old-ollama:latest"{t.Fatal("legacy model preference lost")};if e:=storeBackendModel("old-ollama:latest");e!=nil{t.Fatal(e)}
 if e:=atomicWrite(filepath.Join(appDir(),"backend.txt"),[]byte("llama.cpp"));e!=nil{t.Fatal(e)};if preferredBackendModel()!=""{t.Fatal("backend inherited unrelated model assignment")};if e:=storeBackendModel("integrated:latest");e!=nil{t.Fatal(e)}
 if e:=atomicWrite(filepath.Join(appDir(),"backend.txt"),[]byte("ollama"));e!=nil{t.Fatal(e)};if preferredBackendModel()!="old-ollama:latest"{t.Fatal("Ollama assignment replaced")};if _,e:=os.Stat(filepath.Join(appDir(),"backend-models.json.backup"));e!=nil{t.Fatal("preference backup missing")}
}
