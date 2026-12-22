package main
import("context";"encoding/json";"os";"path/filepath";"strings";"testing")
func TestModelMigration(t *testing.T){root:=t.TempDir();dst:=t.TempDir();blob:=[]byte("synthetic weight");hash:=digest(blob);p:=filepath.Join(root,"blobs","sha256-"+hash);if e:=os.MkdirAll(filepath.Dir(p),0700);e!=nil{t.Fatal(e)};if e:=os.WriteFile(p,blob,0600);e!=nil{t.Fatal(e)}
 layer:=map[string]any{"Digest":"sha256:"+hash,"Size":len(blob)};raw,_:=json.Marshal(map[string]any{"Config":layer,"Layers":[]any{layer}})
 for _,name:=range []string{"one","two"}{m:=filepath.Join(root,"manifests","registry","model",name);if e:=atomicWrite(m,raw);e!=nil{t.Fatal(e)}}
 files,e:=collectMigration(migrationRequest{Models:true,ModelDirectory:root});if e!=nil||len(files)!=3{t.Fatal(files,e)};if e=migrateFiles(context.Background(),dst,files,func(map[string]any){});e!=nil{t.Fatal(e)}
 if b,e:=os.ReadFile(filepath.Join(dst,"models","blobs","sha256-"+hash));e!=nil||string(b)!=string(blob){t.Fatal(e)}
 files,e=collectMigration(migrationRequest{Models:true,ModelDirectory:root,ManifestPaths:[]string{"manifests/registry/model/one"}});if e!=nil||len(files)!=2{t.Fatal(files,e)}
 if e=os.WriteFile(p,[]byte(strings.Repeat("x",len(blob))),0600);e!=nil{t.Fatal(e)};if e=migrateFiles(context.Background(),t.TempDir(),files,func(map[string]any){});e==nil{t.Fatal("corrupt source accepted")}
}
