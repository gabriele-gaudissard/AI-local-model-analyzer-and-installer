package main
import("encoding/json";"fmt";"net/http";"os";"path/filepath";"strings";"sync")
type memoryPreferences struct{Enabled bool;Destination string}
type memoryManager struct{mu sync.Mutex;prefs memoryPreferences;hostAllowed bool;local,usb memoryStore}
func newMemoryManager()*memoryManager{
 m:=&memoryManager{prefs:memoryPreferences{Destination:"local"},hostAllowed:!isPortable(),local:memoryStore{Dir:filepath.Join(hostAppDir(),"memory","default"),Origin:"local"}}
 if isPortable(){m.prefs.Destination="usb";m.usb=memoryStore{Dir:filepath.Join(portableRoot,"data","memory","default"),Origin:"usb",Check:verifyPortablePresence}}
 b,e:=os.ReadFile(filepath.Join(appDir(),"memory-preferences.json"));if e==nil&&len(b)<4096{var p memoryPreferences;if json.Unmarshal(b,&p)==nil&&contains([]string{"local","usb","ask"},p.Destination){m.prefs=p}}
 return m
}
func(m *memoryManager)stores()[]memoryStore{var out []memoryStore;if m.hostAllowed{out=append(out,m.local)};if m.usb.Dir!=""{out=append(out,m.usb)};return out}
func(m *memoryManager)store(origin string)(memoryStore,error){if origin=="local"&&m.hostAllowed{return m.local,nil};if origin=="usb"&&m.usb.Dir!=""{return m.usb,nil};return memoryStore{},fmt.Errorf("Memory storage unavailable or not authorized")}
func(m *memoryManager)context(query string,budget int)string{m.mu.Lock();defer m.mu.Unlock();if !m.prefs.Enabled{return ""};if e:=reconcileMemoryDeletions(m.stores());e!=nil{return ""};return retrieveMemory(mergeMemory(m.stores()),query,budget)}
func(m *memoryManager)register(mux *http.ServeMux,s *session){
 mux.HandleFunc("/api/memory",func(w http.ResponseWriter,r *http.Request){
  var a struct{Action,Origin,Destination,ID,Revision,TargetRevision,Content,Category,ConversationID,CreateID string;Enabled,HostAllowed bool;Records []memoryRecord}
  if e:=decode(w,r,&a);e!=nil{problem(w,e);return}
  m.mu.Lock();defer m.mu.Unlock()
  view:=func(issues ...error){v:=mergeMemory(m.stores());for _,issue:=range issues{if issue!=nil{v.Errors=append(v.Errors,issue.Error())}};v.Technical=append([]string{},v.Errors...);for i,issue:=range v.Errors{v.Errors[i]=localizedError(issue)};jsonOut(w,map[string]any{"View":v,"Preferences":m.prefs,"HostAllowed":m.hostAllowed,"Portable":m.usb.Dir!=""})}
  if a.Action=="list"{view(reconcileMemoryDeletions(m.stores()));return}
  ctx,done,ok:=s.acquire();if !ok{problem(w,fmt.Errorf("Another operation is running."));return};defer done()
  fail:=func(e error)bool{if e!=nil{problem(w,e);return true};return false}
  if a.Action=="preferences"{
   if !contains([]string{"local","usb","ask"},a.Destination)||a.Destination=="usb"&&m.usb.Dir==""||a.Destination=="local"&&isPortable()&&!a.HostAllowed{problem(w,fmt.Errorf("Memory storage unavailable or not authorized"));return}
   p:=memoryPreferences{a.Enabled,a.Destination};b,_:=json.Marshal(p);if fail(atomicWrite(filepath.Join(appDir(),"memory-preferences.json"),b)){return};m.prefs=p;m.hostAllowed=!isPortable()||a.HostAllowed;view();return
  }
  if a.Action=="export"{view();return}
  if !contains([]string{"backups","restore","delete"},a.Action){if e:=reconcileMemoryDeletions(m.stores());e!=nil{problem(w,e);return}}
  origin:=a.Origin;if origin==""{origin=m.prefs.Destination};store,e:=m.store(origin);if fail(e){return}
  switch a.Action{
  case "create":
   n,e:=newMemory(a.Content,a.Category);if fail(e){return};if a.CreateID!=""{if !conversationID.MatchString(a.CreateID){problem(w,fmt.Errorf("Invalid memory ID"));return};n.ID=a.CreateID}
   if a.ConversationID!=""{if fail(m.saveAssociated(ctx,s,n,a.ConversationID,origin,"")){return}}else{n.Autonomous=true;if fail(store.write(n,"")){return}}
  case "link":
   n,e:=store.read(a.ID);if fail(e){return};if n.Revision!=a.Revision||n.Deleted{problem(w,fmt.Errorf("Memory changed; refresh and try again"));return}
   if len(n.ConversationIDs)==0{n.Autonomous=true};next,e:=reviseMemory(n,n.Content,n.Category,false);if fail(e)||fail(m.saveAssociated(ctx,s,next,a.ConversationID,origin,n.Revision)){return}
  case "edit","delete":
   n,e:=store.read(a.ID);if fail(e){return};if n.Deleted||n.Revision!=a.Revision{problem(w,fmt.Errorf("Memory changed; refresh and try again"));return}
   if a.Action=="edit"{n.Autonomous=true;n.ConversationIDs=nil};n,e=reviseMemory(n,a.Content,a.Category,a.Action=="delete");if fail(e)||fail(store.write(n,a.Revision)){return}
  case "resolve":
   source,e:=store.read(a.ID);if fail(e){return};if source.Revision!=a.Revision||source.Deleted{problem(w,fmt.Errorf("Memory changed; refresh and try again"));return}
   if a.Destination==origin{problem(w,fmt.Errorf("Choose a different storage location"));return};dest,e:=m.store(a.Destination);if fail(e){return};target,e:=dest.read(a.ID);if fail(e){return};if target.Revision!=a.TargetRevision{problem(w,fmt.Errorf("Memory changed; refresh and try again"));return}
   resolved,e:=reviseMemory(target,source.Content,source.Category,false);if fail(e)||fail(dest.write(resolved,target.Revision)){return}
  case "copy","move":
   if a.Destination==origin{problem(w,fmt.Errorf("Choose a different storage location"));return};dest,e:=m.store(a.Destination);if fail(e)||fail(transferMemory(store,dest,a.ID,a.Revision,a.Action=="move")){return}
  case "backups":
   rows,e:=store.backups();if fail(e){return};jsonOut(w,rows);return
  case "restore":
   if fail(store.recover(a.ID,a.Revision)){return}
  case "import":
   if len(a.Records)>200{problem(w,fmt.Errorf("Invalid memory record"));return};for _,r:=range a.Records{if excluded,e:=store.excludedSource(r);e!=nil||excluded{problem(w,fmt.Errorf("This memory is excluded by a deletion record"));return};if !validMemory(r)||r.Deleted{problem(w,fmt.Errorf("Invalid memory record"));return};if _,e:=store.read(r.ID);!os.IsNotExist(e){problem(w,fmt.Errorf("Memory conflict; resolve before copying"));return}}
   for _,r:=range a.Records{if fail(store.write(r,"")){return}}
  default:problem(w,fmt.Errorf("Invalid memory action"));return
  };view()
 })
}
// Add context only to a real chat request, after normal context truncation.
// Use a conservative byte budget (including source framing) and leave the
// user's prompt and output budget intact. Stored text is never executable.
func injectMemory(c Config,messages []Message,manager *memoryManager)[]Message{
 if manager==nil||len(messages)==0{return messages};prepared,e:=prepareMessages(c,messages);if e!=nil{return messages}
 remaining:=c.Options.NumCtx-c.Options.NumPredict-192
 for _,m:=range prepared{remaining-=(len(m.Content)+2)/3+24+len(m.Images)*1024}
 budget:=min(4096,remaining-48);if budget<100{return prepared}
 query:=strings.TrimSpace(prepared[len(prepared)-1].Content);if text:=manager.context(query,budget);text!=""{out:=append([]Message{},prepared...);out[len(out)-1].Content=text+"\nCurrent user request:\n"+out[len(out)-1].Content;return out};return prepared
}
