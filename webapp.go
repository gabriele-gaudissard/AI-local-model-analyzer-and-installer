package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/hex"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

//go:embed portable.html
var page string
//go:embed chat.html
var chatPage string

type analysisInput struct {
	Hardware
	Use, Priority, Kind string
}
type session struct {
	sync.Mutex
	busy bool
 backgroundModelScan bool
	candidates []Candidate
	priority, use string
	hardware Hardware
	cfg Config
	hasConfig bool
	cancel context.CancelFunc
	pendingUpdate *updateInfo
	closing bool
 historyHostAllowed bool
 historyDestination string
}

func jsonOut(w http.ResponseWriter,v any){if m,ok:=v.(map[string]any);ok{if raw,ok:=m["error"].(string);ok{if detail,exists:=m["technical"].(string);!exists||detail==""{m["technical"]=raw};m["error"]=localizedError(raw)}};w.Header().Set("Content-Type","application/json");_ = json.NewEncoder(w).Encode(v)}
func problem(w http.ResponseWriter,e error){w.Header().Set("Content-Type","application/json");w.WriteHeader(400);jsonOut(w,storageErrorEvent(e))}
func decode(w http.ResponseWriter,r *http.Request,v any)error{return json.NewDecoder(http.MaxBytesReader(w,r.Body,2<<20)).Decode(v)}
func validInput(a analysisInput)bool{
	return a.Available>=0&&a.Available<=a.RAM&&a.RAM>=2&&a.RAM<=4096&&a.VRAM>=0&&a.VRAM<=1024&&a.Disk>0&&a.Disk<=100000&&a.Cores>=1&&a.Cores<=1024&&(!a.Integrated||a.VRAM==0)&&(a.Kind=="Standard"||a.Kind=="Uncensored")&&contains([]string{"Daily use","Coding","Research / reasoning","Creative writing"},a.Use)&&contains([]string{"Balanced","Speed","Capability"},a.Priority)
}
func contains(a []string,v string)bool{for _,x:=range a{if x==v{return true}};return false}
func(s *session)acquire()(context.Context,context.CancelFunc,bool){return s.acquireOperation(false)}
func (s *session) acquireOperation(background bool) (context.Context,context.CancelFunc,bool) {
	s.Lock();defer s.Unlock()
	if s.busy||s.closing{return nil,nil,false};if isolatedStorageRoot()!=""{if e:=verifyPortablePresence();e!=nil{return nil,nil,false}}
	ctx,cancel:=context.WithCancel(context.Background())
 var mutation *os.File
 root:=appDir();if isPortable(){root=portableRoot};q,stop:=context.WithTimeout(ctx,150*time.Millisecond);f,e:=lockStorage(q,filepath.Join(root,"mutation.lock"));stop();if e!=nil{cancel();return nil,nil,false};mutation=f
 s.busy=true;s.backgroundModelScan=background;s.cancel=cancel
 return ctx,func(){cancel();if mutation!=nil{mutation.Close()};s.Lock();s.busy=false;s.backgroundModelScan=false;s.cancel=nil;s.Unlock()},true
}
func stream(w http.ResponseWriter)func(any){
	w.Header().Set("Content-Type","application/x-ndjson");w.Header().Set("X-Accel-Buffering","no")
	enc:=json.NewEncoder(w);return func(v any){if m,ok:=v.(map[string]any);ok{if raw,ok:=m["error"].(string);ok{if detail,exists:=m["technical"].(string);!exists||detail==""{m["technical"]=raw};m["error"]=localizedError(raw)}};_ = enc.Encode(v);if f,ok:=w.(http.Flusher);ok{f.Flush()}}
}
func webMain(chatOnly bool){
 if bootstrapRoot!=""&&chatOnly{fmt.Fprintln(os.Stderr,"Create the Portable Edition before opening Chat");return}
 applicationRole="analyzer";if chatOnly{applicationRole="chat"}
 lock,instancePath,err:=claimInstance(chatOnly);if err!=nil{fmt.Fprintln(os.Stderr,err);return};if lock==nil{return};defer lock.Close();defer os.Remove(instancePath)
 lifecycle:=newLifecycle(time.Now());exit:=make(chan struct{});var once sync.Once
 requestExit:=func(){once.Do(func(){lifecycle.close();close(exit)})}
	var b [32]byte;if _,e:=rand.Read(b[:]);e!=nil{panic(e)};token:=hex.EncodeToString(b[:])
	ln,e:=net.Listen("tcp4","127.0.0.1:0");if e!=nil{panic(e)}
	host:=ln.Addr().String()
	s:=&session{historyHostAllowed:!isPortable(),historyDestination:"local"};if isPortable(){s.historyDestination="usb"};if b,e:=os.ReadFile(filepath.Join(appDir(),"history-destination.txt"));e==nil{p:=strings.TrimSpace(string(b));if contains([]string{"local","usb","ask"},p){s.historyDestination=p}}
	if cfg,e:=readSavedConfig();e==nil{s.cfg=cfg;s.hasConfig=true};if chatOnly{if name:=preferredBackendModel();name!=""{if c,ok:=savedProfile(name);ok{s.cfg=c;s.hasConfig=true}}}
	mux:=http.NewServeMux()
 registerAutomaticUpdates(mux,s,appDir())
 mux.HandleFunc("/api/runtime/release",func(w http.ResponseWriter,r *http.Request){s.Lock();defer s.Unlock();if s.busy{problem(w,fmt.Errorf("Another operation is running."));return};stopLlama();jsonOut(w,map[string]bool{"ok":true})})
 mux.HandleFunc("/api/instance",func(w http.ResponseWriter,r *http.Request){jsonOut(w,map[string]bool{"ok":true})})
 mux.HandleFunc("/api/heartbeat",func(w http.ResponseWriter,r *http.Request){var a struct{Tab string; Closed bool};if e:=decode(w,r,&a);e!=nil||!lifecycle.touch(a.Tab,a.Closed,time.Now()){http.Error(w,"Invalid session",400);return};jsonOut(w,map[string]any{"ok":true,"backend":backendName()})})
 mux.HandleFunc("/api/prepare-removal",func(w http.ResponseWriter,r *http.Request){
 if !isPortable(){problem(w,fmt.Errorf("Portable Edition required"));return}
 var a struct{CancelActive bool};if e:=decode(w,r,&a);e!=nil{problem(w,e);return};if e:=settleSession(r.Context(),s,a.CancelActive);e!=nil{problem(w,e);return}
 if e:=portablePeerRequest(chatOnly,"quit");e!=nil{s.Lock();s.closing=false;s.Unlock();problem(w,e);return}
 jsonOut(w,map[string]bool{"ok":true});if f,ok:=w.(http.Flusher);ok{f.Flush()};requestExit()
 })
 mux.HandleFunc("/api/portable/restore-launcher",func(w http.ResponseWriter,r *http.Request){if !isPortable()||filepath.Base(portableRoot)!=portableInternal{problem(w,fmt.Errorf("Migrate portable layout first"));return};changed,e:=restorePortableLauncher(portableRoot,false);if e!=nil{problem(w,e);return};jsonOut(w,map[string]bool{"Changed":changed})})
 mux.HandleFunc("/api/quit",func(w http.ResponseWriter,r *http.Request){var a struct{CancelActive bool};if r.ContentLength!=0{if e:=decode(w,r,&a);e!=nil{problem(w,e);return}};if e:=settleSession(r.Context(),s,a.CancelActive);e!=nil{problem(w,e);return};jsonOut(w,map[string]bool{"ok":true});if f,ok:=w.(http.Flusher);ok{f.Flush()};requestExit()})
	mux.HandleFunc("/",func(w http.ResponseWriter,r *http.Request){
		if r.URL.Path!="/"||r.Method!="GET"{http.NotFound(w,r);return}
		w.Header().Set("Content-Type","text/html; charset=utf-8");if chatOnly{_,_=io.WriteString(w,chatPage)}else{_,_=io.WriteString(w,page)}
	})
	mux.HandleFunc("/api/preferences",func(w http.ResponseWriter,r *http.Request){
		jsonOut(w,map[string]any{"language":languageID(),"codes":languageCodes,"names":languageNames,"dictionary":dictionaries[currentLanguage.Load()],"version":appVersion,"commit":buildCommit,"autoUpdate":!skipAutoUpdate(),"chatOnly":chatOnly,"bootstrap":bootstrapRoot!="","portable":isPortable(),"legacyLayout":isPortable()&&filepath.Base(portableRoot)!=portableInternal,"portableSetup":contains(os.Args,"--portable-setup"),"portableInfo":contains(os.Args,"--portable-info"),"portableNotice":portableNoticeFor(languageID()),"updateRestored":contains(os.Args,"--update-restored")})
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
		if e:=stageUpdate(q,u,chatOnly);e!=nil{done();if e==errUpdatePrepared{jsonOut(w,map[string]any{"ok":true,"prepared":true,"restartRequired":true});return};problem(w,e);return}
		jsonOut(w,map[string]bool{"ok":true});if f,ok:=w.(http.Flusher);ok{f.Flush()}
		// Hold operation lock until this process exits.
		done();requestExit()
	})
	mux.HandleFunc("/api/open-chat",func(w http.ResponseWriter,r *http.Request){
        _,done,ok:=s.acquire();if !ok{problem(w,fmt.Errorf("Another operation is running."));return};defer done()
        if _,e:=readSavedConfig();e!=nil{problem(w,fmt.Errorf("Install a model first."));return}
        if _,e:=installChatShortcut();e!=nil{problem(w,e);return}
        if e:=startInstalledChat();e!=nil{problem(w,e);return};jsonOut(w,map[string]bool{"ok":true})
    })
    registerModelDiscovery(mux,s);registerModelManager(mux,s);registerSuite(mux,s,chatOnly);registerBackend(mux,s);registerLlamaModels(mux,s);registerModelDeletion(mux,s)
 if !chatOnly{
 registerPortablePreflight(mux,s);registerLayoutMigration(mux,s,chatOnly,requestExit)
 mux.HandleFunc("/api/portable/pick",func(w http.ResponseWriter,r *http.Request){path,e:=pickPortableDirectory();if e!=nil{problem(w,e);return};jsonOut(w,map[string]string{"path":path})})
 mux.HandleFunc("/api/portable/create",func(w http.ResponseWriter,r *http.Request){
 var a struct{Destination string;Migration migrationRequest;AcceptedExperimental bool;InstallSelected bool;Index int;Tag string};if e:=decode(w,r,&a);e!=nil{problem(w,e);return};ctx,done,ok:=s.acquire();if !ok{problem(w,fmt.Errorf("Another operation is running."));return};defer done();send:=stream(w)
 if !a.AcceptedExperimental{send(map[string]any{"error":"Portable experimental notice must be accepted"});return};var selected *portableModelRequest;if a.InstallSelected{s.Lock();if a.Index<0||a.Index>=len(s.candidates)||!s.candidates[a.Index].Verified||s.candidates[a.Index].Tag()!=a.Tag{s.Unlock();send(map[string]any{"error":"Select a live-verified candidate."});return};candidate:=s.candidates[a.Index];selected=&portableModelRequest{candidate,personalizedConfig(candidate,s.use,s.priority,s.hardware)};s.Unlock()};root,e:=installPortableWithModel(ctx,a.Destination,a.Migration,selected,func(v map[string]any){send(v)});if e!=nil{send(map[string]any{"error":e.Error(),"path":root});return};if e=launchPortable(root);e!=nil{send(map[string]any{"error":e.Error(),"path":root});return};send(map[string]any{"done":true,"path":root,"status":"Portable Edition created"})
 })
 }
 var memories *memoryManager;if chatOnly{memories=newMemoryManager();memories.register(mux,s);registerConversations(mux,s,memories);memories.registerCommands(mux,s)}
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
		send:=stream(w)
 if backendName()=="llama.cpp"{if e:=installLlamaCandidate(ctx,candidate,cfg,send);e!=nil{send(map[string]any{"error":e.Error()});return};s.Lock();s.cfg=cfg;s.hasConfig=true;s.Unlock();send(map[string]any{"done":true,"model":cfg.Model,"profile":profileText(cfg),"status":"Installation complete.","percent":100});return}
 send(map[string]any{"status":"Checking Ollama..."})

		if e:=portableOllama(ctx);e!=nil{send(map[string]any{"error":e.Error()});return}
		modelName=cfg.Model
		var m transferMeter;var largest int64;var digest string
		if !installed(ctx){
 if isPortable(){file,e:=resolveLlamaCandidateFile(ctx,candidate);if e!=nil{send(map[string]any{"error":e.Error()});return};if _,e=preflightStorage(portableRoot,uint64(candidate.Size*(1<<30)*1.15),uint64(file.Size),true);e!=nil{send(storageErrorEvent(e));return}}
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
		var a struct{Messages []Message;Think,CPU,Route,Adapt bool;ChatID string;Expected map[string]string}
		if e:=decode(w,r,&a);e!=nil||len(a.Messages)==0||len(a.Messages)>101{problem(w,fmt.Errorf("Invalid conversation."));return}
		for _,m:=range a.Messages{if !contains([]string{"user","assistant"},m.Role){problem(w,fmt.Errorf("Invalid role."));return}}
		ctx,done,ok:=s.acquire();if !ok{problem(w,fmt.Errorf("Another operation is running."));return};defer done()
		if a.ChatID!=""{stores:=currentChatStorage();s.Lock();allowed:=s.historyHostAllowed;s.Unlock();if !allowed{stores.Local=""};state,e:=stores.inspect(a.ChatID);if e!=nil{problem(w,e);return};for _,origin:=range []string{"local","usb"}{if state.Tokens[origin]!=a.Expected[origin]{problem(w,fmt.Errorf("Conversation revision changed; reload before applying changes"));return}}}
        requestCtx,requestCancel:=context.WithCancel(ctx);defer requestCancel()
		stopRequest:=context.AfterFunc(r.Context(),requestCancel);defer stopRequest()
		ctx=requestCtx
		s.Lock();cfg,configured:=s.cfg,s.hasConfig;s.Unlock()
		if !configured{problem(w,fmt.Errorf("Install a model first."));return}
		if !chatOnly{problem(w,fmt.Errorf("Open chat only"));return}
        imageCount:=0;for _,m:=range a.Messages{for _,img:=range m.Images{imageCount++;b,e:=base64.StdEncoding.DecodeString(img);if e!=nil||len(b)>500000||len(b)<8||(!strings.HasPrefix(string(b),"\x89PNG\r\n\x1a\n")&&!strings.HasPrefix(string(b),"\xff\xd8\xff")){problem(w,fmt.Errorf("Invalid image attachment."));return}}}
        if imageCount>2||(imageCount>0&&!cfg.Vision){problem(w,fmt.Errorf("Images require a vision model."));return}
		cfg.Think=a.Think&&supportsThinking(cfg);if a.CPU{z:=0;cfg.Options.NumGPU=&z}
		send:=stream(w)
		if e:=portableOllama(ctx);e!=nil{send(map[string]any{"error":e.Error()});return}
		if a.Route&&imageCount==0{if rows,e:=listEngine(ctx,"/api/tags");e==nil{if name:=routeModel(a.Messages[len(a.Messages)-1].Content,cfg,rows);name!=cfg.Model{cfg=chooseProfile(ctx,name);cfg.Think=a.Think&&supportsThinking(cfg);if a.CPU{z:=0;cfg.Options.NumGPU=&z}}}}
        if e:=checkLocalModel(ctx,cfg.Model);e!=nil{send(map[string]any{"error":e.Error()});return}
        if isPortable()&&a.Adapt{var size int64;if rows,e:=listEngine(ctx,"/api/tags");e==nil{for _,m:=range rows{if m.Name==cfg.Model{size=m.Size;break}}};var warning string;cfg,warning=adaptPortableProfile(cfg,portableHardware(),size);if warning!=""{send(map[string]any{"warning":warning})}}
        send(map[string]any{"model":cfg.Model})
        e:=chat(ctx,cfg,injectMemory(cfg,a.Messages,memories),func(v ChatEvent){send(map[string]any{"warning":v.Warning,"content":v.Message.Content,"thinking":v.Message.Thinking,"done":v.Done,"evalCount":v.EvalCount,"evalDuration":v.EvalDuration})})
		if e!=nil{send(storageErrorEvent(e))}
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
	mux.HandleFunc("/api/stop",func(w http.ResponseWriter,r *http.Request){s.Lock();canceled:=s.cancel!=nil;if s.cancel!=nil{s.cancel()};s.Unlock();jsonOut(w,map[string]bool{"ok":true,"Canceled":canceled})})
	server:=&http.Server{ReadHeaderTimeout:5*time.Second,IdleTimeout:30*time.Second,Handler:http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		w.Header().Set("Cache-Control","no-store");w.Header().Set("Referrer-Policy","no-referrer");w.Header().Set("X-Content-Type-Options","nosniff");w.Header().Set("Content-Security-Policy","default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; img-src 'self' data:; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
		if r.Host!=host{http.Error(w,"Forbidden",403);return}
		if strings.HasPrefix(r.URL.Path,"/api/"){
            if chatOnly&&(r.URL.Path=="/api/analyze"||r.URL.Path=="/api/search"||r.URL.Path=="/api/install"||r.URL.Path=="/api/open-chat"){http.Error(w,"Forbidden",403);return}
            if !chatOnly&&r.URL.Path=="/api/chat"{http.Error(w,"Forbidden",403);return}
			if r.Method!="POST"||subtle.ConstantTimeCompare([]byte(r.Header.Get("X-LocalAI-Token")),[]byte(token))!=1{http.Error(w,"Forbidden",403);return}
		}
		if isolatedStorageRoot()!=""&&r.URL.Path!="/api/quit"&&r.URL.Path!="/api/heartbeat"{if e:=verifyPortablePresence();e!=nil{problem(w,e);return}}
        if portableTrialID()!=""&&strings.HasPrefix(r.URL.Path,"/api/")&&!contains([]string{"/api/instance","/api/heartbeat","/api/quit"},r.URL.Path){if _,e:=os.Stat(filepath.Join(portableRoot,"updates","active.json"));e==nil{w.Header().Set("Content-Type","application/json");w.WriteHeader(503);jsonOut(w,map[string]any{"error":"Update startup verification is in progress"});return}}
        if !standardTrialAllows(r){w.Header().Set("Content-Type","application/json");w.WriteHeader(503);jsonOut(w,map[string]any{"error":"Update startup verification is in progress"});return}
        mux.ServeHTTP(w,r)
	})}
	url:="http://"+host+"/#"+token
	if chatOnly{url="http://"+host+"/?chat=1#"+token}
	binfo,_:=json.Marshal(instanceInfo{URL:"http://"+host+"/",Token:token});if e:=atomicWrite(instancePath,binfo);e!=nil{ln.Close();fmt.Fprintln(os.Stderr,e);return}
	if e:=acknowledgePortableTrial();e!=nil{ln.Close();fmt.Fprintln(os.Stderr,e);return}
 if e:=acknowledgeStandardTrial();e!=nil{ln.Close();fmt.Fprintln(os.Stderr,e);return}
 stopUpdates:=startAutomaticUpdateWorker(appDir());defer stopUpdates()
 stopDiscovery:=startModelDiscoveryWorker(s);defer stopDiscovery()
 fmt.Println(url)
	if !contains(os.Args,"--no-browser"){
		_ = launchBrowser(url)
	}
	go func(){ticker:=time.NewTicker(time.Second);defer ticker.Stop();lastTick:=time.Now();for {select{case <-exit:return;case <-ticker.C:now:=time.Now();if now.Sub(lastTick)>30*time.Second{lifecycle.resumeAfterPause(now)};lastTick=now;if isolatedStorageRoot()!=""&&verifyPortablePresence()!=nil{requestExit();return};if lifecycle.scheduleClose(now){requestExit();return}}}}()
 shutdownDone:=make(chan struct{})
 go func(){defer close(shutdownDone);<-exit;stopUpdates();s.Lock();s.closing=true;if s.cancel!=nil{s.cancel()};s.Unlock();ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second);defer cancel();_ = server.Shutdown(ctx);_ = server.Close()}()
 if e:=server.Serve(ln);e!=nil&&e!=http.ErrServerClosed{fmt.Fprintln(os.Stderr,e);requestExit()}
 <-shutdownDone
 localClient.CloseIdleConnections();stopPortableRuntime();stopLlama()
}
