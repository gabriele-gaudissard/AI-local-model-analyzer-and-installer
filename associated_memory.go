package main
import("context";"fmt";"os";"path/filepath";"sort")
type associatedPlan struct{Records map[string][]memoryRecord;Stores map[string]memoryStore;Locks []*os.File}
func memoryHasChat(r memoryRecord,id string)bool{for _,ref:=range r.ConversationIDs{if ref==id{return true}};return false}
func(c chatStorage)planAssociated(ctx context.Context,id string)(*associatedPlan,error){
 plan:=&associatedPlan{Records:map[string][]memoryRecord{},Stores:map[string]memoryStore{}};roots:=[]string{}
 for origin,root:=range c.roots(){if root==""{continue};if e:=c.check(origin);e!=nil{return nil,e};roots=append(roots,root);plan.Stores[origin]=memoryStore{Dir:filepath.Join(root,"memory","default"),Origin:origin}}
 sort.Strings(roots);for _,root:=range roots{f,e:=lockStorage(ctx,filepath.Join(root,"memory","default","write.lock"));if e!=nil{plan.close();return nil,e};plan.Locks=append(plan.Locks,f)}
 for origin,store:=range plan.Stores{records,issues:=store.list();if len(issues)>0{plan.close();return nil,fmt.Errorf("Memory store needs repair before transferring associated records")};for _,r:=range records{if !r.Deleted&&memoryHasChat(r,id){blocked,e:=store.forgotten(r);if e!=nil{plan.close();return nil,e};if blocked{continue};plan.Records[origin]=append(plan.Records[origin],r)}}}
 return plan,nil
}
func(p *associatedPlan)close(){for _,f:=range p.Locks{f.Close()};p.Locks=nil}
func(p *associatedPlan)copyTo(id string,want chatLocations)error{
 for srcOrigin,records:=range p.Records{for _,r:=range records{for origin,dst:=range p.Stores{if !want.has(origin){continue};if srcOrigin!=origin{if e:=rememberCopyLocations(p.Stores[srcOrigin],dst,&r);e!=nil{return e}};existing,e:=dst.read(r.ID)
  if e==nil{if existing.Deleted||existing.Fingerprint!=r.Fingerprint{return fmt.Errorf("Associated memory conflict; resolve it in Memory Manager before transfer")}
   if !memoryHasChat(existing,id){next,e:=reviseMemory(existing,existing.Content,existing.Category,false);if e!=nil{return e};next.ConversationIDs=append(next.ConversationIDs,id);if e=dst.writeLocked(next,existing.Revision);e!=nil{return e}}
  }else if os.IsNotExist(e){if e=dst.writeLocked(r,"");e!=nil{return e}}else{return e}
 }}}
 return nil
}
func(p *associatedPlan)removeFrom(id string,want chatLocations)error{
 // Every requested destination must contain every associated identity before
 // removing a source reference. The caller has already verified the chats.
 for _,records:=range p.Records{for _,r:=range records{for origin,dst:=range p.Stores{if !want.has(origin){continue};got,e:=dst.read(r.ID);if e!=nil||got.Deleted||got.Fingerprint!=r.Fingerprint||!memoryHasChat(got,id){return fmt.Errorf("Associated memory destination verification failed")}}}}
 for origin,records:=range p.Records{if want.has(origin){continue};src:=p.Stores[origin]
  for _,r:=range records{current,e:=src.read(r.ID);if e!=nil{return e};if current.Revision!=r.Revision{return fmt.Errorf("Associated memory changed during transfer")}
   refs:=[]string{};for _,ref:=range r.ConversationIDs{if ref!=id{refs=append(refs,ref)}}
   deleting:=len(refs)==0&&!r.Autonomous;next,e:=reviseMemory(r,r.Content,r.Category,deleting);if e!=nil{return e};next.ConversationIDs=refs
   if e=src.writeLocked(next,r.Revision);e!=nil{return e}
  }
 }
 return nil
}
func(m *memoryManager)saveAssociated(ctx context.Context,s *session,r memoryRecord,chatID,sourceOrigin,expected string)error{
 if !conversationID.MatchString(chatID){return fmt.Errorf("Save the conversation before associating memory")}
 c:=currentChatStorage();s.Lock();allowed:=s.historyHostAllowed;s.Unlock();if !allowed{c.Local=""}
 roots:=[]string{};for origin,root:=range c.roots(){if root!=""{if e:=c.check(origin);e!=nil{return e};roots=append(roots,root)}};sort.Strings(roots)
 var locks []*os.File;defer func(){for _,f:=range locks{f.Close()}}();for _,root:=range roots{f,e:=lockStorage(ctx,filepath.Join(root,"history-state","operation.lock"));if e!=nil{return e};locks=append(locks,f)}
 state,e:=c.inspect(chatID);if e!=nil{return e};if state.Pending||state.Deleted||!state.Applied.Local&&!state.Applied.USB{return fmt.Errorf("Save the conversation before associating memory")}
 if !memoryHasChat(r,chatID){r.ConversationIDs=append(r.ConversationIDs,chatID)};r.Schema=3
 for _,origin:=range []string{"local","usb"}{if !state.Applied.has(origin){continue};if _,e=m.store(origin);e!=nil{return e}}
 memoryDirs:=[]string{};for _,origin:=range []string{"local","usb"}{if state.Applied.has(origin)||sourceOrigin==origin{store,e:=m.store(origin);if e!=nil{return e};memoryDirs=append(memoryDirs,store.Dir)}};sort.Strings(memoryDirs)
 for _,dir:=range memoryDirs{f,e:=lockStorage(ctx,filepath.Join(dir,"write.lock"));if e!=nil{return e};locks=append(locks,f)}
 if state.Applied.Local&&state.Applied.USB{if e:=rememberCopyLocations(m.local,m.usb,&r);e!=nil{return e}}
 // Write the already-authorized source mutation once, then fill missing copies.
 if sourceOrigin!=""{src,e:=m.store(sourceOrigin);if e!=nil{return e};if e=src.writeLocked(r,expected);e!=nil{return e}}
 for _,origin:=range []string{"local","usb"}{if !state.Applied.has(origin){continue};store,_:=m.store(origin);old,e:=store.read(r.ID)
  if e==nil{if old.Deleted||old.Fingerprint!=r.Fingerprint{return fmt.Errorf("Associated memory conflict; resolve it in Memory Manager before transfer")};if !memoryHasChat(old,chatID){next,e:=reviseMemory(old,old.Content,old.Category,false);if e!=nil{return e};next.ConversationIDs=append(next.ConversationIDs,chatID);if e=store.writeLocked(next,old.Revision);e!=nil{return e}}}else if os.IsNotExist(e){if e=store.writeLocked(r,"");e!=nil{return e}}else{return e}
 }
 return nil
}
