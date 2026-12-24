package main
import("context";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"io";"os";"path/filepath")
type migrationProgress struct{Schema int;Files map[string]string}
func migrateResumableFile(ctx context.Context,source,target,expected string,report func(int64))error{
 sourceHash,e:=fullDigest(ctx,source);if e!=nil{return e};if sourceHash!=expected{return fmt.Errorf("Migration source changed")}
 if st,e:=os.Lstat(target);e==nil{if !st.Mode().IsRegular(){return fmt.Errorf("Invalid migration destination")};hash,e:=fullDigest(ctx,target);if e!=nil||hash!=expected{return fmt.Errorf("Migration destination conflicts with source")};report(st.Size());return nil}else if !os.IsNotExist(e){return e}
 sourceInfo,e:=os.Stat(source);if e!=nil{return e};if e=preflightTransferStorage(target,sourceInfo.Size(),".localai-partial");e!=nil{return e}
 if e=os.MkdirAll(filepath.Dir(target),0700);e!=nil{return e}
 partial:=target+".localai-partial";if st,e:=os.Lstat(partial);e==nil&&!st.Mode().IsRegular(){return fmt.Errorf("Invalid migration partial file")}
 in,e:=os.Open(source);if e!=nil{return e};defer in.Close();st,e:=in.Stat();if e!=nil{return e}
 out,e:=os.OpenFile(partial,os.O_CREATE|os.O_RDWR,0600);if e!=nil{return e};defer out.Close();part,e:=out.Stat();if e!=nil{return e};offset:=part.Size();if offset>st.Size(){return fmt.Errorf("Migration partial exceeds source size")}
 // A partial copy is reusable only when its existing prefix matches the source.
 if offset>0{sourcePrefix:=newHashReader(in,offset);partPrefix:=newHashReader(out,offset);if sourcePrefix!=partPrefix{return fmt.Errorf("Migration partial is corrupt; preserve it and restart with a clean destination")}}
 if offset>0{report(offset)};if _,e=in.Seek(offset,io.SeekStart);e!=nil{return e};if _,e=out.Seek(offset,io.SeekStart);e!=nil{return e};buf:=make([]byte,128<<10)
 for{if e=ctx.Err();e!=nil{return e};n,err:=in.Read(buf);if n>0{if _,e=out.Write(buf[:n]);e!=nil{return e};report(int64(n))};if err==io.EOF{break};if err!=nil{return err}}
 if e=out.Chmod(st.Mode().Perm());e!=nil{return e};if e=out.Sync();e!=nil{return e};if e=out.Close();e!=nil{return e}
 hash,e:=fullDigest(ctx,partial);if e!=nil||hash!=expected{return fmt.Errorf("Migration copy verification failed")}
 current,e:=fullDigest(ctx,source);if e!=nil||current!=expected{return fmt.Errorf("Migration source changed during transfer")}
 return os.Rename(partial,target)
}
func readMigrationProgress(root string)(migrationProgress,error){
 p:=migrationProgress{Schema:1,Files:map[string]string{}};raw,e:=os.ReadFile(filepath.Join(root,"migration-progress.json"));if os.IsNotExist(e){return p,nil};if e!=nil{return p,e};if len(raw)>16<<20||json.Unmarshal(raw,&p)!=nil||p.Schema!=1{return p,fmt.Errorf("Invalid migration checkpoint")};return p,nil
}

func newHashReader(in io.Reader,n int64)string{h:=sha256.New();if _,e:=io.CopyN(h,in,n);e!=nil{return ""};return hex.EncodeToString(h.Sum(nil))}
