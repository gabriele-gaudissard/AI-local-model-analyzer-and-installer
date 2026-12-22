package main
import("bytes";"context";"encoding/json";"fmt";"io";"net/http";"os";"path/filepath";"time")
func portablePeerRequest(chatOnly bool,route string)error{
 role:="chat";if chatOnly{role="analyzer"};p:=filepath.Join(appDir(),"sessions",role+".json")
 q,cancelLock:=context.WithTimeout(context.Background(),150*time.Millisecond);lock,lockErr:=lockStorage(q,filepath.Join(appDir(),"sessions",role+".lock"));cancelLock();if lockErr==nil{defer lock.Close();return nil};data,e:=os.ReadFile(p);if os.IsNotExist(e){return nil};if e!=nil{return e};var info instanceInfo
 if len(data)>4096||json.Unmarshal(data,&info)!=nil||!instanceURLPattern.MatchString(info.URL)||len(info.Token)!=64{return fmt.Errorf("Could not verify other application session")}
 ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second);defer cancel()
 req,e:=http.NewRequestWithContext(ctx,"POST",info.URL+"api/"+route,bytes.NewReader([]byte("{}")));if e!=nil{return e};req.Header.Set("X-LocalAI-Token",info.Token)
 r,e:=localClient.Do(req);if e!=nil{return fmt.Errorf("Other application session could not be contacted")};defer r.Body.Close()
 if r.StatusCode!=200{b,_:=io.ReadAll(io.LimitReader(r.Body,1024));return fmt.Errorf("Other application session: %s",b)};return nil
}
