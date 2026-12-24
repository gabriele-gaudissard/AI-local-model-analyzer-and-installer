package main

import (
 "context"
 "crypto/sha256"
 "debug/buildinfo"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "os"
 "os/exec"
 "path/filepath"
 "regexp"
 "runtime"
 "strconv"
 "strings"
 "time"
)

var appVersion="4.6.0"
var buildCommit="development"
const updateRepo="gabriele-gaudissard/AI-local-model-analyzer-and-installer"
const maxUpdateSize int64=100<<20
var versionPattern=regexp.MustCompile(`^v?([0-9]{1,6})\.([0-9]{1,6})(?:\.([0-9]{1,6}))?$`)
var hashPattern=regexp.MustCompile(`^[a-fA-F0-9]{64}$`)
type updateInfo struct{ Version, Tag, Asset, Hash string; Size int64 }
type releaseInfo struct{ Tag string `json:"tag_name"`; Draft,Prerelease bool; Assets []struct{Name string;Size int64} }
func parseVersion(s string)([3]int,bool){
 var v [3]int;m:=versionPattern.FindStringSubmatch(s);if m==nil{return v,false};for i:=0;i<3;i++{v[i],_=strconv.Atoi(m[i+1])};return v,true
}
func canonicalVersion(s string)string{v,ok:=parseVersion(s);if !ok{return ""};return fmt.Sprintf("%d.%d.%d",v[0],v[1],v[2])}
func newer(a,b string)bool{ x,ok:=parseVersion(a);y,ok2:=parseVersion(b);if !ok||!ok2{return false};for i:=range x{if x[i]!=y[i]{return x[i]>y[i]}};return false }
func updateAsset()string{
 switch runtime.GOOS+"/"+runtime.GOARCH{
 case "windows/amd64":return "LocalAI-Windows-x64.exe"
 case "linux/amd64":return "LocalAI-Linux-x64"
 case "linux/arm64":return "LocalAI-Linux-arm64"
 case "darwin/amd64":return "LocalAI-macOS-Intel"
 case "darwin/arm64":return "LocalAI-macOS-Apple-Silicon"
 };return ""
}
var updateClient=&http.Client{Timeout:90*time.Second,CheckRedirect:func(r *http.Request,via []*http.Request)error{
 if len(via)>5||r.URL.Scheme!="https"{return fmt.Errorf("Unsafe update redirect")}
 switch r.URL.Hostname(){case "github.com","api.github.com","release-assets.githubusercontent.com","objects.githubusercontent.com":return nil}
 return fmt.Errorf("Unsafe update redirect")
}}
func updateRead(ctx context.Context,url string,limit int64)([]byte,error){
 req,e:=http.NewRequestWithContext(ctx,"GET",url,nil);if e!=nil{return nil,e}
 req.Header.Set("User-Agent","LocalAI-Universal/"+appVersion)
 req.Header.Set("Cache-Control","no-cache")
 r,e:=updateClient.Do(req);if e!=nil{return nil,e};defer r.Body.Close()
 if r.StatusCode!=200||r.ContentLength>limit{return nil,fmt.Errorf("Update download failed (HTTP %d)",r.StatusCode)}
 b,e:=io.ReadAll(io.LimitReader(r.Body,limit+1));if e!=nil{return nil,e};if int64(len(b))>limit{return nil,fmt.Errorf("Update exceeds size limit")};return b,nil
}
func updateURL(tag,asset string)string{return "https://github.com/"+updateRepo+"/releases/download/"+tag+"/"+asset}
func manifestHash(b []byte,asset string)(string,error){
 var found string
 for _,l:=range strings.Split(string(b),"\n"){f:=strings.Fields(l);if len(f)==2&&strings.TrimPrefix(f[1],"*")==asset{if found!=""||!hashPattern.MatchString(f[0]){return "",fmt.Errorf("Invalid update checksum")};found=strings.ToLower(f[0])}}
 if found==""{return "",fmt.Errorf("Missing update checksum")};return found,nil
}
func checkUpdate(ctx context.Context)(*updateInfo,error){
 asset:=updateAsset();if asset==""{return nil,nil}
 b,e:=updateRead(ctx,"https://api.github.com/repos/"+updateRepo+"/releases/latest",1<<20);if e!=nil{return nil,e}
 var rel releaseInfo
 if json.Unmarshal(b,&rel)!=nil{return nil,fmt.Errorf("Invalid update metadata")}
 if rel.Draft||rel.Prerelease||!newer(rel.Tag,appVersion){return nil,nil}
 var size int64
 for _,a:=range rel.Assets{if a.Name==asset{size=a.Size}}
 if size==0{return nil,nil} // A newer release may intentionally support other platforms only.
 if size<1||size>maxUpdateSize{return nil,fmt.Errorf("Update asset unavailable")}
 b,e=updateRead(ctx,updateURL(rel.Tag,"SHA256SUMS.txt"),64<<10);if e!=nil{return nil,e}
 hash,e:=manifestHash(b,asset);if e!=nil{return nil,e}
 return &updateInfo{rel.Tag,rel.Tag,asset,hash,size},nil
}
func digest(b []byte)string{h:=sha256.Sum256(b);return hex.EncodeToString(h[:])}
func fileDigest(path string)(string,error){f,e:=os.Open(path);if e!=nil{return "",e};defer f.Close();h:=sha256.New();if _,e=io.Copy(h,io.LimitReader(f,maxUpdateSize+1));e!=nil{return "",e};return hex.EncodeToString(h.Sum(nil)),nil}
func isAppBinary(path string)bool{b,e:=buildinfo.ReadFile(path);if e!=nil||b.Path!="localai"{return false};var goos,arch string;for _,s:=range b.Settings{if s.Key=="GOOS"{goos=s.Value};if s.Key=="GOARCH"{arch=s.Value}};return goos==runtime.GOOS&&arch==runtime.GOARCH}
type applyRequest struct{ Target, OldHash, NewHash, Version string; Size int64; Chat bool }
func stageUpdate(ctx context.Context,u *updateInfo,chat bool)error{
 if isPortable(){return stagePortableUpdate(ctx,u,chat)}
 if u==nil||!newer(u.Tag,appVersion)||u.Asset!=updateAsset()||u.Size<1||u.Size>maxUpdateSize||!hashPattern.MatchString(u.Hash){return fmt.Errorf("Invalid update metadata")}
 target,e:=os.Executable();if e!=nil{return e};target,e=filepath.EvalSymlinks(target);if e!=nil{return e}
 if !isAppBinary(target){return fmt.Errorf("Invalid update destination")}
 oldHash,e:=fileDigest(target);if e!=nil{return e}
 // Same volume as destination for atomic replacement. No admin rights requested.
 dir,e:=os.MkdirTemp(filepath.Dir(target),".localai-update-");if e!=nil{return e}
 success:=false;defer func(){if !success{_ = os.RemoveAll(dir)}}()
 b,e:=updateRead(ctx,updateURL(u.Tag,u.Asset),u.Size);if e!=nil{return e}
 if int64(len(b))!=u.Size||digest(b)!=u.Hash{return fmt.Errorf("Update integrity check failed")}
 suffix:="";if runtime.GOOS=="windows"{suffix=".exe"}
 candidate:=filepath.Join(dir,"new"+suffix);helper:=filepath.Join(dir,"updater"+suffix)
 if e=os.WriteFile(candidate,b,0700);e!=nil{return e}
 if !isAppBinary(candidate){return fmt.Errorf("Update is not the expected application")}
 old,e:=os.ReadFile(target);if e!=nil{return e}
 if digest(old)!=oldHash{return fmt.Errorf("Application changed during update")}
 if e=os.WriteFile(helper,old,0700);e!=nil{return e}
 req:=applyRequest{target,oldHash,u.Hash,u.Tag,u.Size,chat};raw,_:=json.Marshal(req)
 if e=os.WriteFile(filepath.Join(dir,"request.json"),raw,0600);e!=nil{return e}
 c:=exec.Command(helper,"--apply-update");configureUpdateProcess(c)
 if e=c.Start();e!=nil{return e};_ = c.Process.Release();success=true;return nil
}
func applyUpdate()error{
 self,e:=os.Executable();if e!=nil{return e};dir:=filepath.Dir(self)
 if !strings.HasPrefix(filepath.Base(dir),".localai-update-"){return fmt.Errorf("Invalid update request")}
 suffix:="";if runtime.GOOS=="windows"{suffix=".exe"}
 if filepath.Base(self)!="updater"+suffix{return fmt.Errorf("Invalid updater")}
 raw,e:=os.ReadFile(filepath.Join(dir,"request.json"));if e!=nil||len(raw)>8192{return fmt.Errorf("Invalid update request")}
 var q applyRequest
 if json.Unmarshal(raw,&q)!=nil||!filepath.IsAbs(q.Target)||filepath.Dir(q.Target)!=filepath.Dir(dir)||!newer(q.Version,appVersion)||q.Size<1||q.Size>maxUpdateSize||!hashPattern.MatchString(q.OldHash)||!hashPattern.MatchString(q.NewHash){return fmt.Errorf("Invalid update request")}
 candidate:=filepath.Join(dir,"new"+suffix);st,e:=os.Stat(candidate);if e!=nil||st.Size()!=q.Size||!isAppBinary(candidate)||!isAppBinary(q.Target){return fmt.Errorf("Invalid update binary")}
 if h,e:=fileDigest(candidate);e!=nil||h!=q.NewHash{return fmt.Errorf("Update integrity check failed")}
 if h,e:=fileDigest(q.Target);e!=nil||h!=q.OldHash{return fmt.Errorf("Application changed during update")}
 // Backup before replacement; preserve the old executable if replacement fails.
 old,e:=os.ReadFile(q.Target);if e!=nil{return e};backup:=filepath.Join(dir,"previous"+suffix)
 if e=os.WriteFile(backup,old,0700);e!=nil{return e}
 time.Sleep(800*time.Millisecond)
 for i:=0;i<60;i++{
  if h,e:=fileDigest(q.Target);e!=nil||h!=q.OldHash{return fmt.Errorf("Application changed during update")}
  e=os.Rename(candidate,q.Target);if e==nil{break};time.Sleep(500*time.Millisecond)
 }
 if e!=nil{return e}
 args:=[]string{"--skip-update"};if q.Chat{args=append([]string{"--chat"},args...)}else{args=append([]string{"--advisor"},args...)}
 c:=exec.Command(q.Target,args...);configureUpdateProcess(c)
 if e=c.Start();e!=nil{_ = os.Rename(backup,q.Target);return e};_ = c.Process.Release()
 if strings.EqualFold(filepath.Clean(q.Target),filepath.Clean(chatExecutable())){_ = recordChatVersion(q.Target,q.Version)}
 _=os.WriteFile(filepath.Join(dir,"result.txt"),[]byte("updated"),0600)
 return nil
}
func handleUpdateHelper()bool{
 if len(os.Args)>1&&os.Args[1]=="--apply-update"{if e:=applyUpdate();e!=nil{if p,x:=os.Executable();x==nil{_ = os.WriteFile(filepath.Join(filepath.Dir(p),"result.txt"),[]byte("failed: "+e.Error()),0600)};fmt.Fprintln(os.Stderr,e);restartOldAfterFailure()};return true};return false
}
func skipAutoUpdate()bool{if os.Getenv("GITHUB_ACTIONS")=="true"{return true};for _,a:=range os.Args[1:]{if a=="--skip-update"||a=="--no-browser"{return true}};return false}

func restartOldAfterFailure(){
 self,e:=os.Executable();if e!=nil{return};dir:=filepath.Dir(self)
 if !strings.HasPrefix(filepath.Base(dir),".localai-update-"){return}
 raw,e:=os.ReadFile(filepath.Join(dir,"request.json"));if e!=nil||len(raw)>8192{return}
 var q applyRequest;if json.Unmarshal(raw,&q)!=nil||filepath.Dir(q.Target)!=filepath.Dir(dir)||!isAppBinary(q.Target){return}
 if h,e:=fileDigest(q.Target);e!=nil||h!=q.OldHash{return}
 args:=[]string{"--skip-update"};if q.Chat{args=append([]string{"--chat"},args...)}else{args=append([]string{"--advisor"},args...)}
 c:=exec.Command(q.Target,args...);configureUpdateProcess(c);if c.Start()==nil{_ = c.Process.Release()}
}
