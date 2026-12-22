package main
import("context";"os";"path/filepath";"time")
// Never delete a lock file: another process could hold the old inode.
func lockStorage(ctx context.Context,path string)(*os.File,error){
 if e:=os.MkdirAll(filepath.Dir(path),0700);e!=nil{return nil,e}
 f,e:=os.OpenFile(path,os.O_CREATE|os.O_RDWR,0600);if e!=nil{return nil,e}
 for{if e=tryFileLock(f);e==nil{return f,nil};select{case <-ctx.Done():f.Close();return nil,ctx.Err();case <-time.After(40*time.Millisecond):}}
}
