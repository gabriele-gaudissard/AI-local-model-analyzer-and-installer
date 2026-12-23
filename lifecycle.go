package main
import("context";"encoding/json";"fmt";"net/http";"os";"path/filepath";"regexp";"sync";"time")
const sessionGrace=15*time.Second
const sessionLease=3*time.Minute
const sessionStartup=2*time.Minute
var tabPattern=regexp.MustCompile("^[a-f0-9-]{16,64}$")
type webLifecycle struct{mu sync.Mutex;tabs map[string]time.Time;emptySince,started time.Time;seen,closing bool}
func newLifecycle(now time.Time)*webLifecycle{return &webLifecycle{tabs:map[string]time.Time{},started:now}}
func(l *webLifecycle)touch(id string,closed bool,now time.Time)bool{
 if !tabPattern.MatchString(id){return false};l.mu.Lock();defer l.mu.Unlock();if l.closing{return false};l.seen=true
 if closed{delete(l.tabs,id);if len(l.tabs)==0&&l.emptySince.IsZero(){l.emptySince=now}}else{l.tabs[id]=now;l.emptySince=time.Time{}};return true
}
func(l *webLifecycle)close(){l.mu.Lock();l.closing=true;l.mu.Unlock()}
func(l *webLifecycle)scheduleClose(now time.Time)bool{
 l.mu.Lock();defer l.mu.Unlock();if l.closing{return true};if !l.seen&&now.Sub(l.started)>sessionStartup{l.closing=true;return true}
 for id,last:=range l.tabs{if now.Sub(last)>sessionLease{delete(l.tabs,id)}}
 if len(l.tabs)!=0||!l.seen{return false};if l.emptySince.IsZero(){l.emptySince=now};if now.Sub(l.emptySince)>=sessionGrace{l.closing=true;return true};return false
}
type instanceInfo struct{URL,Token string;NativePID int `json:",omitempty"`}
var instanceURLPattern=regexp.MustCompile("^http://127[.]0[.]0[.]1:[0-9]{1,5}/$")
func existingInstance(path string,chatOnly bool)bool{
 b,e:=os.ReadFile(path);if e!=nil||len(b)>4096{return false};var i instanceInfo
 if json.Unmarshal(b,&i)!=nil{return false};if i.NativePID>0{if chatOnly||contains(os.Args,"--native-handoff"){return false};return focusNativeInstance(i.NativePID)}
 if len(i.Token)!=64||!instanceURLPattern.MatchString(i.URL){return false}
 c:=&http.Client{Timeout:time.Second,Transport:localClient.Transport,CheckRedirect:localClient.CheckRedirect}
 req,e:=http.NewRequest("POST",i.URL+"api/instance",nil);if e!=nil{return false};req.Header.Set("X-LocalAI-Token",i.Token)
 r,e:=c.Do(req);if e!=nil{return false};defer r.Body.Close();if r.StatusCode!=200{return false};url:=i.URL+"#"+i.Token;if chatOnly{url=i.URL+"?chat=1#"+i.Token};if contains(os.Args,"--portable-info"){url=i.URL+"?portable-info=1#"+i.Token};if contains(os.Args,"--portable-setup"){url=i.URL+"?portable-setup=1#"+i.Token};fmt.Println(url);if !contains(os.Args,"--no-browser"){_ = launchBrowser(url)};return true
}
func claimInstance(chatOnly bool)(*os.File,string,error){
 role:="analyzer";if chatOnly{role="chat"};p:=filepath.Join(appDir(),"sessions",role)
 for i:=0;i<30;i++{ctx,cancel:=context.WithTimeout(context.Background(),100*time.Millisecond);f,e:=lockStorage(ctx,p+".lock");cancel();if e==nil{return f,p+".json",nil};if existingInstance(p+".json",chatOnly){return nil,"",nil};time.Sleep(100*time.Millisecond)}
 return nil,"",fmt.Errorf("Could not acquire application session")
}

// Called only by the real server ticker after an observed scheduling gap.
func(l *webLifecycle)resumeAfterPause(now time.Time){l.mu.Lock();defer l.mu.Unlock();if l.closing{return};for id:=range l.tabs{l.tabs[id]=now};if len(l.tabs)>0{l.emptySince=time.Time{}}}
