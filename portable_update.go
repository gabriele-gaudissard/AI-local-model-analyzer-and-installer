package main

import(
 "context";"encoding/json";"fmt";"os";"os/exec";"path/filepath";"strings";"time"
)

const memorySchema=4
const conversationSchema=1
type portableUpdateManifest struct{
 Version string
 MemorySchema,ConversationSchema,ConfigSchema int
 UpdateProtocol,MemoryDeletionSchema int
 Assets map[string]struct{Asset,Hash string;Size int64}
}
type updateSnapshotFile struct{Path,Hash string;Mode uint32;Size int64}
type portableUpdateState struct{
 Schema int
 ID,InstallationID,Version,Target,OldHash,NewHash,Phase,Error,TrialToken string
 MemorySchema,ConversationSchema int
 Chat bool
 Files []updateSnapshotFile;Shell []shellSnapshot
}
func portableUpdateDir(id string)string{return filepath.Join(portableRoot,"updates",id)}
func updateStatePath(id string)string{return filepath.Join(portableUpdateDir(id),"state.json")}
func savePortableUpdate(s portableUpdateState)error{raw,_:=json.MarshalIndent(s,"","  ");return atomicWrite(updateStatePath(s.ID),raw)}
func readPortableUpdate(id string)(portableUpdateState,error){
 var s portableUpdateState;if !conversationID.MatchString(id){return s,fmt.Errorf("Invalid portable update ID")};raw,e:=readUpdateJournal(updateStatePath(id),16<<20);if e!=nil{return s,e}
 if len(raw)>16<<20||json.Unmarshal(raw,&s)!=nil||s.Schema!=1||s.ID!=id||s.InstallationID!=portableIdentity||s.MemorySchema!=memorySchema||s.ConversationSchema!=conversationSchema||s.Target!=filepath.ToSlash(relativePortableExecutable())||!hashPattern.MatchString(s.OldHash)||!hashPattern.MatchString(s.NewHash){return s,fmt.Errorf("Invalid portable update state")};return s,nil
}
func relativePortableExecutable()string{p,_:=filepath.Rel(portableRoot,portableExecutable(portableRoot));return p}
func excludedSnapshotPath(rel string)bool{
 first:=strings.Split(filepath.ToSlash(rel),"/")[0]
 return contains([]string{"runtime","gguf","downloads","cache","temp","logs","sessions","automatic-updates"},first)||strings.HasSuffix(rel,".lock")
}
func snapshotPortableData(ctx context.Context,s *portableUpdateState)error{
 data:=filepath.Join(portableRoot,"data");stage:=filepath.Join(portableUpdateDir(s.ID),"snapshot")
 s.Files=nil;if e:=snapshotPortableShell(ctx,s);e!=nil{return e}
 e:=filepath.WalkDir(data,func(path string,d os.DirEntry,e error)error{
  if e!=nil{return e};rel,e:=filepath.Rel(data,path);if e!=nil{return e};if rel=="."{return nil}
  if excludedSnapshotPath(rel){if d.IsDir(){return filepath.SkipDir};return nil};if d.IsDir(){return nil}
  src,st,e:=regularBelow(data,rel);if e!=nil{return e};if st.Size()>256<<20{return fmt.Errorf("Update data snapshot file exceeds limit")}
  free,_,e:=portableDisk(portableRoot);if e!=nil||free<uint64(st.Size())+64<<20{return fmt.Errorf("Insufficient storage for update snapshot")}
  hash,e:=fullDigest(ctx,src);if e!=nil{return e}
  if e=copyVerified(ctx,src,filepath.Join(stage,rel),func(int64){});e!=nil{return e}
  if got,e:=fullDigest(ctx,filepath.Join(stage,rel));e!=nil||got!=hash{return fmt.Errorf("Update snapshot verification failed")}
  s.Files=append(s.Files,updateSnapshotFile{filepath.ToSlash(rel),hash,uint32(st.Mode().Perm()),st.Size()});return nil
 });if e!=nil{return e};s.Phase="snapshot-ready";return savePortableUpdate(*s)
}
func restorePortableData(ctx context.Context,s portableUpdateState)error{
 data:=filepath.Join(portableRoot,"data");snapshot:=filepath.Join(portableUpdateDir(s.ID),"snapshot");known:=map[string]bool{}
 // Verify the whole backup before changing current data.
 for _,f:=range s.Files{src,st,e:=regularBelow(snapshot,filepath.FromSlash(f.Path));if e!=nil||st.Size()!=f.Size{return fmt.Errorf("Update backup is incomplete")};h,e:=fullDigest(ctx,src);if e!=nil||h!=f.Hash{return fmt.Errorf("Update backup is corrupt")};known[filepath.Clean(filepath.FromSlash(f.Path))]=true}
 if e:=filepath.WalkDir(data,func(path string,d os.DirEntry,e error)error{if e!=nil{return e};rel,e:=filepath.Rel(data,path);if e!=nil{return e};if rel=="."{return nil};if excludedSnapshotPath(rel){if d.IsDir(){return filepath.SkipDir};return nil};if d.IsDir(){return nil};if !known[rel]{st,e:=os.Lstat(path);if e!=nil||!st.Mode().IsRegular(){return fmt.Errorf("Unsafe file during rollback")};return os.Remove(path)};return nil});e!=nil{return e}
 for _,f:=range s.Files{if e:=copyVerified(ctx,filepath.Join(snapshot,filepath.FromSlash(f.Path)),filepath.Join(data,filepath.FromSlash(f.Path)),func(int64){});e!=nil{return e}}
 return nil
}
func checkPortableUpdateCompatibility(raw []byte,version string)(portableUpdateManifest,error){
 var m portableUpdateManifest;if json.Unmarshal(raw,&m)!=nil||canonicalVersion(m.Version)==""||canonicalVersion(m.Version)!=canonicalVersion(version)||m.MemorySchema!=memorySchema||m.ConversationSchema!=conversationSchema||m.ConfigSchema!=0&&m.ConfigSchema!=profileSchema{return m,fmt.Errorf("Update data schemas are incompatible")}
 a,ok:=m.Assets[platformKey()];if !ok||a.Asset!=updateAsset()||!hashPattern.MatchString(a.Hash)||a.Size<1||a.Size>maxUpdateSize{return m,fmt.Errorf("Portable update asset unavailable")};return m,nil
}
func stagePortableUpdate(ctx context.Context,u *updateInfo,chat bool)error{
 if u==nil||!newer(u.Version,appVersion){return fmt.Errorf("Invalid update metadata")};if e:=verifyPortablePresence();e!=nil{return e}
 // Prevent simultaneous update coordinators. Downloaded partial files live on the drive.
 gate,e:=lockStorage(ctx,filepath.Join(portableRoot,"updates","stage.lock"));if e!=nil{return e};defer gate.Close()
 if raw,e:=os.ReadFile(filepath.Join(portableRoot,"updates","active.json"));e==nil&&len(raw)>0{return fmt.Errorf("A portable update needs recovery before another update")}
 manifest,e:=updateRead(ctx,updateURL(u.Tag,"UPDATE-MANIFEST.json"),1<<20);if e!=nil{return e};m,e:=checkPortableUpdateCompatibility(manifest,u.Version);if e!=nil{return e};a:=m.Assets[platformKey()];if a.Hash!=u.Hash||a.Size!=u.Size{return fmt.Errorf("Update manifest does not match release checksums")}
 id:=digest([]byte(portableIdentity+u.Hash+u.Version))[:32];dir:=portableUpdateDir(id);if e=os.MkdirAll(dir,0700);e!=nil{return e}
 target:=portableExecutable(portableRoot);old,e:=fileDigest(target);if e!=nil{return e}
 candidate:=filepath.Join(dir,"candidate");if e=downloadVerified(ctx,updateURL(u.Tag,a.Asset),candidate,a.Hash,a.Size,func(int64,int64){});e!=nil{return e};if !isAppBinary(candidate){return fmt.Errorf("Update is not the expected application")};if e=os.Chmod(candidate,0700);e!=nil{return e}
 helper:=filepath.Join(dir,"updater");if strings.HasSuffix(target,".exe"){helper+=".exe"};if e=copyVerified(ctx,target,helper,func(int64){});e!=nil{return e}
 token,e:=newConversationID();if e!=nil{return e}
 state:=portableUpdateState{Schema:1,ID:id,InstallationID:portableIdentity,Version:canonicalVersion(m.Version),Target:filepath.ToSlash(relativePortableExecutable()),OldHash:old,NewHash:a.Hash,Phase:"prepared",MemorySchema:memorySchema,ConversationSchema:conversationSchema,Chat:chat,TrialToken:token}
 if e=savePortableUpdate(state);e!=nil{return e};if e=createUpdateMarker(ctx,filepath.Join(portableRoot,"updates","active.json"),id);e!=nil{return e}
 if e=portablePeerRequest(chat,"quit");e!=nil{return e}
 c:=exec.Command(helper,"--portable-apply",id);configureUpdateProcess(c);if e=c.Start();e!=nil{return e};return c.Process.Release()
}
func waitUpdateSessions(ctx context.Context)([]*os.File,error){
 held:=[]*os.File{};for _,role:=range []string{"analyzer","chat"}{f,e:=lockStorage(ctx,filepath.Join(appDir(),"sessions",role+".lock"));if e!=nil{for _,p:=range held{p.Close()};return nil,e};held=append(held,f)};return held,nil
}
func portableUpdateHealthy(ctx context.Context,s portableUpdateState)error{
 raw,e:=os.ReadFile(filepath.Join(portableUpdateDir(s.ID),"healthy.json"));if e!=nil{return e}
 var h struct{Token,Version,Hash string};if json.Unmarshal(raw,&h)!=nil||h.Token!=s.TrialToken||canonicalVersion(h.Version)!=canonicalVersion(s.Version)||h.Hash!=s.NewHash{return fmt.Errorf("Invalid update health acknowledgement")};return nil
}
func replaceUpdateFile(ctx context.Context,source,target,expected string)error{
 for i:=0;i<60;i++{if e:=ctx.Err();e!=nil{return e};if h,e:=fileDigest(target);e==nil&&h!=expected{return fmt.Errorf("Update target changed unexpectedly")}
  // Keep the candidate and previous version intact for repeated recovery.
  stage:=target+".update-new";if e:=copyVerified(ctx,source,stage,func(int64){});e!=nil{return e};if e:=os.Rename(stage,target);e==nil{return nil}
  time.Sleep(250*time.Millisecond)
 };return fmt.Errorf("Could not replace the application executable")
}
func runPortableUpdate(id string,recovery bool)error{
 ctx,cancel:=context.WithTimeout(context.Background(),3*time.Minute);defer cancel()
 gate,e:=lockStorage(ctx,filepath.Join(portableRoot,"updates","operation.lock"));if e!=nil{return e};defer gate.Close()
 s,e:=readPortableUpdate(id);if e!=nil{return e};if s.Phase=="committed"||s.Phase=="rolled-back"{return clearUpdateMarker(ctx,filepath.Join(portableRoot,"updates","active.json"),id)}
 // Freeze every participating application writer before snapshot/replacement.
 mutate,e:=lockStorage(ctx,filepath.Join(portableRoot,"mutation.lock"));if e!=nil{return e};defer mutate.Close()
 sessions,e:=waitUpdateSessions(ctx);if e!=nil{return e};defer func(){for _,f:=range sessions{f.Close()}}()
 target:=filepath.Join(portableRoot,filepath.FromSlash(s.Target));dir:=portableUpdateDir(id);previous:=filepath.Join(dir,"previous")
 rollback:=func(cause error)error{
  if s.Phase!="prepared"{if e:=restorePortableData(ctx,s);e!=nil{return fmt.Errorf("Rollback data recovery failed: %w (original: %v)",e,cause)}
   h,e:=fileDigest(previous);if e!=nil||h!=s.OldHash{return fmt.Errorf("Rollback executable missing or corrupt")};current,_:=fileDigest(target);if current!=s.OldHash{if e=replaceUpdateFile(ctx,previous,target,current);e!=nil{return e}}}
  if e=restorePortableShellSnapshot(ctx,s);e!=nil{return e};s.Phase="rolled-back";s.Error=cause.Error();if e:=savePortableUpdate(s);e!=nil{return e};if e:=recordAutomaticActivation(appDir(),s.NewHash,"rolled-back",s.Error);e!=nil{return e};return clearUpdateMarker(ctx,filepath.Join(portableRoot,"updates","active.json"),id)
 }
 if recovery{return rollback(fmt.Errorf("Interrupted portable update recovered"))}
 if s.Phase!="prepared"{return rollback(fmt.Errorf("Interrupted portable update recovered"))}
 if h,e:=fileDigest(target);e!=nil||h!=s.OldHash{return fmt.Errorf("Application changed before update")}
 if hash,e:=fileDigest(filepath.Join(dir,"candidate"));e!=nil||hash!=s.NewHash||!isAppBinary(filepath.Join(dir,"candidate")){return fmt.Errorf("Portable candidate integrity check failed")};if e=copyVerified(ctx,target,previous,func(int64){});e!=nil{return e}
 if e=snapshotPortableData(ctx,&s);e!=nil{return e}
 s.Phase="replacing";if e=savePortableUpdate(s);e!=nil{return e};if e=replaceUpdateFile(ctx,filepath.Join(dir,"candidate"),target,s.OldHash);e!=nil{return rollback(e)}
 s.Phase="trial";if e=savePortableUpdate(s);e!=nil{return e}
 for _,f:=range sessions{f.Close()};sessions=nil
 args:=[]string{"--no-browser","--skip-update","--portable-trial",id};if s.Chat{args=append(args,"--chat")}else{args=append(args,"--web-advisor")}
 trial:=exec.Command(target,args...);configureUpdateProcess(trial);if e=trial.Start();e!=nil{return rollback(e)}
 done:=make(chan error,1);go func(){done<-trial.Wait()}()
 healthy:=false;deadline:=time.Now().Add(30*time.Second)
 for time.Now().Before(deadline){if portableUpdateHealthy(ctx,s)==nil{healthy=true;break};select{case <-done:deadline=time.Now();case <-time.After(100*time.Millisecond):}}
 if !healthy{_ = trial.Process.Kill();select{case <-done:case <-time.After(5*time.Second):};sessions,e=waitUpdateSessions(ctx);if e!=nil{return e};return rollback(fmt.Errorf("New application failed startup health check"))}
 if e=writePortableShell(portableRoot,portableIdentity,s.Version);e!=nil{_ = trial.Process.Kill();select{case <-done:case <-time.After(5*time.Second):};sessions,e=waitUpdateSessions(ctx);if e!=nil{return e};return rollback(fmt.Errorf("Portable launcher update failed"))}
 s.Phase="committed";if e=savePortableUpdate(s);e!=nil{_ = trial.Process.Kill();return e}
 if e=recordAutomaticActivation(appDir(),s.NewHash,"committed","");e!=nil{_ = trial.Process.Kill();return e}
 if e=clearUpdateMarker(ctx,filepath.Join(portableRoot,"updates","active.json"),id);e!=nil{return e}
 // The trial server becomes the live session after the maintenance lock is released.
 _ = existingInstance(filepath.Join(appDir(),"sessions",map[bool]string{true:"chat.json",false:"analyzer.json"}[s.Chat]),s.Chat)
 return nil
}
func portableTrialID()string{for i,a:=range os.Args{if a=="--portable-trial"&&i+1<len(os.Args){return os.Args[i+1]}};return ""}
func acknowledgePortableTrial()error{
 id:=portableTrialID();if id==""{return nil};s,e:=readPortableUpdate(id);if e!=nil{return e};if s.Phase!="trial"||canonicalVersion(s.Version)!=canonicalVersion(appVersion){return fmt.Errorf("Invalid portable trial version")}
 if e=validatePortableData();e!=nil{return e};exe,e:=os.Executable();if e!=nil{return e};hash,e:=fileDigest(exe);if e!=nil||hash!=s.NewHash{return fmt.Errorf("Portable trial executable changed")}
 raw,_:=json.Marshal(map[string]string{"Token":s.TrialToken,"Version":appVersion,"Hash":hash});return atomicWrite(filepath.Join(portableUpdateDir(id),"healthy.json"),raw)
}
func validatePortableData()error{
 for _,sub:=range []string{"profiles","recommended"}{e:=filepath.WalkDir(filepath.Join(appDir(),sub),func(path string,d os.DirEntry,e error)error{if os.IsNotExist(e){return nil};if e!=nil{return e};if d.IsDir(){if d.Name()=="backups"{return filepath.SkipDir};return nil};if !strings.HasSuffix(path,".json"){return nil};raw,e:=os.ReadFile(path);if e!=nil{return e};var c Config;if len(raw)>2<<20||json.Unmarshal(raw,&c)!=nil||c.Schema>profileSchema||!validOptions(c.Options){return fmt.Errorf("Invalid generation profile during update health check")};return nil});if e!=nil{return e}}
 if _,e:=os.Stat(configPath());e==nil{if _,e=readSavedConfig();e!=nil{return e}}else if !os.IsNotExist(e){return e}
 if _,e:=readBackendPreferences();e!=nil{return e}

 for _,sub:=range []string{"memory","history","history-state"}{root:=filepath.Join(appDir(),sub);e:=filepath.WalkDir(root,func(p string,d os.DirEntry,e error)error{if os.IsNotExist(e){return nil};if e!=nil{return e};if d.IsDir(){if contains([]string{"backups","quarantine"},d.Name()){return filepath.SkipDir};return nil};if !strings.HasSuffix(p,".json"){return nil};if sub=="memory"{if handled,e:=validateMemoryAuxiliary(p);handled{return e};parent:=filepath.Base(filepath.Dir(p));store:=memoryStore{Dir:filepath.Dir(filepath.Dir(p))};if parent=="forgotten"{_,e:=store.deletions();return e};if parent=="copies"{_,e:=store.copyLocations(strings.TrimSuffix(d.Name(),".json"));return e};id:=strings.TrimSuffix(d.Name(),".json");if !conversationID.MatchString(id){return fmt.Errorf("Invalid memory record")};store.Dir=filepath.Dir(p);_,e:=store.read(id);return e};raw,e:=os.ReadFile(p);if e!=nil{return e};if len(raw)>2<<20||!json.Valid(raw){return fmt.Errorf("Invalid portable data during update health check")};var v struct{Schema int};if e=json.Unmarshal(raw,&v);e!=nil{return e};limit:=conversationSchema;if sub=="memory"{limit=memorySchema};if v.Schema>limit{return fmt.Errorf("Unsupported portable data schema")};return nil});if e!=nil{return e}};return nil
}
func handlePortableUpdate()bool{
 if !isPortable(){return false}
 for i,a:=range os.Args{if (a=="--portable-apply"||a=="--portable-recover")&&i+1<len(os.Args){if e:=runPortableUpdate(os.Args[i+1],a=="--portable-recover");e!=nil{fmt.Fprintln(os.Stderr,e)}else if restored,x:=readPortableUpdate(os.Args[i+1]);x==nil&&restored.Phase=="rolled-back"{reopenAfterVerifiedRollback(portableExecutable(portableRoot),restored.Chat,restored.Error)};return true}}
 if portableTrialID()!=""{return false}
 raw,e:=os.ReadFile(filepath.Join(portableRoot,"updates","active.json"));if os.IsNotExist(e){return false};if e!=nil{fmt.Fprintln(os.Stderr,e);return true};id:=string(raw);s,e:=readPortableUpdate(id);if e!=nil{fmt.Fprintln(os.Stderr,e);return true}
 if s.Phase=="committed"||s.Phase=="rolled-back"{q,stop:=context.WithTimeout(context.Background(),100*time.Millisecond);defer stop();gate,e:=lockStorage(q,filepath.Join(portableRoot,"updates","operation.lock"));if e!=nil{fmt.Fprintln(os.Stderr,"Portable update is in progress");return true};defer gate.Close();if e=clearUpdateMarker(q,filepath.Join(portableRoot,"updates","active.json"),id);e!=nil{fmt.Fprintln(os.Stderr,e);return true};return false}
 ctx,cancel:=context.WithTimeout(context.Background(),100*time.Millisecond);gate,e:=lockStorage(ctx,filepath.Join(portableRoot,"updates","operation.lock"));cancel();if e!=nil{fmt.Fprintln(os.Stderr,"Portable update is in progress");return true};gate.Close()
 helper:=filepath.Join(portableUpdateDir(id),"updater");if strings.HasSuffix(portableExecutable(portableRoot),".exe"){helper+=".exe"}
 if h,e:=fileDigest(helper);e!=nil||h!=s.OldHash{fmt.Fprintln(os.Stderr,"Portable recovery helper is missing or corrupt");return true}
 c:=exec.Command(helper,"--portable-recover",id);configureUpdateProcess(c);if e=c.Start();e!=nil{fmt.Fprintln(os.Stderr,e)}else{_ = c.Process.Release()};return true
}

