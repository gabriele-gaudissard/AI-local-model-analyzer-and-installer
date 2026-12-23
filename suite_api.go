package main

import(
 "context"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "os"
 "path/filepath"
 "regexp"
 "runtime"
 "sort"
 "strings"
 "time"
)
var importName=regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,80}(?::[a-zA-Z0-9][a-zA-Z0-9_.-]{0,40})?$`)
type cancelReader struct{ctx context.Context;r io.Reader}
func(c cancelReader)Read(b []byte)(int,error){if e:=c.ctx.Err();e!=nil{return 0,e};return c.r.Read(b)}
func importGGUF(ctx context.Context,path,name string,report func(string))error{
 if backendName()=="llama.cpp"{return importLlama(ctx,path,name,report)}
 if !filepath.IsAbs(path)||!strings.EqualFold(filepath.Ext(path),".gguf")||!importName.MatchString(name){return fmt.Errorf("Invalid GGUF path or model name.")}
 if !strings.Contains(name,":"){name+=":latest"}
 if engineHas(ctx,name){return fmt.Errorf("Model already installed")}
 f,e:=os.Open(path);if e!=nil{return e};defer f.Close()
 st,e:=f.Stat();if e!=nil||!st.Mode().IsRegular()||st.Size()<32{return fmt.Errorf("Invalid GGUF file.")}
 var magic [4]byte;if _,e=io.ReadFull(f,magic[:]);e!=nil||string(magic[:])!="GGUF"{return fmt.Errorf("Invalid GGUF file.")}
 if _,e=f.Seek(0,0);e!=nil{return e}
 report("Verifying model")
 h:=sha256.New();if _,e=io.Copy(h,cancelReader{ctx,f});e!=nil{return e}
 digest:="sha256:"+hex.EncodeToString(h.Sum(nil))
 if _,e=f.Seek(0,0);e!=nil{return e}
 report("Importing GGUF...")
 if e:=checkPortableLease(ctx);e!=nil{return e};req,e:=http.NewRequestWithContext(ctx,"POST",engineURL()+"/api/blobs/"+digest,f);if e!=nil{return e};req.ContentLength=st.Size();req.Header.Set("Content-Type","application/octet-stream")
 r,e:=localClient.Do(req);if e!=nil{return e}
 r.Body.Close();if r.StatusCode>=300{return fmt.Errorf("Ollama HTTP %d: blob upload",r.StatusCode)}
 if engineHas(ctx,name){return fmt.Errorf("Model already installed")}
 r,e=api(ctx,"POST","/api/create",map[string]any{"model":name,"files":map[string]string{"model.gguf":digest},"stream":true});if e!=nil{return e};defer r.Body.Close()
 dec:=json.NewDecoder(r.Body)
 for{var v PullEvent;if e=dec.Decode(&v);e!=nil{return e};if v.Error!=""{return fmt.Errorf("%s",v.Error)};report(v.Status);if v.Status=="success"{return nil}}
}
func registerSuite(mux *http.ServeMux,s *session,chatOnly bool){
 // All routes are protected by the loopback token in webMain.
 mux.HandleFunc("/api/open-advisor",func(w http.ResponseWriter,r *http.Request){
  if !chatOnly{problem(w,fmt.Errorf("Model advisor"));return}
  if e:=startAnalyzer();e!=nil{problem(w,e);return};jsonOut(w,map[string]bool{"ok":true})
 })
 mux.HandleFunc("/api/search",func(w http.ResponseWriter,r *http.Request){
  if chatOnly{problem(w,fmt.Errorf("Model advisor"));return}
  var a struct{analysisInput;Query string}
  if e:=decode(w,r,&a);e!=nil||!validInput(a.analysisInput)||len(a.Query)<1||len(a.Query)>120{problem(w,fmt.Errorf("Check hardware values and model preferences."));return}
  ctx,done,ok:=s.acquire();if !ok{problem(w,fmt.Errorf("Another operation is running."));return};defer done()
  s.Lock();s.candidates=nil;s.Unlock()
  q,cancel:=context.WithTimeout(ctx,90*time.Second);defer cancel()
  send:=stream(w);send(map[string]any{"status":"Checking model catalog…"})
  term:=strings.TrimSpace(a.Query);exact:=repoPattern.MatchString(term)&&!strings.Contains(term,"..")
  search:=term;if exact{_,search,_=strings.Cut(term,"/")}
  found:=[]Model{};seen:=map[string]bool{}
  add:=func(m Model){k:=strings.ToLower(m.Repo);if !seen[k]&&len(found)<30{seen[k]=true;found=append(found,m)}}
  for _,m:=range modelCatalog(a.Kind){if (exact&&strings.EqualFold(m.Repo,term))||(!exact&&strings.Contains(strings.ToLower(m.Repo+" "+m.Name),strings.ToLower(term))){add(m)}}
  if rows,e:=queryHub(q,hubQuery{"search",search,"downloads"});e==nil{for _,row:=range rows{if m,yes:=hubCandidate(row,a.Kind);yes&&(!exact||strings.EqualFold(m.Repo,term)){add(m)}}}
  type result struct{m Model;sizes map[string]float64}
  ch:=make(chan result,len(found));sem:=make(chan struct{},8)
  for _,m:=range found{go func(m Model){sem<-struct{}{};sizes,_:=cachedSizes(q,m.Repo);<-sem;ch<-result{m,sizes}}(m)}
  cs:=[]Candidate{};n:=0
  for i:=range found{v:=<-ch;if len(v.sizes)>0{n++;for _,quant:=range quants{if size,yes:=v.sizes[quant.Name];yes{if c,ok:=fit(a.Hardware,v.m,quant,size,a.Use,a.Priority);ok{c.Verified=true;cs=append(cs,c)}}}};send(map[string]any{"status":fmt.Sprintf("Checking model metadata: %d / %d",i+1,len(found))})}
  sort.SliceStable(cs,func(i,j int)bool{return cs[i].Score>cs[j].Score})
  s.Lock();s.candidates=cs;s.priority=a.Priority;s.use=a.Use;s.hardware=a.Hardware;s.Unlock()
  send(map[string]any{"candidates":cs,"status":fmt.Sprintf("Verified %d/%d repositories; %d candidates shown.",n,len(found),len(cs))})
 })
 mux.HandleFunc("/api/models",func(w http.ResponseWriter,r *http.Request){
  ctx,cancel:=context.WithTimeout(r.Context(),30*time.Second);defer cancel()
  if e:=portableOllama(ctx);e!=nil{problem(w,e);return}
  rows,e:=listEngine(ctx,"/api/tags");if e!=nil{problem(w,e);return}
  s.Lock();selected:=s.cfg.Model;s.Unlock();if preferred:=preferredBackendModel();preferred!=""{selected=preferred}
  jsonOut(w,map[string]any{"models":rows,"selected":selected})
 })
 mux.HandleFunc("/api/system",func(w http.ResponseWriter,r *http.Request){
  ctx,cancel:=context.WithTimeout(r.Context(),12*time.Second);defer cancel()
  version,_:=engineVersion(ctx);rows,_:=listEngine(ctx,"/api/ps")
  jsonOut(w,map[string]any{"hardware":portableHardware(),"loaded":rows,"engine":version,"api":map[bool]string{true:"Application-managed authenticated loopback API",false:engineURL()+"/v1"}[backendName()=="llama.cpp"],"backend":backendName(),"runtime":integratedStatus()})
 })
 mux.HandleFunc("/api/model/select",func(w http.ResponseWriter,r *http.Request){
  if !chatOnly{problem(w,fmt.Errorf("Open chat only"));return}
  var a struct{Name string};if e:=decode(w,r,&a);e!=nil{problem(w,e);return}
  ctx,done,ok:=s.acquire();if !ok{problem(w,fmt.Errorf("Another operation is running."));return};defer done()
  if !engineHas(ctx,a.Name){problem(w,fmt.Errorf("Model unavailable"));return}
  if e:=checkLocalModel(ctx,a.Name);e!=nil{problem(w,e);return}
  c:=chooseProfile(ctx,a.Name)
  s.Lock();s.cfg=c;s.hasConfig=true;s.Unlock()
  if e:=storeBackendModel(c.Model);e!=nil{problem(w,e);return};if e:=atomicWrite(filepath.Join(appDir(),"chat-model.txt"),[]byte(c.Model));e!=nil{problem(w,e);return}
  jsonOut(w,c)
 })
 mux.HandleFunc("/api/model/settings",func(w http.ResponseWriter,r *http.Request){
  if !chatOnly{problem(w,fmt.Errorf("Open chat only"));return}
  var a struct{Options Options;Use string;Think bool;Reset bool}
  if e:=decode(w,r,&a);e!=nil{problem(w,e);return}
  ctx,done,ok:=s.acquire();if !ok{problem(w,fmt.Errorf("Another operation is running."));return};defer done()
  s.Lock();c,configured:=s.cfg,s.hasConfig;s.Unlock()
  if !configured||!engineHas(ctx,c.Model){problem(w,fmt.Errorf("Install a model first."));return}
  if a.Reset{c=recommendedProfile(c.Model)}else{
   if !validOptions(a.Options)||!contains([]string{"Daily use","Coding","Research / reasoning","Creative writing"},a.Use){problem(w,fmt.Errorf("Invalid saved generation settings"));return}
   c.Options=a.Options;c.Use=a.Use;c.Think=a.Think
  }
  c=inspectInstalled(ctx,c);if e:=storeProfile(c);e!=nil{problem(w,e);return}
  s.Lock();s.cfg=c;s.Unlock();jsonOut(w,c)
 })
 mux.HandleFunc("/api/model/delete",func(w http.ResponseWriter,r *http.Request){
  if !chatOnly{problem(w,fmt.Errorf("Open chat only"));return}
  var a struct{Name,Confirm string};if e:=decode(w,r,&a);e!=nil||a.Name==""||a.Confirm!=a.Name{problem(w,fmt.Errorf("Confirmation required."));return}
  ctx,done,ok:=s.acquire();if !ok{problem(w,fmt.Errorf("Another operation is running."));return};defer done()
  if !engineHas(ctx,a.Name){problem(w,fmt.Errorf("Model unavailable"));return}
  if e:=modelOperation(ctx,"DELETE","/api/delete",map[string]string{"model":a.Name});e!=nil{problem(w,e);return}
  s.Lock();if s.cfg.Model==a.Name{s.hasConfig=false;s.cfg=Config{}};s.Unlock()
  jsonOut(w,map[string]bool{"ok":true})
 })
 mux.HandleFunc("/api/model/pull",func(w http.ResponseWriter,r *http.Request){
  if !chatOnly{problem(w,fmt.Errorf("Open chat only"));return}
  var a struct{Name,Hash string};if e:=decode(w,r,&a);e!=nil{problem(w,e);return}
  ctx,done,ok:=s.acquire();if !ok{problem(w,fmt.Errorf("Another operation is running."));return};defer done()
  if !engineHas(ctx,a.Name){problem(w,fmt.Errorf("Model unavailable"));return}
  if backendName()=="llama.cpp"{send:=stream(w);if e:=updateLlamaModel(ctx,a.Name,a.Hash,send);e!=nil{send(map[string]any{"error":e.Error()});return};send(map[string]any{"done":true,"status":"Download complete."});return}
  modelName=a.Name
  send:=stream(w);e:=pullResilient(ctx,func(p PullEvent){send(map[string]any{"status":p.Status,"percent":pct(p.Completed,p.Total),"detail":bytesText(p.Completed)+" / "+bytesText(p.Total)})})
  if e!=nil{send(map[string]any{"error":e.Error()});return}
  send(map[string]any{"done":true,"status":"Download complete."})
 })
 mux.HandleFunc("/api/model/import",func(w http.ResponseWriter,r *http.Request){
  if chatOnly{problem(w,fmt.Errorf("Model advisor"));return}
  var a struct{Path,Name string};if e:=decode(w,r,&a);e!=nil{problem(w,e);return}
  ctx,done,ok:=s.acquire();if !ok{problem(w,fmt.Errorf("Another operation is running."));return};defer done()
  if e:=portableOllama(ctx);e!=nil{problem(w,e);return}
  send:=stream(w)
  if e:=importGGUF(ctx,a.Path,a.Name,func(x string){send(map[string]any{"status":x})});e!=nil{send(map[string]any{"error":e.Error()});return}
  name:=a.Name;if !strings.Contains(name,":"){name+=":latest"}
  c:=chooseProfile(ctx,name);if e:=saveConfig(c);e!=nil{send(map[string]any{"error":e.Error()});return}
  s.Lock();s.cfg=c;s.hasConfig=true;s.Unlock()
  link,e:=installChatShortcut();if e!=nil{send(map[string]any{"error":e.Error()});return}
  send(map[string]any{"done":true,"status":"Installation complete. Chat shortcut: "+link,"model":name,"think":c.Think,"supportsThink":supportsThinking(c),"profile":profileText(c)})
 })
 mux.HandleFunc("/api/benchmark",func(w http.ResponseWriter,r *http.Request){
  if !chatOnly{problem(w,fmt.Errorf("Open chat only"));return}
  ctx,done,ok:=s.acquire();if !ok{problem(w,fmt.Errorf("Another operation is running."));return};defer done()
  s.Lock();c,configured:=s.cfg,s.hasConfig;s.Unlock()
  if !configured{problem(w,fmt.Errorf("Install a model first."));return}
  if e:=checkLocalModel(ctx,c.Model);e!=nil{problem(w,e);return}
  q,cancel:=context.WithTimeout(ctx,3*time.Minute);defer cancel()
  c.Options.NumPredict=min(128,c.Options.NumPredict);c.Think=false
  type measurement struct{ Speed float64; Tokens int64; First,Elapsed int64 }
  run:=func(cfg Config)(measurement,error){
   start:=time.Now();var first time.Duration;var final ChatEvent
   e:=chat(q,cfg,[]Message{{Role:"user",Content:"Write a numbered list of twenty everyday household objects, each with a short description."}},func(v ChatEvent){if first==0&&v.Message.Content!=""{first=time.Since(start)};if v.Done{final=v}})
   v:=measurement{Tokens:final.EvalCount,First:first.Milliseconds(),Elapsed:time.Since(start).Milliseconds()}
   if final.EvalDuration>0{v.Speed=float64(final.EvalCount)*1e9/float64(final.EvalDuration)}
   return v,e
  }
  baseline,e:=run(c);if e!=nil{problem(w,e);return}
  alternate:=c;alternate.Options.NumThread=max(1,min(32,runtime.NumCPU()/2))
  if alternate.Options.NumThread==c.Options.NumThread{alternate.Options.NumThread=max(1,min(32,runtime.NumCPU()))}
  recommended:=c.Options.NumThread
  var comparison measurement
  if alternate.Options.NumThread!=c.Options.NumThread{
   if v,e:=run(alternate);e==nil{comparison=v;if v.Tokens>=16&&baseline.Tokens>=16&&baseline.Speed>0&&v.Speed>baseline.Speed*1.1{recommended=alternate.Options.NumThread}}
  }
  if ctx.Err()!=nil{problem(w,ctx.Err());return}
  rows,_:=listEngine(q,"/api/ps")
  jsonOut(w,map[string]any{"tokensPerSecond":baseline.Speed,"tokens":baseline.Tokens,"firstTokenMs":baseline.First,"elapsedMs":baseline.Elapsed,"loaded":rows,"recommendedThreads":recommended,"comparison":comparison})
 })
 mux.HandleFunc("/api/history",func(w http.ResponseWriter,r *http.Request){
  if !chatOnly{problem(w,fmt.Errorf("Open chat only"));return}
  var a struct{Action,ID,Origin,Destination string;Conversation conversation;HostAllowed bool}
  if e:=decode(w,r,&a);e!=nil{problem(w,e);return}
  s.Lock();defer s.Unlock()
  if a.Action=="preferences"{jsonOut(w,map[string]any{"Destination":s.historyDestination,"HostAllowed":s.historyHostAllowed,"Portable":isPortable()});return}
  if a.Action=="set-preferences"{
 if isPortable(){problem(w,fmt.Errorf("Use the conversation menu to change persistence"));return}
   if !contains([]string{"local","usb","ask"},a.Destination)||a.Destination=="usb"&&!isPortable()||isPortable()&&a.Destination=="local"&&!a.HostAllowed{problem(w,fmt.Errorf("History storage unavailable or not authorized"));return}
   if e:=atomicWrite(filepath.Join(appDir(),"history-destination.txt"),[]byte(a.Destination));e!=nil{problem(w,e);return};s.historyDestination=a.Destination;s.historyHostAllowed=!isPortable()||a.HostAllowed;jsonOut(w,map[string]bool{"ok":true});return
  }
  origin:=a.Origin;if origin==""{if isPortable(){origin="usb"}else{origin="local"}}
  dir:=appDir();if origin=="local"&&s.historyHostAllowed{dir=hostAppDir()}else if origin=="usb"&&isPortable(){if e:=verifyPortablePresence();e!=nil{problem(w,e);return}}else{problem(w,fmt.Errorf("History storage unavailable or not authorized"));return}
  switch a.Action{
  case "list":jsonOut(w,listConversationsIn(dir))
  case "load":c,e:=readConversationIn(dir,a.ID);if e!=nil{problem(w,e);return};jsonOut(w,c)
  case "save":if isPortable(){problem(w,fmt.Errorf("Use the conversation API for portable chats"));return};if a.Conversation.ID!=""{if _,e:=os.Stat(conversationPersistencePath(dir,a.Conversation.ID));e==nil{problem(w,fmt.Errorf("Use the conversation API for revision-protected chats"));return}};c,e:=saveConversationIn(dir,a.Conversation);if e!=nil{problem(w,e);return};jsonOut(w,c)
  case "delete":if isPortable(){problem(w,fmt.Errorf("Use the conversation API for portable chats"));return};if _,e:=os.Stat(conversationPersistencePath(dir,a.ID));e==nil{problem(w,fmt.Errorf("Use the conversation API for revision-protected chats"));return};p,e:=historyPathIn(dir,a.ID);if e==nil{e=os.Remove(p)};if e!=nil{problem(w,e);return};jsonOut(w,map[string]bool{"ok":true})
  default:problem(w,fmt.Errorf("Invalid conversation."))
  }
 })
 mux.HandleFunc("/api/backup",func(w http.ResponseWriter,r *http.Request){
  if !chatOnly{problem(w,fmt.Errorf("Open chat only"));return}
  var a struct{Restore bool;Profiles []Config}
  if e:=decode(w,r,&a);e!=nil{problem(w,e);return}
  if a.Restore{
   ctx,done,ok:=s.acquire();if !ok{problem(w,fmt.Errorf("Another operation is running."));return};defer done()
   rows,e:=listEngine(ctx,"/api/tags");if e!=nil{problem(w,e);return};allowed:=map[string]bool{};for _,m:=range rows{allowed[m.Name]=true}
   if len(a.Profiles)>200{problem(w,fmt.Errorf("Invalid saved generation settings"));return}
   for _,c:=range a.Profiles{if !allowed[c.Model]||!validOptions(c.Options){problem(w,fmt.Errorf("Invalid saved generation settings"));return}}
   for _,c:=range a.Profiles{if e:=storeProfile(c);e!=nil{problem(w,e);return}}
   jsonOut(w,map[string]bool{"ok":true});return
  }
  out:=[]Config{};files,_:=os.ReadDir(filepath.Join(appDir(),"profiles"));for _,f:=range files{if f.IsDir(){continue};b,e:=os.ReadFile(filepath.Join(appDir(),"profiles",f.Name()));if e!=nil||len(b)>65536{continue};var c Config;if json.Unmarshal(b,&c)==nil&&validOptions(c.Options)&&filepath.Base(profilePath(c.Model))==f.Name(){out=append(out,c)};if len(out)>=200{break}}
  jsonOut(w,map[string]any{"Profiles":out})
 })
}
