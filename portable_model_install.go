package main
import("bufio";"context";"encoding/json";"fmt";"os";"os/exec";"path/filepath";"strings";"sync")
type portableModelRequest struct{Candidate Candidate;Config Config}
var portableInstalling bool
func installPortableSelected(ctx context.Context,root string,q portableModelRequest,report func(map[string]any))error{
 request:=filepath.Join(root,"temp","selected-model.json");raw,_:=json.Marshal(q);if e:=atomicWrite(request,raw);e!=nil{return e};defer os.Remove(request)
 cmd:=exec.Command(portableExecutable(root),"--portable-install-model",request);configureOwnedProcess(cmd);stdout,e:=cmd.StdoutPipe();if e!=nil{return e};logs:=&llamaLogCapture{};cmd.Stderr=logs
 tree,e:=startGuardedRuntime(cmd);if e!=nil{return e};var stopOnce sync.Once;stop:=func(){stopOnce.Do(tree.stop)};defer stop();finished:=make(chan struct{});defer close(finished);go func(){select{case <-ctx.Done():stop();case <-finished:}}()
 // All model bytes are downloaded by the portable child directly into its root.
 scan:=bufio.NewScanner(stdout);scan.Buffer(make([]byte,4096),1<<20);complete:=false;var failure error
 for scan.Scan(){var v map[string]any;if json.Unmarshal(scan.Bytes(),&v)!=nil{continue};if v["done"]==true{complete=true;delete(v,"done")};report(v);if message,ok:=v["error"].(string);ok{failure=fmt.Errorf("%s",message)}}
 e=cmd.Wait();if failure!=nil{return failure};if e!=nil{return e};if e=scan.Err();e!=nil{return e};if !complete{return fmt.Errorf("Portable model installation did not complete")};return nil
}
func handlePortableModelInstall()bool{
 if len(os.Args)!=3||os.Args[1]!="--portable-install-model"{return false}
 send:=func(v any){_ = json.NewEncoder(os.Stdout).Encode(v)}
 run:=func()error{
  exe,e:=os.Executable();if e!=nil{return e};root:=filepath.Clean(filepath.Join(filepath.Dir(exe),"..",".."));raw,e:=os.ReadFile(filepath.Join(root,"installation.json"));if e!=nil{return e};var identity installIdentity
  if len(raw)>8192||json.Unmarshal(raw,&identity)!=nil||identity.Schema!=1||identity.State!="incomplete"||identity.Platform!=platformKey()||!conversationID.MatchString(identity.ID){return fmt.Errorf("Invalid portable installation")}
  request:=filepath.Join(root,"temp","selected-model.json");if filepath.Clean(os.Args[2])!=request{return fmt.Errorf("Invalid portable model request")};raw,e=os.ReadFile(request);if e!=nil{return e};var q portableModelRequest;if len(raw)>65536||json.Unmarshal(raw,&q)!=nil||!q.Candidate.Verified||q.Config.Model!=q.Candidate.Tag(){return fmt.Errorf("Invalid portable model request")}
  portableRoot=root;portableIdentity=identity.ID;portableInstalling=true;ctx:=context.Background();loadLanguage()
  if identity.Backend=="llama.cpp"{if _,e=findLlamaModel(q.Config.Model);e==nil{if e=saveConfig(q.Config);e!=nil{return e}}else if e=installLlamaCandidate(ctx,q.Candidate,q.Config,send);e!=nil{return e}}else{
   if e=recheckCandidate(ctx,q.Candidate);e!=nil{return e};if e=startOwnedRuntime(ctx);e!=nil{return e};defer stopOwnedRuntime();modelName=q.Config.Model
   if !installed(ctx){if e=pullResilient(ctx,func(p PullEvent){send(map[string]any{"status":p.Status,"percent":pct(p.Completed,p.Total),"detail":bytesText(p.Completed)+" / "+bytesText(p.Total)})});e!=nil{return e}};if !installed(ctx){return fmt.Errorf("Model not confirmed by Ollama.")};if e=saveConfig(inspectInstalled(ctx,q.Config));e!=nil{return e}
  };send(map[string]any{"done":true,"status":"Portable model installed"});return nil
 }
 if e:=run();e!=nil{send(map[string]any{"error":e.Error()})};return true
}
func writePortableLaunchers(root string)error{
 for _,role:=range []string{"Analyzer","Chat"}{flag:="--advisor";if role=="Chat"{flag="--chat"};name:=role+".sh";body:="#!/bin/sh\ncd -- \"$(dirname -- \"$0\")\" || exit 1\nexec \"./launchers/"+platformKey()+"/LocalAI-Portable\" "+flag+"\n"
 if strings.HasPrefix(platformKey(),"windows-"){name=role+".cmd";body="@echo off\r\n\"%~dp0launchers\\"+platformKey()+"\\LocalAI-Portable.exe\" "+flag+"\r\n"}else if strings.HasPrefix(platformKey(),"darwin-"){name=role+".command"}
 if e:=atomicWrite(filepath.Join(root,name),[]byte(body));e!=nil{return e};if e:=os.Chmod(filepath.Join(root,name),0700);e!=nil{return e}}
 return nil
}
