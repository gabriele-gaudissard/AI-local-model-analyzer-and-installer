package main

import (
 "context"
 "crypto/rand"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "os"
 "os/exec"
 "path/filepath"
 "regexp"
 "runtime"
 "strings"
 "time"
)

func chatExecutable() string {
 if isPortable(){return portableExecutable(portableRoot)}
 name:="LocalAI-Chat";if runtime.GOOS=="windows"{name="LocalAI.exe"}
 return filepath.Join(appDir(),name)
}
func chatLaunchMode() bool {
 for _,a:=range os.Args[1:]{if a=="--advisor"||a=="--web-advisor"{return false}}
 for _,a:=range os.Args[1:]{if a=="--chat"{return true}}
 if isPortable(){return false};if p,e:=os.Executable();e==nil{ return strings.EqualFold(filepath.Clean(p),filepath.Clean(chatExecutable())) }
 return false
}
func ensureChatBinary() (string,error){
 src,e:=os.Executable();if e!=nil{return "",e}
 target:=chatExecutable()
 if e=os.MkdirAll(appDir(),0700);e!=nil{return "",e}
 if strings.EqualFold(filepath.Clean(src),filepath.Clean(target)){return target,nil}
 if e:=atomicWrite(filepath.Join(appDir(),"analyzer-path.txt"),[]byte(src));e!=nil{return "",e}
 if st,e:=os.Stat(target);e==nil{
  if !st.Mode().IsRegular()||!isAppBinary(target){return "",fmt.Errorf("Existing chat executable is invalid; inspect it before replacing it.")}
  a,ae:=fileDigest(src);b,be:=fileDigest(target)
  if ae==nil&&be==nil&&a==b{return target,nil}
  if raw,e:=os.ReadFile(target+".version");e==nil{
   var v struct{Version,Hash string}
   if json.Unmarshal(raw,&v)==nil&&be==nil&&v.Hash==b&&(v.Version==appVersion||newer(v.Version,appVersion)){return target,nil}
  }
 }else if !os.IsNotExist(e){return "",e}
 in,e:=os.Open(src);if e!=nil{return "",e};defer in.Close()
 f,e:=os.CreateTemp(appDir(),".chat-install-*");if e!=nil{return "",e};defer os.Remove(f.Name())
 _,e=io.Copy(f,in);if e==nil{e=f.Chmod(0700)};if e==nil{e=f.Sync()};ce:=f.Close();if e==nil{e=ce};if e!=nil{return "",e}
 if e=os.Rename(f.Name(),target);e!=nil{return "",e}
 return target,recordChatVersion(target,appVersion)
}
func recordChatVersion(target,version string)error{
 h,e:=fileDigest(target);if e!=nil{return e}
 b,_:=json.Marshal(struct{Version,Hash string}{version,h})
 return atomicWrite(target+".version",b)
}

type localModel struct { Name string; Architecture,Origin,State,Compatibility string `json:",omitempty"`; Quantization uint32 `json:",omitempty"`; Size int64; Digest string; SizeVRAM int64 `json:"size_vram"`; ExpiresAt string `json:"expires_at"` }
func listEngine(ctx context.Context,path string)([]localModel,error){
 q,cancel:=context.WithTimeout(ctx,10*time.Second);defer cancel()
 r,e:=api(q,"GET",path,nil);if e!=nil{return nil,e};defer r.Body.Close()
 var v struct{Models []localModel}
 e=json.NewDecoder(io.LimitReader(r.Body,8<<20)).Decode(&v);if path=="/api/tags"{out:=v.Models[:0];for _,m:=range v.Models{if !cloudTag(m.Name){out=append(out,m)}};v.Models=out};return v.Models,e
}
func engineHas(ctx context.Context,name string)bool{
 rows,e:=listEngine(ctx,"/api/tags");if e!=nil{return false}
 for _,r:=range rows{if r.Name==name{return true}};return false
}
func profilePath(name string)string{return filepath.Join(appDir(),"profiles",digest([]byte(name))+".json")}
func storeProfile(c Config)error{return writeVersionedProfile(profilePath(c.Model),c)}
func validOptions(o Options)bool{
 return o.NumCtx>=512&&o.NumCtx<=131072&&o.NumPredict>=1&&o.NumPredict<o.NumCtx&&o.NumThread>=0&&o.NumThread<=1024&&o.Temperature>=0&&o.Temperature<=2&&o.TopP>=0&&o.TopP<=1&&o.TopK>=0&&o.TopK<=1024&&o.RepeatPenalty>=0&&o.RepeatPenalty<=3&&(o.NumGPU==nil||(*o.NumGPU>=0&&*o.NumGPU<=1024))
}
func savedProfile(name string)(Config,bool){
 b,e:=os.ReadFile(profilePath(name));if e!=nil{return Config{},false}
 var c Config;if json.Unmarshal(b,&c)!=nil||c.Schema>profileSchema||c.Model!=name||!validOptions(c.Options){return Config{},false};return c,true
}
func chooseProfile(ctx context.Context,name string)Config{
 if c,ok:=savedProfile(name);ok{return inspectInstalled(ctx,c)}
 if c,e:=readSavedConfig();e==nil&&c.Model==name{return inspectInstalled(ctx,c)}
 c:=defaults();c.Model=name;c.Think=false;return inspectInstalled(ctx,c)
}
type conversation struct { Revision string; Schema int; ID string; Title string; Model string; Messages []Message; Updated time.Time }
var conversationID=regexp.MustCompile(`^[a-f0-9]{32}$`)
func newConversationID()(string,error){var b [16]byte;_,e:=rand.Read(b[:]);return hex.EncodeToString(b[:]),e}
func historyPath(id string)(string,error){return historyPathIn(appDir(),id)}
func historyPathIn(dir,id string)(string,error){if !conversationID.MatchString(id){return "",fmt.Errorf("Invalid conversation.")};return filepath.Join(dir,"history",id+".json"),nil}
func saveConversation(c conversation)(conversation,error){return saveConversationIn(appDir(),c)}
func saveConversationIn(dir string,c conversation)(conversation,error){
 if c.ID==""{id,e:=newConversationID();if e!=nil{return c,e};c.ID=id}
 p,e:=historyPathIn(dir,c.ID);if e!=nil{return c,e}
 if len(c.Messages)>1000||len(c.Title)>512||len(c.Model)>512{return c,fmt.Errorf("Invalid conversation.")}
 for _,m:=range c.Messages{if m.Role!="user"&&m.Role!="assistant"{return c,fmt.Errorf("Invalid role.")}}
 c.Updated=time.Now().UTC();b,e:=json.Marshal(c);if e!=nil{return c,e};if len(b)>2<<20{return c,fmt.Errorf("Conversation exceeds size limit.")};return c,atomicWrite(p,b)
}
func readConversation(id string)(conversation,error){return readConversationIn(appDir(),id)}
func readConversationIn(dir,id string)(conversation,error){
 p,e:=historyPathIn(dir,id);if e!=nil{return conversation{},e}
 b,e:=os.ReadFile(p);if e!=nil{return conversation{},e}
 var c conversation;if len(b)>2<<20||json.Unmarshal(b,&c)!=nil||c.ID!=id{return c,fmt.Errorf("Invalid conversation.")};return c,nil
}
func listConversations()[]conversation{return listConversationsIn(appDir())}
func listConversationsIn(dir string)[]conversation{
 out:=[]conversation{};entries,_:=os.ReadDir(filepath.Join(dir,"history"))
 for _,f:=range entries{if f.IsDir(){continue};id:=strings.TrimSuffix(f.Name(),".json");if c,e:=readConversationIn(dir,id);e==nil{c.Messages=nil;out=append(out,c)};if len(out)>=1000{break}}
 return out
}
func modelOperation(ctx context.Context,method,path string,payload any)error{
 r,e:=api(ctx,method,path,payload);if e!=nil{return e};defer r.Body.Close();_,e=io.Copy(io.Discard,io.LimitReader(r.Body,1<<20));return e
}
func engineVersion(ctx context.Context)(string,error){
 q,cancel:=context.WithTimeout(ctx,5*time.Second);defer cancel()
 r,e:=api(q,"GET","/api/version",nil);if e!=nil{return "",e};defer r.Body.Close()
 var v struct{Version string};e=json.NewDecoder(io.LimitReader(r.Body,65536)).Decode(&v);return v.Version,e
}
// Routing is opt-in and limited to installed profiles explicitly categorized
// by the user. It never silently changes between Standard and Uncensored.
func routeModel(prompt string, current Config, rows []localModel)string{
 p:=strings.ToLower(prompt);use:="Daily use"
 if hasAny(p,"code","coding","python","javascript","programmazione","codice","debug","sql","compile"){use="Coding"}else if hasAny(p,"reason","prove","dimostra","ragiona","mathemat","research","analizza"){use="Research / reasoning"}else if hasAny(p,"story","poem","romanzo","poesia","racconto"){use="Creative writing"}
 if current.Use==use{return current.Model}
 // Preserve the model-type preference; unknown models are not auto-routed.
 kind:=modelKind(current.Model);if kind==""{return current.Model}
 for _,m:=range rows{if c,ok:=savedProfile(m.Name);ok&&c.Use==use&&modelKind(m.Name)==kind{return m.Name}}
 return current.Model
}
func modelKind(tag string)string{for _,k:=range []string{"Standard","Uncensored"}{for _,m:=range modelCatalog(k){if strings.HasPrefix(tag,"hf.co/"+m.Repo+":"){return k}}};return ""}

func cloudTag(name string)bool{n:=strings.ToLower(name);return strings.HasSuffix(n,"-cloud")||strings.HasSuffix(n,":cloud")||strings.Contains(n,":cloud-")}
func checkLocalModel(ctx context.Context,name string)error{
 if cloudTag(name){return fmt.Errorf("Cloud models are not supported.")}
 q,cancel:=context.WithTimeout(ctx,10*time.Second);defer cancel()
 r,e:=api(q,"POST","/api/show",map[string]string{"model":name});if e!=nil{return e};defer r.Body.Close()
 var v struct{RemoteHost string `json:"remote_host"`;RemoteModel string `json:"remote_model"`}
 if e=json.NewDecoder(io.LimitReader(r.Body,4<<20)).Decode(&v);e!=nil{return e}
 if v.RemoteHost!=""||v.RemoteModel!=""{return fmt.Errorf("Cloud models are not supported.")}
 return nil
}
func startAnalyzer()error{p,e:=os.Executable();if e!=nil{return e};if raw,x:=os.ReadFile(filepath.Join(appDir(),"analyzer-path.txt"));!isPortable()&&x==nil&&len(raw)<4096&&filepath.IsAbs(string(raw))&&isAppBinary(string(raw)){p=string(raw)};c:=exec.Command(p,"--advisor");configureUpdateProcess(c);if e=c.Start();e!=nil{return e};return c.Process.Release()}

func recommendedPath(name string)string{return filepath.Join(appDir(),"recommended",digest([]byte(name))+".json")}
func storeRecommended(c Config)error{return writeVersionedProfile(recommendedPath(c.Model),c)}
func recommendedProfile(name string)Config{
 b,e:=os.ReadFile(recommendedPath(name));var c Config
 if e==nil&&json.Unmarshal(b,&c)==nil&&c.Model==name&&validOptions(c.Options){return c}
 c=defaults();c.Model=name;return c
}
