package main
import("fmt";"context";"time";"net/http";"os";"path/filepath")
func initializeBackend()error{
 if _,e:=os.Stat(filepath.Join(appDir(),"backend.txt"));e==nil{return nil}
 if _,e:=os.Stat(configPath());e==nil{return nil}
 if _,e:=llamaDistribution();e!=nil{return nil}
 return atomicWrite(filepath.Join(appDir(),"backend.txt"),[]byte("llama.cpp"))
}
func registerBackend(mux *http.ServeMux,s *session){
 mux.HandleFunc("/api/backend",func(w http.ResponseWriter,r *http.Request){
 var a struct{Action,Name,Acceleration string};if e:=decode(w,r,&a);e!=nil{problem(w,e);return}
 if a.Action=="select"{
  if a.Name!="ollama"&&a.Name!="llama.cpp"{problem(w,fmt.Errorf("Unsupported backend"));return}
  _,done,ok:=s.acquire();if !ok{problem(w,fmt.Errorf("Another operation is running."));return};defer done()
  s.Lock();oldModel:=s.cfg.Model;s.Unlock();if e:=storeBackendModel(oldModel);e!=nil{problem(w,e);return};stopLlama();stopPortableRuntime()
  if e:=atomicWrite(filepath.Join(appDir(),"backend.txt"),[]byte(a.Name));e!=nil{problem(w,e);return};s.Lock();s.hasConfig=false;s.Unlock()
 }
 if a.Action=="acceleration"{resetAccelerationAttempts();_,done,ok:=s.acquire();if !ok{problem(w,fmt.Errorf("Another operation is running."));return};defer done();if !contains([]string{"auto","cpu","vulkan","metal"},a.Acceleration){problem(w,fmt.Errorf("Unsupported acceleration preference"));return};stopLlama();if e:=atomicWrite(filepath.Join(appDir(),"acceleration.txt"),[]byte(a.Acceleration));e!=nil{problem(w,e);return}}
 if a.Action=="repair"{resetAccelerationAttempts();
  ctx,done,ok:=s.acquire();if !ok{problem(w,fmt.Errorf("Another operation is running."));return};defer done();send:=stream(w)
  if e:=releasePeerLlama(ctx);e!=nil{send(map[string]any{"error":e.Error()});return};stopLlama()
  if backendName()=="llama.cpp"{dir:=filepath.Join(appDir(),"runtime","llama.cpp",platformKey(),llamaRuntimeVersion()+"-"+desiredAcceleration());if e:=os.Remove(filepath.Join(dir,"verified.json"));e!=nil&&!os.IsNotExist(e){send(map[string]any{"error":e.Error()});return};if _,e:=provisionLatestLlama(ctx,func(n,total int64){send(map[string]any{"status":"Downloading integrated runtime","percent":pct(n,total),"detail":bytesText(n)+" / "+bytesText(total)})});e!=nil{send(map[string]any{"error":e.Error()});return}}else{
   if !isPortable()&&standardOllamaExecutable()!=""{send(map[string]any{"error":"External Ollama installations must be managed separately"});return};if e:=portablePeerRequest(applicationRole=="chat","quit");e!=nil{send(map[string]any{"error":e.Error()});return};stopPortableRuntime();q,cancel:=context.WithTimeout(ctx,10*time.Second);lock,e:=lockStorage(q,filepath.Join(managedRuntimeRoot(),"runtime","engine.lock"));cancel();if e!=nil{send(map[string]any{"error":e.Error()});return};defer lock.Close();p,e:=runtimeArchive();if e!=nil{send(map[string]any{"error":e.Error()});return};if e=installRuntime(ctx,managedRuntimeRoot(),p,func(v map[string]any){send(v)});e!=nil{send(map[string]any{"error":e.Error()});return}
  };send(map[string]any{"done":true,"status":"Runtime verified and repaired"});return
 }
 if a.Action=="prepare"{resetAccelerationAttempts();
  ctx,done,ok:=s.acquire();if !ok{problem(w,fmt.Errorf("Another operation is running."));return};defer done()
  send:=stream(w);if backendName()=="ollama"{var e error;if isPortable(){if _,x:=os.Stat(bundledOllama());x==nil{e=runtimeBinaryCompatible(bundledOllama())}else{p,x:=runtimeArchive();e=x;if e==nil{e=installRuntime(ctx,portableRoot,p,func(v map[string]any){send(v)})}}}else{e=prepareStandardRuntime(ctx,func(v map[string]any){send(v)})};if e!=nil{send(map[string]any{"error":e.Error()});return};send(map[string]any{"done":true,"status":"Ready"});return};p,e:=provisionLatestLlama(ctx,func(n,total int64){send(map[string]any{"status":"Downloading integrated runtime","percent":pct(n,total),"detail":bytesText(n)+" / "+bytesText(total)})})
  if e!=nil{send(map[string]any{"error":e.Error()});return};send(map[string]any{"done":true,"path":p});return
 }
 jsonOut(w,map[string]any{"Name":backendName(),"Version":llamaRuntimeVersion(),"CPU":true,"GPUVerified":integratedStatus().OffloadedLayers>0,"Acceleration":accelerationPreference(),"RuntimeStatus":integratedStatus(),"Endpoint":map[bool]string{true:"Application-managed authenticated loopback API",false:engineURL()+"/v1"}[backendName()=="llama.cpp"]})
 })
}

func initializeBackendUnlessTrial()error{if portableTrialID()!=""||standardTrialHash()!=""{return nil};return initializeBackend()}
