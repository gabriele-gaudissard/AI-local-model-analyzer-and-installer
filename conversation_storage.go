package main

import (
 "context"
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "sort"
 "time"
)

type chatLocations struct{ Local, USB bool }
type conversationPersistence struct{
 Schema int
 ID string
 Applied,Requested chatLocations
 Pending bool
 Hash string
 Error string
 Tokens map[string]string
 Operation,Payload string
 Deleted bool
}
type chatStorage struct{Local,USB string;CheckUSB func()error;MemoryCheck func(string)error}
func currentChatStorage()chatStorage{
 c:=chatStorage{Local:hostAppDir()}
 if isPortable(){c.USB=appDir();c.CheckUSB=verifyPortablePresence};return c
}
func(c chatStorage)roots()map[string]string{return map[string]string{"local":c.Local,"usb":c.USB}}
func(c chatStorage)check(origin string)error{
 if c.roots()[origin]==""{return fmt.Errorf("Storage location unavailable")}
 if origin=="usb"&&c.CheckUSB!=nil{return c.CheckUSB()};return nil
}
func(l chatLocations)has(origin string)bool{if origin=="local"{return l.Local};return l.USB}
func(l *chatLocations)set(origin string,v bool){if origin=="local"{l.Local=v}else{l.USB=v}}
func conversationPersistencePath(root,id string)string{return filepath.Join(root,"history-state",id+".json")}
func chatContentHash(c conversation)string{c.Updated=time.Time{};c.Revision="";c.Schema=0;raw,_:=json.Marshal(c);return digest(raw)}
func(c chatStorage)inspect(id string)(conversationPersistence,error){
 st:=conversationPersistence{Schema:1,ID:id,Tokens:map[string]string{}};if !conversationID.MatchString(id){return st,fmt.Errorf("Invalid conversation.")}
 hashes:=map[string]bool{}
 for origin,root:=range c.roots(){if c.check(origin)!=nil{continue}
  record,e:=readConversationIn(root,id);if e==nil{st.Applied.set(origin,true);hashes[chatContentHash(record)]=true;st.Tokens[origin]=record.Revision;if record.Revision==""{st.Tokens[origin]=chatContentHash(record)}}else if !os.IsNotExist(e){return st,e}
  raw,e:=os.ReadFile(conversationPersistencePath(root,id));if e==nil{var prior conversationPersistence;if len(raw)>8192||json.Unmarshal(raw,&prior)!=nil||prior.Schema!=1||prior.ID!=id{return st,fmt.Errorf("Invalid conversation state")};if !st.Applied.has(origin){st.Tokens[origin]="deleted:"+prior.Operation};if prior.Operation!=""&&(!st.Pending||prior.Pending){st.Operation=prior.Operation;st.Payload=prior.Payload;st.Hash=prior.Hash;st.Deleted=prior.Deleted};if prior.Pending{st.Pending=true;st.Requested=prior.Requested;st.Error=prior.Error}}
 }
 if len(hashes)>1{st.Error="Conversation copies differ; choose a version before saving"};return st,nil
}
// Writes the whole requested conversation before deleting any old copy.
// Journal records contain no conversation text. Failed operations remain pending.
func(c chatStorage)apply(ctx context.Context,record conversation,want chatLocations,confirmNone bool)(conversationPersistence,error){
 expected:=map[string]string{};if record.ID!=""{state,e:=c.inspect(record.ID);if e!=nil{return state,e};expected=state.Tokens}
 operation,e:=newConversationID();if e!=nil{return conversationPersistence{},e};return c.applyRevision(ctx,record,want,confirmNone,expected,operation,false)
}
func(c chatStorage)applyRevision(ctx context.Context,record conversation,want chatLocations,confirmNone bool,expected map[string]string,operation string,deleting bool)(conversationPersistence,error){
 if !conversationID.MatchString(operation){return conversationPersistence{},fmt.Errorf("Invalid conversation operation")}

 if record.ID==""{id,e:=newConversationID();if e!=nil{return conversationPersistence{},e};record.ID=id}
 if !conversationID.MatchString(record.ID){return conversationPersistence{},fmt.Errorf("Invalid conversation.")}
 if !want.Local&&!want.USB&&!confirmNone{return conversationPersistence{},fmt.Errorf("Confirm session-only storage")}
 // Validate all selected destinations before the first data write.
 for origin:=range c.roots(){if want.has(origin){if e:=c.check(origin);e!=nil{return conversationPersistence{},e}}}
 roots:=[]string{};for origin,root:=range c.roots(){if root!=""{if e:=c.check(origin);e!=nil{return conversationPersistence{},e};roots=append(roots,root)}};sort.Strings(roots)
 var held []*os.File;defer func(){for _,f:=range held{f.Close()}}()
 for _,root:=range roots{f,e:=lockStorage(ctx,filepath.Join(root,"history-state","operation.lock"));if e!=nil{return conversationPersistence{},e};held=append(held,f)}
 state,e:=c.inspect(record.ID);if e!=nil{return state,e}
 rawPayload,_:=json.Marshal(struct{Hash string;Locations chatLocations;Deleting bool}{chatContentHash(record),want,deleting});payload:=digest(rawPayload)
 if state.Operation==operation{
  if state.Payload!=payload{return state,fmt.Errorf("Operation identifier was reused with different content")}
  if !state.Pending{return state,nil}
 }else{
  for _,origin:=range []string{"local","usb"}{if expected[origin]!=state.Tokens[origin]{return state,fmt.Errorf("Conversation revision changed; reload before applying changes")}}
 }
 migrateAssociated:=want!=state.Applied||state.Pending
 state.Operation=operation;state.Payload=payload;state.Deleted=deleting
 revision,e:=newConversationID();if e!=nil{return state,e};record.Revision=revision;record.Schema=1
 state.Requested=want;state.Pending=true;state.Hash=chatContentHash(record);state.Error=""
 persist:=func()error{raw,_:=json.Marshal(state);for origin,root:=range c.roots(){if c.check(origin)==nil&&(state.Applied.has(origin)||want.has(origin)){if e:=atomicWrite(conversationPersistencePath(root,record.ID),raw);e!=nil{return e}}};return nil}
 if e=persist();e!=nil{return state,e}
 finishError:=func(err error)(conversationPersistence,error){state.Error=err.Error();_ = persist();return state,err}
 var associated *associatedPlan
 if !deleting&&migrateAssociated{associated,e=c.planAssociated(ctx,record.ID);if e!=nil{return finishError(e)};defer associated.close();if e=associated.copyTo(record.ID,want);e!=nil{return finishError(e)}}
 for _,origin:=range []string{"local","usb"}{if !want.has(origin){continue};root:=c.roots()[origin]
  if old,e:=readConversationIn(root,record.ID);e==nil{raw,_:=json.Marshal(old);if e=atomicWrite(filepath.Join(root,"history-backups",record.ID,fmt.Sprint(time.Now().UnixNano())+".json"),raw);e!=nil{return finishError(e)}}else if !os.IsNotExist(e){return finishError(e)}
  if _,e=saveConversationIn(root,record);e!=nil{return finishError(e)}
  verified,e:=readConversationIn(root,record.ID);if e!=nil{return finishError(e)};if chatContentHash(verified)!=state.Hash{return finishError(fmt.Errorf("Conversation destination verification failed"))}
  state.Applied.set(origin,true);state.Tokens[origin]=record.Revision;if e=persist();e!=nil{return finishError(e)}
 }
 if associated!=nil{if e=associated.removeFrom(record.ID,want);e!=nil{return finishError(e)}}
 for _,origin:=range []string{"local","usb"}{if want.has(origin)||!state.Applied.has(origin){continue}
  if e=c.check(origin);e!=nil{return finishError(e)};root:=c.roots()[origin]
  // Durable tombstone before removing this physical copy. Other computers' copies are untouched.
  raw,_:=json.Marshal(map[string]any{"Schema":1,"ID":record.ID,"Deleted":true,"At":time.Now().UTC()})
  if e=atomicWrite(filepath.Join(root,"history-deleted",record.ID+".json"),raw);e!=nil{return finishError(e)}
  p,_:=historyPathIn(root,record.ID);if e=os.Remove(p);e!=nil&&!os.IsNotExist(e){return finishError(e)};state.Applied.set(origin,false);state.Tokens[origin]="deleted:"+operation
 }
 state.Pending=false;state.Requested=want;if e=persist();e!=nil{return finishError(e)}
 // Complete deletion/session-only transition records remain on former roots.
 raw,_:=json.Marshal(state);for origin,root:=range c.roots(){if c.check(origin)==nil{if _,e:=os.Stat(conversationPersistencePath(root,record.ID));e==nil{if e=atomicWrite(conversationPersistencePath(root,record.ID),raw);e!=nil{return finishError(e)}}}}
 return state,nil
}
type chatListing struct{Conversation conversation;State conversationPersistence}
func(c chatStorage)list()([]chatListing,[]string){
 byID:=map[string]conversation{};errors:=[]string{}
 for origin,root:=range c.roots(){if e:=c.check(origin);e!=nil{if root!=""{errors=append(errors,e.Error())};continue};for _,r:=range listConversationsIn(root){if _,ok:=byID[r.ID];!ok{byID[r.ID]=r}}}
 out:=[]chatListing{};for id,r:=range byID{st,e:=c.inspect(id);if e!=nil{errors=append(errors,e.Error());continue};out=append(out,chatListing{r,st})};sort.Slice(out,func(i,j int)bool{return out[i].Conversation.Updated.After(out[j].Conversation.Updated)});return out,errors
}
