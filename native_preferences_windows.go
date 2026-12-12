package main

import(
 "context"
 "os"
 "sync"
 "time"
 "unsafe"
)
var hLang,hUpdate uintptr
var nativeUpdates struct{
 sync.Mutex
 busy,manual,ready,staged bool
 info *updateInfo
 err error
}
func createPreferences(wizard bool){
 if wizard{hLang=add("COMBOBOX","",wsTab|wsVScroll|3,0,410);hUpdate=add("BUTTON","Check for updates",wsTab,0,411)}else{hLang=child("COMBOBOX","",wsTab|wsVScroll|3,0,410);hUpdate=child("BUTTON","Check for updates",wsTab,0,411)}
 for _,s:=range languageNames{send.Call(hLang,0x143,0,uintptr(unsafe.Pointer(u16(s))))}
 send.Call(hLang,0x14e,uintptr(currentLanguage.Load()),0)
}
func nativeIdle()bool{
 mu.Lock();defer mu.Unlock()
 if wizardMode{return !work.busy}
 return modeChat&&!chatState.busy
}
func updateInProgress()bool{nativeUpdates.Lock();defer nativeUpdates.Unlock();return nativeUpdates.busy}
func nativeInstallingUpdate()bool{nativeUpdates.Lock();defer nativeUpdates.Unlock();return nativeUpdates.staged&&(nativeUpdates.busy||nativeUpdates.ready)}
func startNativeCheck(manual bool){
 nativeUpdates.Lock()
 if nativeUpdates.busy{nativeUpdates.Unlock();return}
 nativeUpdates.busy=true;nativeUpdates.manual=manual;nativeUpdates.ready=false;nativeUpdates.staged=false;nativeUpdates.err=nil
 nativeUpdates.Unlock()
 go func(){ctx,cancel:=context.WithTimeout(context.Background(),15*time.Second);defer cancel();u,e:=checkUpdate(ctx);nativeUpdates.Lock();nativeUpdates.info=u;nativeUpdates.err=e;nativeUpdates.busy=false;nativeUpdates.ready=true;nativeUpdates.Unlock()}()
}
func nativeUpdateTick(){
 idle:=nativeIdle()
 nativeUpdates.Lock();busy,ready,staged,manual,u,e:=nativeUpdates.busy,nativeUpdates.ready,nativeUpdates.staged,nativeUpdates.manual,nativeUpdates.info,nativeUpdates.err
 if ready&&idle{nativeUpdates.ready=false}
 nativeUpdates.Unlock()
 if hLang!=0{active(hLang,idle&&!busy)}
 if hUpdate!=0{active(hUpdate,idle&&!busy);if busy{if staged{changedText(hUpdate,"Downloading update...")}else{changedText(hUpdate,"Checking for updates...")}}else{changedText(hUpdate,"Check for updates")}}
 if busy&&idle&&staged{if wizardMode{for _,h:=range []uintptr{wDetect,wAnalyze,wInstall,wInstallSelected,wChoice}{active(h,false)}}else if modeChat{active(hSend,false);active(hNew,false)};return}
 if !ready||!idle{return}
 if staged{if e==nil{destroy.Call(window);return};dialog("Update failed.\n"+e.Error(),0x30);return}
 if e!=nil{if manual{dialog("Update check failed.\n"+e.Error(),0x30)};return}
 if u==nil{if manual{dialog("You have the latest version.",0x40)};return}
 if dialog("Update available: "+u.Version+"\r\nInstall update and restart?\r\nCurrent conversation and analysis will be closed.",0x24)!=6{return}
 nativeUpdates.Lock();nativeUpdates.busy=true;nativeUpdates.staged=true;nativeUpdates.Unlock()
 go func(){ctx,cancel:=context.WithTimeout(context.Background(),2*time.Minute);defer cancel();e:=stageUpdate(ctx,u,modeChat);nativeUpdates.Lock();nativeUpdates.err=e;nativeUpdates.busy=false;nativeUpdates.ready=true;nativeUpdates.Unlock()}()
}
func preferenceCommand(w uintptr)bool{
 id:=w&0xffff
 if id!=410&&id!=411{return false}
 if !nativeIdle()||updateInProgress(){return true}
 if id==411&&w>>16==0{startNativeCheck(true);return true}
 if id==410&&w>>16==1{
  n,_,_:=send.Call(hLang,0x147,0,0);if n>=uintptr(len(languageCodes))||int32(n)==currentLanguage.Load(){return true}
  if dialog("Restart to apply language?\r\nCurrent conversation and analysis will be closed.",0x24)!=6{send.Call(hLang,0x14e,uintptr(currentLanguage.Load()),0);return true}
  if e:=saveLanguage(languageCodes[n]);e!=nil{dialog("Could not save language.\r\n"+e.Error(),0x30);send.Call(hLang,0x14e,uintptr(currentLanguage.Load()),0);return true}
  exe,e:=os.Executable();if e==nil{args:=[]string{"--skip-update"};if modeChat{args=append([]string{"--chat"},args...)};c:=hidden(exe,args...);e=c.Start();if e==nil{_ = c.Process.Release();destroy.Call(window);return true}}
  dialog("Cannot restart application.",0x30);send.Call(hLang,0x14e,uintptr(currentLanguage.Load()),0)
 }
 return true
}
