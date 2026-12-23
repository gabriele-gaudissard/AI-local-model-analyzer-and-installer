package main
import("context";"os";"path/filepath";"testing")
func TestMigrationResumeAndSourceIdentity(t *testing.T){root:=t.TempDir();src:=filepath.Join(t.TempDir(),"source");data:=[]byte("original model transfer data");if e:=os.WriteFile(src,data,0600);e!=nil{t.Fatal(e)};dst:=filepath.Join(root,"model");if e:=os.WriteFile(dst+".localai-partial",data[:8],0600);e!=nil{t.Fatal(e)}
 if e:=migrateResumableFile(context.Background(),src,dst,digest(data),func(int64){});e!=nil{t.Fatal(e)};if got,e:=os.ReadFile(dst);e!=nil||string(got)!=string(data){t.Fatal(string(got),e)}
 if e:=migrateResumableFile(context.Background(),src,dst,digest(data),func(int64){});e!=nil{t.Fatal("not idempotent",e)}
 if e:=os.WriteFile(src,[]byte("changed"),0600);e!=nil{t.Fatal(e)};if e:=migrateResumableFile(context.Background(),src,dst,digest(data),func(int64){});e==nil{t.Fatal("changed source accepted")}
}
