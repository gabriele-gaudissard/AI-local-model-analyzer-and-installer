package main

import(
 "bytes";"context";"crypto/subtle";"encoding/json";"fmt";"net";"net/http";"os";"os/exec";"path/filepath";"sync";"time"
)
type brokerInfo struct{URL,Token string}
type brokerLease struct{ID string;Release bool}
var brokerClientMu sync.Mutex
var brokerOwner bool
var brokerLeaseID string
var brokerClientInfo brokerInfo
var brokerStop chan struct{}
var brokerStopped chan struct{}
func brokerPath()string{return filepath.Join(portableRoot,"runtime","broker.json")}
func brokerRequest(ctx context.Context,b brokerInfo,a brokerLease)(string,error){
 if !instanceURLPattern.MatchString(b.URL)||len(b.Token)!=32{return "",fmt.Errorf("Invalid portable runtime broker")}
 raw,_:=json.Marshal(a);req,e:=http.NewRequestWithContext(ctx,"POST",b.URL+"lease",bytes.NewReader(raw));if e!=nil{return "",e};req.Header.Set("X-LocalAI-Token",b.Token);req.Header.Set("Content-Type","application/json")
 r,e:=localClient.Do(req);if e!=nil{return "",e};defer r.Body.Close();if r.StatusCode!=200{return "",fmt.Errorf("Portable runtime broker unavailable")};var v struct{Endpoint string;Error string};if e=json.NewDecoder(r.Body).Decode(&v);e!=nil{return "",e};if v.Error!=""{return "",fmt.Errorf("%s",v.Error)}
 if a.Release{return "",nil};if !instanceURLPattern.MatchString(v.Endpoint+"/"){return "",fmt.Errorf("Invalid portable runtime endpoint")};return v.Endpoint,nil
}
func readBroker()(brokerInfo,error){var b brokerInfo;raw,e:=os.ReadFile(brokerPath());if e!=nil{return b,e};if len(raw)>4096{return b,fmt.Errorf("Invalid portable runtime broker")};e=json.Unmarshal(raw,&b);return b,e}
func startPortableRuntime(ctx context.Context)error{
 brokerClientMu.Lock();defer brokerClientMu.Unlock();if e:=verifyPortablePresence();e!=nil{return e}
 if brokerLeaseID==""{id,e:=newConversationID();if e!=nil{return e};brokerLeaseID=id}
 connect:=func()(string,error){b,e:=readBroker();if e!=nil{return "",e};url,e:=brokerRequest(ctx,b,brokerLease{ID:brokerLeaseID});if e==nil{brokerClientInfo=b};return url,e}
 endpoint,e:=connect()
 if e!=nil{
  p,x:=os.Executable();if x!=nil{return x};c:=exec.Command(p,"--portable-runtime");configureUpdateProcess(c);if x=c.Start();x!=nil{return x};_ = c.Process.Release()
  deadline:=time.Now().Add(75*time.Second);for time.Now().Before(deadline){if x=ctx.Err();x!=nil{return x};time.Sleep(250*time.Millisecond);endpoint,e=connect();if e==nil{break}}
 }
 if e!=nil{return e};setEngineURL(endpoint)
 if brokerStop==nil{brokerStop=make(chan struct{});brokerStopped=make(chan struct{});stop:=brokerStop;stopped:=brokerStopped;b:=brokerClientInfo;id:=brokerLeaseID
  go func(){defer close(stopped);tick:=time.NewTicker(5*time.Second);defer tick.Stop();for{select{case <-stop:return;case <-tick.C:q,cancel:=context.WithTimeout(context.Background(),3*time.Second);_,_=brokerRequest(q,b,brokerLease{ID:id});cancel()}}}()
 }
 return nil
}
func stopPortableRuntime(){
 brokerClientMu.Lock();defer brokerClientMu.Unlock();if brokerStop!=nil{close(brokerStop);<-brokerStopped;brokerStop=nil;brokerStopped=nil}
 if brokerLeaseID!=""{q,cancel:=context.WithTimeout(context.Background(),3*time.Second);_,_=brokerRequest(q,brokerClientInfo,brokerLease{ID:brokerLeaseID,Release:true});cancel();brokerLeaseID=""}
 if isPortable(){setEngineURL("")}
}
func runPortableBroker(){
 if !isPortable(){return};brokerOwner=true;q,cancel:=context.WithTimeout(context.Background(),300*time.Millisecond);lock,e:=lockStorage(q,filepath.Join(portableRoot,"runtime","broker.lock"));cancel();if e!=nil{return};defer lock.Close();defer os.Remove(brokerPath())
 // Start the engine before publishing the lease endpoint.
 q,cancel=context.WithTimeout(context.Background(),70*time.Second);e=startOwnedRuntime(q);cancel();if e!=nil{fmt.Fprintln(os.Stderr,e);return};defer stopOwnedRuntime()
 ln,e:=net.Listen("tcp4","127.0.0.1:0");if e!=nil{return};defer ln.Close();token,e:=newConversationID();if e!=nil{return}
 info:=brokerInfo{"http://"+ln.Addr().String()+"/",token};raw,_:=json.Marshal(info)
 var mu sync.Mutex;leases:=map[string]time.Time{};empty:=time.Now();seen:=false;closing:=false
 mux:=http.NewServeMux();mux.HandleFunc("/lease",func(w http.ResponseWriter,r *http.Request){
  if r.Host!=ln.Addr().String()||r.Method!="POST"||subtle.ConstantTimeCompare([]byte(r.Header.Get("X-LocalAI-Token")),[]byte(token))!=1{http.Error(w,"Forbidden",403);return}
  var a brokerLease;if decode(w,r,&a)!=nil||!conversationID.MatchString(a.ID){http.Error(w,"Invalid lease",400);return}
  mu.Lock();defer mu.Unlock();if closing{http.Error(w,"Closing",503);return};select{case <-runtimeDone:http.Error(w,"Engine stopped",503);return;default:}
  if a.Release{delete(leases,a.ID);if len(leases)==0{empty=time.Now()}}else{seen=true;leases[a.ID]=time.Now()};jsonOut(w,map[string]string{"Endpoint":engineURL()})
 })
 server:=&http.Server{Handler:mux,ReadHeaderTimeout:5*time.Second,IdleTimeout:15*time.Second}
 if e=atomicWrite(brokerPath(),raw);e!=nil{return}
 go func(){ticker:=time.NewTicker(time.Second);defer ticker.Stop();for now:=range ticker.C{mu.Lock();for id,last:=range leases{if now.Sub(last)>30*time.Second{delete(leases,id);empty=now}};stop:=len(leases)==0&&((seen&&now.Sub(empty)>3*time.Second)||(!seen&&now.Sub(empty)>45*time.Second));if verifyPortablePresence()!=nil{stop=true};if stop{closing=true};mu.Unlock();if stop{_ = server.Close();return}}}()
 _=server.Serve(ln)
}

func checkPortableLease(ctx context.Context)error{
 if !isPortable()||brokerOwner{return nil}
 brokerClientMu.Lock();defer brokerClientMu.Unlock()
 if brokerLeaseID==""||engineURL()==""{return fmt.Errorf("Portable runtime is not responding")}
 q,cancel:=context.WithTimeout(ctx,2*time.Second);defer cancel()
 endpoint,e:=brokerRequest(q,brokerClientInfo,brokerLease{ID:brokerLeaseID});if e!=nil||endpoint!=engineURL(){return fmt.Errorf("Portable runtime is not responding")};return nil
}
