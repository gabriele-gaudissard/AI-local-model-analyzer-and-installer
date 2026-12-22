package main
import("context";"fmt";"net";"os";"os/exec";"path/filepath";"sync";"time")
// Process ownership is restricted to the broker; the UI processes use leases.
var runtimeMu sync.Mutex
var runtimeProcess *exec.Cmd
var runtimeTree *processTree
var runtimeDone chan struct{}
var runtimeLock *os.File
func startOwnedRuntime(ctx context.Context)error{
 runtimeMu.Lock();defer runtimeMu.Unlock()
 if e:=verifyPortablePresence();e!=nil{return e}
 if runtimeProcess!=nil{select{case <-runtimeDone:stopPortableRuntimeLocked();default:if ready(){return nil};return fmt.Errorf("Portable runtime is not responding")}}
 q,cancel:=context.WithTimeout(ctx,750*time.Millisecond);defer cancel()
 lock,e:=lockStorage(q,filepath.Join(portableRoot,"runtime","engine.lock"));if e!=nil{return fmt.Errorf("Portable runtime is in use by another application")}
 exe:=bundledOllama();if st,e:=os.Stat(exe);e!=nil||!st.Mode().IsRegular(){lock.Close();return fmt.Errorf("Bundled Ollama runtime is missing for %s",platformKey())}
 for _,d:=range []string{"models","cache","temp","logs","runtime-home"}{if e:=os.MkdirAll(filepath.Join(portableRoot,d),0700);e!=nil{lock.Close();return e}}
 ln,e:=net.Listen("tcp4","127.0.0.1:0");if e!=nil{lock.Close();return e};addr:=ln.Addr().String();ln.Close()
 home:=filepath.Join(portableRoot,"runtime-home");temp:=filepath.Join(portableRoot,"temp");cache:=filepath.Join(portableRoot,"cache")
 c:=exec.Command(exe,"serve");configureOwnedProcess(c);c.Dir=filepath.Dir(exe)
 c.Env=childEnv(map[string]string{"OLLAMA_HOST":addr,"OLLAMA_MODELS":portableModels(),"OLLAMA_NO_CLOUD":"1","HOME":home,"USERPROFILE":home,"LOCALAPPDATA":home,"APPDATA":home,"XDG_CACHE_HOME":cache,"XDG_CONFIG_HOME":home,"XDG_DATA_HOME":home,"TEMP":temp,"TMP":temp,"TMPDIR":temp})
 log,e:=os.OpenFile(filepath.Join(portableRoot,"logs","ollama.log"),os.O_CREATE|os.O_APPEND|os.O_WRONLY,0600);if e!=nil{lock.Close();return e};c.Stdout=log;c.Stderr=log
 if e=c.Start();e!=nil{log.Close();lock.Close();return e};tree,e:=ownProcess(c);if e!=nil{_ = c.Process.Kill();_ = c.Wait();log.Close();lock.Close();setEngineURL("");return e};runtimeTree=tree;runtimeProcess=c;runtimeLock=lock;runtimeDone=make(chan struct{});done:=runtimeDone;setEngineURL("http://"+addr)
 go func(){_ = c.Wait();_ = log.Close();close(done)}()
 deadline:=time.Now().Add(time.Minute)
 for time.Now().Before(deadline){select{case <-ctx.Done():stopPortableRuntimeLocked();return ctx.Err();case <-done:stopPortableRuntimeLocked();return fmt.Errorf("Portable runtime exited; inspect portable logs");case <-time.After(200*time.Millisecond):if ready(){return nil}}}
 stopPortableRuntimeLocked();return fmt.Errorf("Portable runtime is not responding")
}
func stopPortableRuntimeLocked(){if runtimeProcess!=nil{select{case <-runtimeDone:runtimeTree.closeAfterExit();default:runtimeTree.stop();_ = runtimeProcess.Process.Kill();<-runtimeDone};runtimeProcess=nil;runtimeTree=nil};if runtimeLock!=nil{_ = runtimeLock.Close();runtimeLock=nil};setEngineURL("")}
func stopOwnedRuntime(){runtimeMu.Lock();defer runtimeMu.Unlock();if isPortable(){stopPortableRuntimeLocked()}}
