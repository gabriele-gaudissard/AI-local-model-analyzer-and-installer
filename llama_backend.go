package main
import("bufio";"bytes";"context";"encoding/json";"fmt";"io";"net";"net/http";"os";"os/exec";"path/filepath";"runtime";"strings";"sync";"time")
const llamaVersion="b13636"
type llamaAsset struct{Name,Hash string;Size int64}
func llamaDistribution()(llamaAsset,error){
 switch platformKey(){
 case "windows-amd64":return llamaAsset{"llama-b13636-bin-win-cpu-x64.zip","f122215cc06a086f33354a53eac7333744278b7aa9c1c77191c4447d29483af4",27765259},nil
 case "linux-amd64":return llamaAsset{"llama-b13636-bin-ubuntu-x64.tar.gz","7937daae920a2a00ad0d313b2e4c1d8f9679453b7a89c507f7c93990293ac9a0",24813288},nil
 case "linux-arm64":return llamaAsset{"llama-b13636-bin-ubuntu-arm64.tar.gz","7c914ecdb6b2a30f4dc9659911f83327db3711319d96892af699e6b804c47f1c",20244738},nil
 case "darwin-arm64":return llamaAsset{"llama-b13636-bin-macos-arm64.tar.gz","a594ef242938f86ce41a4bab8c958d1a3256e3db94d207e63050c40370c064b4",17904741},nil
 };return llamaAsset{},fmt.Errorf("Integrated llama.cpp runtime unavailable for %s",platformKey())
}
func backendName()string{if b,e:=os.ReadFile(filepath.Join(appDir(),"backend.txt"));e==nil&&string(b)=="llama.cpp"{return "llama.cpp"};return "ollama"}
func llamaDir()string{return filepath.Join(appDir(),"runtime","llama.cpp",platformKey(),llamaVersion)}
func provisionLlama(ctx context.Context,report func(int64,int64))(string,error){return provisionLlamaAt(ctx,appDir(),report)}
func provisionLlamaAt(ctx context.Context,dataRoot string,report func(int64,int64))(string,error){
 if e:=writeLlamaNotices(dataRoot);e!=nil{return "",e};exe:="llama-server";if runtime.GOOS=="windows"{exe+=".exe"}
 marker:=filepath.Join(filepath.Join(dataRoot,"runtime","llama.cpp",platformKey(),llamaVersion),"verified.json");if raw,e:=os.ReadFile(marker);e==nil{var path string;if json.Unmarshal(raw,&path)==nil{p:=filepath.Join(filepath.Join(dataRoot,"runtime","llama.cpp",platformKey(),llamaVersion),path);if st,e:=os.Stat(p);e==nil&&st.Mode().IsRegular(){return p,nil}}}
 asset,e:=llamaDistribution();if e!=nil{return "",e};archive:=filepath.Join(dataRoot,"cache",asset.Name)
 if e=downloadVerified(ctx,"https://github.com/ggml-org/llama.cpp/releases/download/"+llamaVersion+"/"+asset.Name,archive,asset.Hash,asset.Size,report);e!=nil{return "",e}
 stage:=filepath.Join(dataRoot,"runtime","llama.cpp",platformKey(),llamaVersion)+".stage";_ = os.RemoveAll(stage);if e=extractRuntime(archive,stage);e!=nil{return "",e};var found string
 e=filepath.WalkDir(stage,func(p string,d os.DirEntry,e error)error{if e!=nil{return e};if d.Name()==exe{found,_=filepath.Rel(stage,p)};return nil});if e!=nil||found==""{return "",fmt.Errorf("llama-server executable missing")}
 _ = os.RemoveAll(filepath.Join(dataRoot,"runtime","llama.cpp",platformKey(),llamaVersion));if e=os.MkdirAll(filepath.Dir(filepath.Join(dataRoot,"runtime","llama.cpp",platformKey(),llamaVersion)),0700);e!=nil{return "",e};if e=os.Rename(stage,filepath.Join(dataRoot,"runtime","llama.cpp",platformKey(),llamaVersion));e!=nil{return "",e};raw,_:=json.Marshal(found);if e=atomicWrite(marker,raw);e!=nil{return "",e};return filepath.Join(filepath.Join(dataRoot,"runtime","llama.cpp",platformKey(),llamaVersion),found),nil
}
type ggufModel struct{Name,File,Hash string;Size int64}
func llamaModels()[]ggufModel{out:=[]ggufModel{};entries,_:=os.ReadDir(filepath.Join(appDir(),"gguf"));for _,f:=range entries{if !strings.HasSuffix(f.Name(),".json"){continue};b,e:=os.ReadFile(filepath.Join(appDir(),"gguf",f.Name()));if e!=nil{continue};var m ggufModel;if json.Unmarshal(b,&m)==nil&&importName.MatchString(m.Name)&&hashPattern.MatchString(m.Hash)&&m.File==m.Hash+".gguf"{out=append(out,m)}};return out}
func importLlama(ctx context.Context,path,name string,report func(string))error{
 if !importName.MatchString(name){return fmt.Errorf("Invalid GGUF path or model name.")};if !strings.Contains(name,":"){name+=":latest"}
 for _,m:=range llamaModels(){if m.Name==name{return fmt.Errorf("Model already installed")}}
 f,e:=os.Open(path);if e!=nil{return e};var magic [8]byte;_,e=io.ReadFull(f,magic[:]);st,se:=f.Stat();f.Close();if e!=nil||se!=nil||!st.Mode().IsRegular()||string(magic[:4])!="GGUF"||magic[4]!=3{return fmt.Errorf("Only GGUF v3 files are supported")}
 report("Verifying model");hash,e:=fullDigest(ctx,path);if e!=nil{return e};dest:=filepath.Join(appDir(),"gguf",hash+".gguf");if _,e=os.Stat(dest);os.IsNotExist(e){if e=copyVerified(ctx,path,dest,func(int64){});e!=nil{return e}}
 h,e:=fullDigest(ctx,dest);if e!=nil||h!=hash{return fmt.Errorf("Model integrity verification failed")}
 m:=ggufModel{name,hash+".gguf",hash,st.Size()};raw,_:=json.Marshal(m);return atomicWrite(filepath.Join(appDir(),"gguf",digest([]byte(name))+".json"),raw)
}
var llamaMu sync.Mutex
var llamaProcess *exec.Cmd
var llamaTree *processTree
var llamaDone chan struct{}
var llamaEndpoint,llamaKey,llamaLoaded string
func stopLlamaLocked(){if llamaProcess!=nil{select{case <-llamaDone:llamaTree.closeAfterExit();default:llamaTree.stop();_ = llamaProcess.Process.Kill();<-llamaDone};llamaProcess=nil;llamaEndpoint="";llamaLoaded=""}}
func stopLlama(){llamaMu.Lock();defer llamaMu.Unlock();stopLlamaLocked()}
func startLlama(ctx context.Context,c Config)error{
 if llamaProcess!=nil&&llamaLoaded==c.Model{select{case <-llamaDone:stopLlamaLocked();default:return nil}};stopLlamaLocked()
 var model ggufModel;for _,m:=range llamaModels(){if m.Name==c.Model{model=m;break}};if model.File==""{return fmt.Errorf("Model unavailable")}
 exe,e:=provisionLlama(ctx,func(int64,int64){});if e!=nil{return e}
 path:=filepath.Join(appDir(),"gguf",model.File);if h,e:=fullDigest(ctx,path);e!=nil||h!=model.Hash{return fmt.Errorf("Model integrity verification failed")}
 ln,e:=net.Listen("tcp4","127.0.0.1:0");if e!=nil{return e};port:=ln.Addr().(*net.TCPAddr).Port;ln.Close();key,e:=newConversationID();if e!=nil{return e}
 cmd:=exec.Command(exe,"--model",path,"--host","127.0.0.1","--port",fmt.Sprint(port),"--api-key",key,"--ctx-size",fmt.Sprint(c.Options.NumCtx),"--n-gpu-layers","0","--no-webui")
 configureOwnedProcess(cmd);cmd.Dir=filepath.Dir(exe);temp:=filepath.Join(appDir(),"temp");if e=os.MkdirAll(temp,0700);e!=nil{return e};cmd.Env=childEnv(map[string]string{"TMPDIR":temp,"TEMP":temp,"TMP":temp,"XDG_CACHE_HOME":filepath.Join(appDir(),"cache"),"HOME":filepath.Join(appDir(),"runtime-home")})
 if e=cmd.Start();e!=nil{return e};tree,e:=ownProcess(cmd);if e!=nil{cmd.Process.Kill();cmd.Wait();return e}
 llamaProcess=cmd;llamaTree=tree;llamaDone=make(chan struct{});done:=llamaDone;go func(){_ = cmd.Wait();close(done)}()
 llamaEndpoint=fmt.Sprintf("http://127.0.0.1:%d",port);llamaKey=key;llamaLoaded=c.Model
 deadline:=time.Now().Add(2*time.Minute);for time.Now().Before(deadline){req,_:=http.NewRequestWithContext(ctx,"GET",llamaEndpoint+"/health",nil);req.Header.Set("Authorization","Bearer "+key);r,e:=localClient.Do(req);if e==nil{r.Body.Close();if r.StatusCode==200{return nil}}
 select{case <-ctx.Done():stopLlamaLocked();return ctx.Err();case <-done:stopLlamaLocked();return fmt.Errorf("llama-server failed to load model; check architecture and chat template compatibility");case <-time.After(200*time.Millisecond):}}
 stopLlamaLocked();return fmt.Errorf("llama-server readiness timeout")
}
func llamaChat(ctx context.Context,c Config,m []Message,onEvent func(ChatEvent))error{
 llamaMu.Lock();defer llamaMu.Unlock();if e:=startLlama(ctx,c);e!=nil{return e}
 for _,message:=range m{if len(message.Images)>0{return fmt.Errorf("Integrated backend requires a supported multimodal projector; use Ollama for this model")}}
 raw,_:=json.Marshal(map[string]any{"messages":m,"stream":true,"max_tokens":c.Options.NumPredict,"temperature":c.Options.Temperature,"top_p":c.Options.TopP})
 req,e:=http.NewRequestWithContext(ctx,"POST",llamaEndpoint+"/v1/chat/completions",bytes.NewReader(raw));if e!=nil{return e};req.Header.Set("Authorization","Bearer "+llamaKey);req.Header.Set("Content-Type","application/json")
 r,e:=localClient.Do(req);if e!=nil{return e};defer r.Body.Close();if r.StatusCode!=200{return fmt.Errorf("llama-server HTTP %d",r.StatusCode)}
 scanner:=bufio.NewScanner(r.Body);scanner.Buffer(make([]byte,4096),2<<20)
 for scanner.Scan(){line:=scanner.Text();if !strings.HasPrefix(line,"data: "){continue};line=strings.TrimPrefix(line,"data: ");if line=="[DONE]"{onEvent(ChatEvent{Done:true});return nil};var v struct{Choices []struct{Delta struct{Content string;Reasoning string `json:"reasoning_content"`}}};if e=json.Unmarshal([]byte(line),&v);e!=nil{return e};for _,choice:=range v.Choices{onEvent(ChatEvent{Message:Message{Role:"assistant",Content:choice.Delta.Content,Thinking:choice.Delta.Reasoning}})}}
 if e=scanner.Err();e!=nil{return e};return io.ErrUnexpectedEOF
}
func llamaAPI(ctx context.Context,method,path string,payload any)(*http.Response,error){
 var result any
 switch path{case "/api/version":result=map[string]string{"version":"llama.cpp "+llamaVersion}
 case "/api/tags","/api/ps":rows:=[]localModel{};for _,m:=range llamaModels(){if path=="/api/ps"&&m.Name!=llamaLoaded{continue};rows=append(rows,localModel{Name:m.Name,Size:m.Size})};result=map[string]any{"models":rows}
 case "/api/show":raw,_:=json.Marshal(payload);var q struct{Model string};json.Unmarshal(raw,&q);found:=false;for _,m:=range llamaModels(){if m.Name==q.Model{found=true}};if !found{return nil,fmt.Errorf("Model unavailable")};result=map[string]any{"capabilities":[]string{"completion"}}
 default:return nil,fmt.Errorf("Operation unavailable for integrated backend; switch to Ollama for this operation")}
 raw,_:=json.Marshal(result);return &http.Response{StatusCode:200,Body:io.NopCloser(bytes.NewReader(raw)),Header:http.Header{}},nil
}
