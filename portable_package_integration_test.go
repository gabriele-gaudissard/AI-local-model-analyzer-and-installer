package main
import("bufio";"context";"encoding/json";"io";"net/http";"os";"os/exec";"path/filepath";"strings";"testing";"time")
func TestPackagedActivationNativeConsent(t *testing.T){
 if os.Getenv("LOCALAI_UPDATE_INTEGRATION")!="1"{t.Skip("native toolchain integration enabled in CI")}
 root:=t.TempDir();exe:=portableExecutable(root);if e:=os.MkdirAll(filepath.Dir(exe),0700);e!=nil{t.Fatal(e)}
 cmd:=exec.Command("go","build","-ldflags","-X main.edition=universal","-o",exe,".");if out,e:=cmd.CombinedOutput();e!=nil{t.Fatal(e,string(out))}
 marker:=filepath.Join(root,portableMarker);raw,_:=json.Marshal(portableManifest{1,"template"});if e:=os.WriteFile(marker,raw,0600);e!=nil{t.Fatal(e)}
 host:=filepath.Join(t.TempDir(),"host-data")
 for _,accept:=range []bool{false,true}{
  ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second)
  child:=exec.CommandContext(ctx,exe,"--no-browser","--web-advisor");child.Env=childEnv(map[string]string{"LOCALAPPDATA":host});stdout,e:=child.StdoutPipe();if e!=nil{cancel();t.Fatal(e)};if e=child.Start();e!=nil{cancel();t.Fatal(e)}
  urls:=make(chan string,4);go func(){scan:=bufio.NewScanner(stdout);for scan.Scan(){for _,field:=range strings.Fields(scan.Text()){if strings.HasPrefix(field,"http://127.0.0.1:"){urls<-field}}}}()
  next:=func()string{select{case u:=<-urls:return u;case <-ctx.Done():t.Fatal("activation URL timeout");return ""}}
  activation:=next();parts:=strings.SplitN(activation,"#",2);if len(parts)!=2{cancel();t.Fatal(activation)}
  if _,e=os.Stat(filepath.Join(root,"data"));!os.IsNotExist(e){cancel();t.Fatal("data written before consent")}
  if _,e=os.Stat(host);!os.IsNotExist(e){cancel();t.Fatal("host data written before consent")}
  requestBody:=strings.NewReader(string(mustJSON(map[string]any{"Accept":accept,"Language":"it"})));req,_:=http.NewRequestWithContext(ctx,"POST",parts[0]+"decision",requestBody);req.Header.Set("X-LocalAI-Token",parts[1]);resp,e:=localClient.Do(req);if e!=nil{cancel();t.Fatal(e)};resp.Body.Close()
  if accept{live:=next();p:=strings.SplitN(live,"#",2);req,_=http.NewRequestWithContext(ctx,"POST",p[0]+"api/quit",strings.NewReader("{}"));req.Header.Set("X-LocalAI-Token",p[1]);resp,e=localClient.Do(req);if e!=nil{cancel();t.Fatal(e)};body,_:=io.ReadAll(io.LimitReader(resp.Body,4096));resp.Body.Close();if resp.StatusCode!=200{cancel();t.Fatalf("controlled quit rejected: HTTP%d %s",resp.StatusCode,body)}}
  if e=child.Wait();e!=nil{cancel();t.Fatal(e)};cancel()
  raw,e=os.ReadFile(marker);if e!=nil{t.Fatal(e)};var m portableManifest;if e=json.Unmarshal(raw,&m);e!=nil{t.Fatal(e)}
  if !accept&&m.ID!="template"{t.Fatal("cancel changed identity")};if accept&&(m.ID=="template"||!conversationID.MatchString(m.ID)){t.Fatal("activation did not assign unique identity")}
  if _,e=os.Stat(host);!os.IsNotExist(e){t.Fatal("portable activation wrote host AppData")}
 }
}
