package main

import(
 "context"
 "os"
 "sync"
 "time"
 "unsafe"
)
var hLang,hUpdate,hAutomaticUpdate uintptr
var nativeUpdates struct{
 sync.Mutex
 busy,manual,ready,staged bool
 info *updateInfo
 err error
}
func createPreferences(wizard bool){
 if wizard{hLang=add("COMBOBOX","",wsTab|wsVScroll|3,0,410);hUpdate=add("BUTTON","Check for updates",wsTab,0,411)}else{hLang=child("COMBOBOX","",wsTab|wsVScroll|3,0,410);hUpdate=child("BUTTON","Check for updates",wsTab,0,411)}
 if wizard{hAutomaticUpdate=add("BUTTON","Automatic updates",wsTab,0,412)}else{hAutomaticUpdate=child("BUTTON","Automatic updates",wsTab,0,412)}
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
 if staged{if e==nil{destroy.Call(window);return};if e==errUpdatePrepared{dialog(translateUI(errUpdatePrepared.Error()),0x40);return};dialog("Update failed.\n"+e.Error(),0x30);return}
 if e!=nil{if manual{dialog("Update check failed.\n"+e.Error(),0x30)};return}
 if u==nil{if manual{dialog("You have the latest version.",0x40)};return}
 if dialog("Update available: "+u.Version+"\r\nInstall update and restart?\r\nCurrent conversation and analysis will be closed.",0x24)!=6{return}
 nativeUpdates.Lock();nativeUpdates.busy=true;nativeUpdates.staged=true;nativeUpdates.Unlock()
 go func(){ctx,cancel:=context.WithTimeout(context.Background(),2*time.Minute);defer cancel();e:=stageUpdate(ctx,u,modeChat);nativeUpdates.Lock();nativeUpdates.err=e;nativeUpdates.busy=false;nativeUpdates.ready=true;nativeUpdates.Unlock()}()
}
func preferenceCommand(w uintptr)bool{
 id:=w&0xffff
 if id!=410&&id!=411&&id!=412{return false}
 if !nativeIdle()||updateInProgress(){return true}
 if id==412&&w>>16==0{nativeAutomaticUpdateMenu();return true}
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

func nativeAutomaticUpdateMenu(){
 p,e:=readAutomaticUpdatePolicy(appDir());if e!=nil{dialog(localizedError(e.Error()),0x30);return}
 menu,_,_:=user32.NewProc("CreatePopupMenu").Call();if menu==0{return};defer user32.NewProc("DestroyMenu").Call(menu)
 appendItem:=user32.NewProc("AppendMenuW")
 for _,item:=range []struct{id uintptr;label string;checked bool}{{1001,"Automatically check for stable updates",p.Enabled},{1002,"Automatically download verified updates",p.Download}}{flags:=uintptr(0);if item.checked{flags=8};appendItem.Call(menu,flags,item.id,uintptr(unsafe.Pointer(u16(translateUI(item.label)))))}
 appendItem.Call(menu,2,1003,uintptr(unsafe.Pointer(u16(translateUI("Installed version")+": "+appVersion))))
 var bounds rect;user32.NewProc("GetWindowRect").Call(hAutomaticUpdate,uintptr(unsafe.Pointer(&bounds)))
 choice,_,_:=user32.NewProc("TrackPopupMenu").Call(menu,0x100|2,uintptr(bounds.L),uintptr(bounds.B),0,window,0)
 switch choice{case 1001:p.Enabled=!p.Enabled;case 1002:p.Download=!p.Download;default:return}
 if e=saveAutomaticUpdatePolicy(appDir(),p);e!=nil{dialog(localizedError(e.Error()),0x30)}
}
