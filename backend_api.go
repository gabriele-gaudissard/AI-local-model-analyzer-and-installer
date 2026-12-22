package main
import("fmt";"net/http";"os";"path/filepath")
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
  stopLlama();stopPortableRuntime()
  if e:=atomicWrite(filepath.Join(appDir(),"backend.txt"),[]byte(a.Name));e!=nil{problem(w,e);return}
 }
 if a.Action=="acceleration"{_,done,ok:=s.acquire();if !ok{problem(w,fmt.Errorf("Another operation is running."));return};defer done();if !contains([]string{"auto","cpu","vulkan","metal"},a.Acceleration){problem(w,fmt.Errorf("Unsupported acceleration preference"));return};stopLlama();if e:=atomicWrite(filepath.Join(appDir(),"acceleration.txt"),[]byte(a.Acceleration));e!=nil{problem(w,e);return}}
 if a.Action=="prepare"{
  ctx,done,ok:=s.acquire();if !ok{problem(w,fmt.Errorf("Another operation is running."));return};defer done()
  send:=stream(w);p,e:=provisionLlama(ctx,func(n,total int64){send(map[string]any{"status":"Downloading integrated runtime","percent":pct(n,total),"detail":bytesText(n)+" / "+bytesText(total)})})
  if e!=nil{send(map[string]any{"error":e.Error()});return};send(map[string]any{"done":true,"path":p});return
 }
 jsonOut(w,map[string]any{"Name":backendName(),"Version":llamaVersion,"CPU":true,"GPUVerified":false,"Acceleration":accelerationPreference(),"RuntimeStatus":integratedStatus()})
 })
}

func initializeBackendUnlessTrial()error{if portableTrialID()!=""{return nil};return initializeBackend()}
