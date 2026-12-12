//go:build darwin || linux

package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

//go:embed portable.html
var page string

type analysisInput struct {
	Hardware
	Use, Priority, Kind string
}
type session struct {
	sync.Mutex
	busy bool
	candidates []Candidate
	priority, use string
	hardware Hardware
	cfg Config
	hasConfig bool
	cancel context.CancelFunc
	pendingUpdate *updateInfo
}

func runCommand(name string, args ...string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	b, _ := exec.CommandContext(ctx,name,args...).Output()
	return strings.TrimSpace(string(b))
}
func num(s string) float64 { v,_:=strconv.ParseFloat(strings.TrimSpace(s),64);return v }
func portableHardware() Hardware {
	h:=Hardware{CPU:runtime.GOARCH,GPU:"Unknown / shared",Cores:runtime.NumCPU(),Integrated:true}
	dir,_:=os.UserHomeDir()
	if x:=os.Getenv("OLLAMA_MODELS");x!="" {dir=x}
	for dir!="" {
		var s syscall.Statfs_t
		if syscall.Statfs(dir,&s)==nil {h.Disk=float64(s.Bavail)*float64(s.Bsize)/(1<<30);break}
		parent:=filepath.Dir(dir);if parent==dir {break};dir=parent
	}
	if runtime.GOOS=="darwin" {
		h.CPU=runCommand("sysctl","-n","machdep.cpu.brand_string")
		if h.CPU=="" {h.CPU=runtime.GOARCH}
		h.RAM=num(runCommand("sysctl","-n","hw.memsize"))/(1<<30)
		if runtime.GOARCH=="arm64" {h.GPU="Apple Silicon (unified memory)"}
	} else {
		if b,e:=os.ReadFile("/proc/meminfo");e==nil {for _,l:=range strings.Split(string(b),"\n"){
			f:=strings.Fields(l);if len(f)<2{continue}
			switch f[0]{case "MemTotal:":h.RAM=num(f[1])/(1<<20);case "MemAvailable:":h.Available=num(f[1])/(1<<20)}
		}}
		if b,e:=os.ReadFile("/proc/cpuinfo");e==nil {for _,l:=range strings.Split(string(b),"\n"){k,v,ok:=strings.Cut(l,":");if ok&&strings.TrimSpace(k)=="model name"{h.CPU=strings.TrimSpace(v);break}}}
		for _,l:=range strings.Split(runCommand("nvidia-smi","--query-gpu=name,memory.total","--format=csv,noheader,nounits"),"\n"){
			n,v,ok:=strings.Cut(l,",");if ok&&num(v)/1024>h.VRAM{h.GPU=strings.TrimSpace(n);h.VRAM=num(v)/1024;h.Integrated=false}
		}
	}
	return h
}
func portableOllama(ctx context.Context) error {
	if ready(){return nil}
	p,e:=exec.LookPath("ollama")
	if e!=nil {for _,path:=range []string{"/usr/local/bin/ollama","/usr/bin/ollama","/opt/homebrew/bin/ollama","/Applications/Ollama.app/Contents/Resources/ollama"}{if i,err:=os.Stat(path);err==nil&&!i.IsDir(){p=path;break}}}
	if p=="" {return fmt.Errorf("Ollama is missing. Install it from https://ollama.com/download, then retry.")}
	c:=exec.Command(p,"serve")
	for _,v:=range os.Environ(){if !strings.HasPrefix(v,"OLLAMA_HOST="){c.Env=append(c.Env,v)}}
	c.Env=append(c.Env,"OLLAMA_HOST=127.0.0.1:11434")
	if e=c.Start();e!=nil{return e}
	go func(){_ = c.Wait()}()
	for i:=0;i<60;i++{if ready(){return nil};select{case <-ctx.Done():return ctx.Err();case <-time.After(time.Second):}}
	return fmt.Errorf("Ollama did not start on 127.0.0.1:11434")
}
func jsonOut(w http.ResponseWriter,v any){w.Header().Set("Content-Type","application/json");_ = json.NewEncoder(w).Encode(v)}
func problem(w http.ResponseWriter,e error){w.WriteHeader(400);jsonOut(w,map[string]string{"error":normalizeUI(e.Error())})}
func decode(w http.ResponseWriter,r *http.Request,v any)error{return json.NewDecoder(http.MaxBytesReader(w,r.Body,2<<20)).Decode(v)}
func validInput(a analysisInput)bool{
	return a.Available>=0&&a.Available<=a.RAM&&a.RAM>=2&&a.RAM<=4096&&a.VRAM>=0&&a.VRAM<=1024&&a.Disk>0&&a.Disk<=100000&&a.Cores>=1&&a.Cores<=1024&&(!a.Integrated||a.VRAM==0)&&(a.Kind=="Standard"||a.Kind=="Uncensored")&&contains([]string{"Daily use","Coding","Research / reasoning","Creative writing"},a.Use)&&contains([]string{"Balanced","Speed","Capability"},a.Priority)
}
func contains(a []string,v string)bool{for _,x:=range a{if x==v{return true}};return false}
func (s *session) acquire() (context.Context,context.CancelFunc,bool) {
	s.Lock();defer s.Unlock()
	if s.busy{return nil,nil,false}
	ctx,cancel:=context.WithCancel(context.Background());s.busy=true;s.cancel=cancel
	return ctx,func(){cancel();s.Lock();s.busy=false;s.cancel=nil;s.Unlock()},true
}
func stream(w http.ResponseWriter)func(any){
	w.Header().Set("Content-Type","application/x-ndjson");w.Header().Set("X-Accel-Buffering","no")
	enc:=json.NewEncoder(w);return func(v any){_ = enc.Encode(v);if f,ok:=w.(http.Flusher);ok{f.Flush()}}
}
func main(){
	edition="universal"
	if handleUpdateHelper(){return};loadLanguage()
	var b [32]byte;if _,e:=rand.Read(b[:]);e!=nil{panic(e)};token:=hex.EncodeToString(b[:])
	ln,e:=net.Listen("tcp4","127.0.0.1:0");if e!=nil{panic(e)}
	host:=ln.Addr().String()
	s:=&session{}
	if cfg,e:=readSavedConfig();e==nil{s.cfg=cfg;s.hasConfig=true}
	mux:=http.NewServeMux()
	mux.HandleFunc("/",func(w http.ResponseWriter,r *http.Request){
		if r.URL.Path!="/"||r.Method!="GET"{http.NotFound(w,r);return}
		w.Header().Set("Content-Type","text/html; charset=utf-8");_,_=io.WriteString(w,page)
	})
	mux.HandleFunc("/api/preferences",func(w http.ResponseWriter,r *http.Request){
		jsonOut(w,map[string]any{"language":languageID(),"codes":languageCodes,"names":languageNames,"dictionary":dictionaries[currentLanguage.Load()],"version":appVersion,"autoUpdate":!skipAutoUpdate()})
	})
	mux.HandleFunc("/api/language",func(w http.ResponseWriter,r *http.Request){
		var a struct{Language string};if e:=decode(w,r,&a);e!=nil{problem(w,e);return}
		_,done,ok:=s.acquire();if !ok{problem(w,fmt.Errorf("Another operation is running."));return};defer done()
		if e:=saveLanguage(a.Language);e!=nil{problem(w,e);return};loadLanguage();jsonOut(w,map[string]bool{"ok":true})
	})
	mux.HandleFunc("/api/update/check",func(w http.ResponseWriter,r *http.Request){
		ctx,cancel:=context.WithTimeout(r.Context(),15*time.Second);defer cancel()
		u,e:=checkUpdate(ctx);if e!=nil{problem(w,e);return};s.Lock();s.pendingUpdate=u;s.Unlock()
		if u==nil{jsonOut(w,map[string]any{"available":false,"version":appVersion});return}
		jsonOut(w,map[string]any{"available":true,"version":u.Version})
	})
	mux.HandleFunc("/api/update/apply",func(w http.ResponseWriter,r *http.Request){
		var a struct{Chat bool};if e:=decode(w,r,&a);e!=nil{problem(w,e);return}
		ctx,done,ok:=s.acquire();if !ok{problem(w,fmt.Errorf("Another operation is running."));return}
		s.Lock();u:=s.pendingUpdate;s.Unlock()
		q,cancel:=context.WithTimeout(ctx,2*time.Minute);defer cancel()
		if e:=stageUpdate(q,u,a.Chat);e!=nil{done();problem(w,e);return}
		jsonOut(w,map[string]bool{"ok":true});if f,ok:=w.(http.Flusher);ok{f.Flush()}
		// Hold operation lock until this process exits.
		go func(){time.Sleep(500*time.Millisecond);os.Exit(0)}()
	})
	mux.HandleFunc("/api/hardware",func(w http.ResponseWriter,r *http.Request){jsonOut(w,portableHardware())})
	mux.HandleFunc("/api/config",func(w http.ResponseWriter,r *http.Request){s.Lock();defer s.Unlock();jsonOut(w,map[string]any{"configured":s.hasConfig,"model":s.cfg.Model,"think":s.cfg.Think,"supportsThink":supportsThinking(s.cfg),"profile":profileText(s.cfg)})})
	mux.HandleFunc("/api/analyze",func(w http.ResponseWriter,r *http.Request){
		var a analysisInput
		if e:=decode(w,r,&a);e!=nil||!validInput(a){problem(w,fmt.Errorf("Check hardware values and model preferences."));return}
		_,done,ok:=s.acquire();if !ok{problem(w,fmt.Errorf("Another operation is running."));return};defer done()
		s.Lock();s.candidates=nil;s.Unlock()
		send:=stream(w)
		cs,n,total:=verifiedRankType(a.Hardware,a.Use,a.Priority,a.Kind,func(i,n int){if n==0{send(map[string]any{"status":"Discovering additional public GGUF models..."})}else{send(map[string]any{"status":fmt.Sprintf("Checking model metadata: %d / %d",i,n)})}})
		if len(cs)==0 {cs=rankType(a.Hardware,a.Use,a.Priority,a.Kind)}
		// Keep all fitting variants available for selection.
		s.Lock();s.candidates=cs;s.priority=a.Priority;s.use=a.Use;s.hardware=a.Hardware;s.Unlock()
		send(map[string]any{"candidates":cs,"status":fmt.Sprintf("Verified %d/%d repositories; %d candidates shown. Unverified estimates cannot be installed.",n,total,len(cs))})
	})
	mux.HandleFunc("/api/install",func(w http.ResponseWriter,r *http.Request){
		var a struct{Index int;Tag string};if e:=decode(w,r,&a);e!=nil{problem(w,e);return}
		ctx,done,ok:=s.acquire();if !ok{problem(w,fmt.Errorf("Another operation is running."));return};defer done()
		s.Lock();if a.Index<0||a.Index>=len(s.candidates)||!s.candidates[a.Index].Verified||s.candidates[a.Index].Tag()!=a.Tag{s.Unlock();problem(w,fmt.Errorf("Select a live-verified candidate."));return};candidate:=s.candidates[a.Index];cfg:=personalizedConfig(candidate,s.use,s.priority,s.hardware);s.Unlock()
		send:=stream(w);send(map[string]any{"status":"Checking Ollama..."})
		if e:=portableOllama(ctx);e!=nil{send(map[string]any{"error":e.Error()});return}
		modelName=cfg.Model
		var m transferMeter;var largest int64;var digest string
		if !installed(ctx){
			send(map[string]any{"status":"Rechecking selected GGUF metadata..."})
			if e:=recheckCandidate(ctx,candidate);e!=nil{send(map[string]any{"error":e.Error()});return}
			e:=pullResilient(ctx,func(p PullEvent){
				event:=map[string]any{"status":p.Status}
				if p.Total>largest{largest=p.Total;digest=p.Digest;m=transferMeter{}}
				if p.Total>0&&p.Digest==digest{m.sample(time.Now(),p.Completed,p.Total);event["percent"]=pct(p.Completed,p.Total);event["detail"]=bytesText(p.Completed)+" / "+bytesText(p.Total)+" • "+normalizeUI(m.status(time.Now()))}
				send(event)
			})
			if e!=nil{send(map[string]any{"error":normalizeUI(e.Error())});return}
		}
		if !installed(ctx){send(map[string]any{"error":"Model not confirmed by Ollama."});return}
		if e:=os.MkdirAll(appDir(),0700);e!=nil{send(map[string]any{"error":e.Error()});return}
		cfg=inspectInstalled(ctx,cfg)
		if e:=saveConfig(cfg);e!=nil{send(map[string]any{"error":e.Error()});return}
		s.Lock();s.cfg=cfg;s.hasConfig=true;s.Unlock()
		link,linkErr:=installChatShortcut();status:="Installation complete. Chat shortcut: "+link
		if linkErr!=nil{status="Installation complete. Shortcut could not be created: "+linkErr.Error()}
		send(map[string]any{"status":status,"percent":100,"done":true,"model":cfg.Model,"think":cfg.Think,"supportsThink":supportsThinking(cfg),"profile":profileText(cfg)})
	})
	mux.HandleFunc("/api/chat",func(w http.ResponseWriter,r *http.Request){
		var a struct{Messages []Message;Think,CPU bool}
		if e:=decode(w,r,&a);e!=nil||len(a.Messages)==0||len(a.Messages)>101{problem(w,fmt.Errorf("Invalid conversation."));return}
		for _,m:=range a.Messages{if !contains([]string{"user","assistant"},m.Role){problem(w,fmt.Errorf("Invalid role."));return}}
		ctx,done,ok:=s.acquire();if !ok{problem(w,fmt.Errorf("Another operation is running."));return};defer done()
		requestCtx,requestCancel:=context.WithCancel(ctx);defer requestCancel()
		stopRequest:=context.AfterFunc(r.Context(),requestCancel);defer stopRequest()
		ctx=requestCtx
		s.Lock();cfg,configured:=s.cfg,s.hasConfig;s.Unlock()
		if !configured{problem(w,fmt.Errorf("Install a model first."));return}
		cfg.Think=a.Think&&supportsThinking(cfg);if a.CPU{z:=0;cfg.Options.NumGPU=&z}
		send:=stream(w)
		if e:=portableOllama(ctx);e!=nil{send(map[string]any{"error":e.Error()});return}
		e:=chat(ctx,cfg,a.Messages,func(v ChatEvent){send(map[string]any{"content":v.Message.Content,"thinking":v.Message.Thinking,"done":v.Done})})
		if e!=nil{send(map[string]any{"error":normalizeUI(e.Error())})}
	})
	mux.HandleFunc("/api/shortcut",func(w http.ResponseWriter,r *http.Request){
		s.Lock();configured:=s.hasConfig;s.Unlock()
		if !configured{problem(w,fmt.Errorf("Install a model first."));return}
		_,done,ok:=s.acquire();if !ok{problem(w,fmt.Errorf("Another operation is running."));return};defer done()
		link,e:=installChatShortcut();if e!=nil{problem(w,e);return};jsonOut(w,map[string]string{"path":link})
	})
	mux.HandleFunc("/api/export",func(w http.ResponseWriter,r *http.Request){
		var a struct{Text string};if e:=decode(w,r,&a);e!=nil||strings.TrimSpace(a.Text)==""{problem(w,fmt.Errorf("No chat to export."));return}
		path,e:=saveTranscript(a.Text);if e!=nil{problem(w,e);return};jsonOut(w,map[string]string{"path":path})
	})
	mux.HandleFunc("/api/stop",func(w http.ResponseWriter,r *http.Request){s.Lock();if s.cancel!=nil{s.cancel()};s.Unlock();jsonOut(w,map[string]bool{"ok":true})})
	server:=&http.Server{ReadHeaderTimeout:5*time.Second,IdleTimeout:30*time.Second,Handler:http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		w.Header().Set("Cache-Control","no-store");w.Header().Set("Referrer-Policy","no-referrer");w.Header().Set("X-Content-Type-Options","nosniff");w.Header().Set("Content-Security-Policy","default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; img-src 'self' data:; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
		if r.Host!=host{http.Error(w,"Forbidden",403);return}
		if strings.HasPrefix(r.URL.Path,"/api/"){
			if r.Method!="POST"||subtle.ConstantTimeCompare([]byte(r.Header.Get("X-LocalAI-Token")),[]byte(token))!=1{http.Error(w,"Forbidden",403);return}
		}
		mux.ServeHTTP(w,r)
	})}
	url:="http://"+host+"/#"+token
	if contains(os.Args,"--chat"){url="http://"+host+"/?chat=1#"+token}
	fmt.Println(url)
	if !contains(os.Args,"--no-browser"){
		name:="xdg-open";if runtime.GOOS=="darwin"{name="open"}
		if c:=exec.Command(name,url);c.Start()==nil{go func(){_ = c.Wait()}()}
	}
	if e:=server.Serve(ln);e!=nil{fmt.Fprintln(os.Stderr,e)}
}
