//go:build windows
package main
import("path/filepath";"syscall";"time";"unsafe")
func nativeAnalyzerInstance()(func(),bool){
 // Reuse an already running browser advisor for this same storage environment.
 if existingInstance(filepath.Join(appDir(),"sessions","analyzer.json"),false){return func(){},false}
 create:=kernelJob.NewProc("CreateMutexW");name,_:=syscall.UTF16PtrFromString("Local\\LocalAI-Analyzer-"+digest([]byte(appDir())))
 handle,_,last:=create.Call(0,0,uintptr(unsafe.Pointer(name)));if handle==0{return func(){},false}
 if last==syscall.Errno(183){syscall.CloseHandle(syscall.Handle(handle));find:=user32.NewProc("FindWindowW");foreground:=user32.NewProc("SetForegroundWindow");title:=u16(translateUI("Local AI Analyzer | Standard Edition"));for i:=0;i<30;i++{h,_,_:=find.Call(0,uintptr(unsafe.Pointer(title)));if h!=0{show.Call(h,9);foreground.Call(h);break};time.Sleep(100*time.Millisecond)};return func(){},false}
 return func(){syscall.CloseHandle(syscall.Handle(handle))},true
}
