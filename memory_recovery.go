package main
import("context";"encoding/json";"fmt";"os";"path/filepath";"strings";"time")
func(s memoryStore)backups()([]memoryRecord,error){
 if e:=s.check();e!=nil{return nil,e};files,e:=os.ReadDir(filepath.Join(s.Dir,"backups"));if os.IsNotExist(e){return []memoryRecord{},nil};if e!=nil{return nil,e};out:=[]memoryRecord{}
 for _,f:=range files{if f.IsDir()||!strings.HasSuffix(f.Name(),".json"){continue};b,e:=os.ReadFile(filepath.Join(s.Dir,"backups",f.Name()));if e!=nil||len(b)>32768{continue};var r memoryRecord;if json.Unmarshal(b,&r)==nil&&validMemory(r)&&f.Name()==r.ID+"-"+r.Revision+".json"{out=append(out,r)}};return out,nil
}
func(s memoryStore)recover(id,revision string)error{
 if !conversationID.MatchString(id)||!conversationID.MatchString(revision){return fmt.Errorf("Invalid memory ID")}
 ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second);defer cancel();lock,e:=lockStorage(ctx,filepath.Join(s.Dir,"write.lock"));if e!=nil{return e};defer lock.Close();if e=s.check();e!=nil{return e}
 raw,e:=os.ReadFile(filepath.Join(s.Dir,"backups",id+"-"+revision+".json"));if e!=nil{return e};var saved memoryRecord;if len(raw)>32768||json.Unmarshal(raw,&saved)!=nil||!validMemory(saved)||saved.ID!=id||saved.Revision!=revision{return fmt.Errorf("Invalid memory record")}
 if blocked,e:=s.forgotten(saved);e!=nil{return e}else if blocked{return fmt.Errorf("This memory is excluded by a deletion record")}
 current,e:=os.ReadFile(s.path(id));if e==nil{if e=atomicWrite(filepath.Join(s.Dir,"quarantine",id+"-"+fmt.Sprint(time.Now().UnixNano())+".json"),current);e!=nil{return e}}else if !os.IsNotExist(e){return e}
 recovered,e:=reviseMemory(saved,saved.Content,saved.Category,saved.Deleted);if e!=nil{return e};data,_:=json.Marshal(recovered);return atomicWrite(s.path(id),data)
}
