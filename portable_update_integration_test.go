package main
import("context";"encoding/json";"net/http";"os";"os/exec";"path/filepath";"strings";"testing";"time")
func TestPortableUpdateNativeRoundTrip(t *testing.T){
 if os.Getenv("LOCALAI_UPDATE_INTEGRATION")!="1"{t.Skip("requires native Go build toolchain; enabled in CI")}
 build:=t.TempDir();suffix:="";if strings.HasSuffix(portableExecutable("x"),".exe"){suffix=".exe"}
 oldBin:=filepath.Join(build,"old"+suffix);newBin:=filepath.Join(build,"new"+suffix)
 for _,b:=range []struct{path,version string}{{oldBin,"4.6.0"},{newBin,"4.6.1"}}{cmd:=exec.Command("go","build","-ldflags","-X main.edition=universal -X main.appVersion="+b.version,"-o",b.path,".");if out,e:=cmd.CombinedOutput();e!=nil{t.Fatalf("build %s: %v\n%s",b.version,e,out)}}
 for _,fail:=range []bool{false,true}{t.Run(map[bool]string{false:"success",true:"failed-health-rollback"}[fail],func(t *testing.T){
  restore:=temporaryPortable(t);defer restore();ctx:=context.Background();id,_:=newConversationID();target:=portableExecutable(portableRoot);if e:=copyVerified(ctx,oldBin,target,func(int64){});e!=nil{t.Fatal(e)}
  dir:=portableUpdateDir(id);candidate:=filepath.Join(dir,"candidate");if e:=copyVerified(ctx,newBin,candidate,func(int64){});e!=nil{t.Fatal(e)};helper:=filepath.Join(dir,"updater"+suffix);if e:=copyVerified(ctx,oldBin,helper,func(int64){});e!=nil{t.Fatal(e)}
  oldHash,_:=fileDigest(oldBin);newHash,_:=fileDigest(newBin);token,_:=newConversationID();version:="4.6.1";if fail{version="4.6.2"}
  s:=portableUpdateState{Schema:1,ID:id,InstallationID:portableIdentity,Target:filepath.ToSlash(relativePortableExecutable()),OldHash:oldHash,NewHash:newHash,Version:version,Phase:"prepared",TrialToken:token,MemorySchema:memorySchema,ConversationSchema:conversationSchema}
  if e:=atomicWrite(filepath.Join(appDir(),"preferences.json"),[]byte("{\"preference\":\"preserved\"}"));e!=nil{t.Fatal(e)};if e:=savePortableUpdate(s);e!=nil{t.Fatal(e)};if e:=atomicWrite(filepath.Join(portableRoot,"updates","active.json"),[]byte(id));e!=nil{t.Fatal(e)}
  cmd:=exec.Command(helper,"--portable-apply",id,"--no-browser");if out,e:=cmd.CombinedOutput();e!=nil{t.Fatalf("update helper %v\n%s",e,out)}
  finished,e:=readPortableUpdate(id);if e!=nil{t.Fatal(e)}
  expected:="committed";hash:=newHash;if fail{expected="rolled-back";hash=oldHash};if finished.Phase!=expected{t.Fatalf("phase=%s error=%s",finished.Phase,finished.Error)}
  if got,e:=fileDigest(target);e!=nil||got!=hash{t.Fatal("executable result",got,e)}
  if b,e:=os.ReadFile(filepath.Join(appDir(),"preferences.json"));e!=nil||string(b)!="{\"preference\":\"preserved\"}"{t.Fatal("data lost",string(b),e)}
  if !fail{raw,e:=os.ReadFile(filepath.Join(appDir(),"sessions","analyzer.json"));if e!=nil{t.Fatal(e)};var info instanceInfo;if e=json.Unmarshal(raw,&info);e!=nil{t.Fatal(e)};req,_:=http.NewRequest("POST",info.URL+"api/quit",strings.NewReader("{}"));req.Header.Set("X-LocalAI-Token",info.Token);resp,e:=localClient.Do(req);if e!=nil{t.Fatal(e)};resp.Body.Close();deadline:=time.Now().Add(5*time.Second);for time.Now().Before(deadline){if _,e=os.Stat(filepath.Join(appDir(),"sessions","analyzer.json"));os.IsNotExist(e){break};time.Sleep(50*time.Millisecond)}}
 }) }
}
