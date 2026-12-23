package main
import("encoding/json";"os";"path/filepath";"testing")
func TestPortableRelocation(t *testing.T){base:=t.TempDir();a:=filepath.Join(base,"old path è");b:=filepath.Join(base,"new path 中文");exe:=portableExecutable(a);if e:=os.MkdirAll(filepath.Dir(exe),0700);e!=nil{t.Fatal(e)};id,e:=newConversationID();if e!=nil{t.Fatal(e)};raw,_:=json.Marshal(portableManifest{1,id});if e=atomicWrite(filepath.Join(a,portableMarker),raw);e!=nil{t.Fatal(e)};if e=os.Rename(a,b);e!=nil{t.Fatal(e)};root,m,e:=findPortableRoot(portableExecutable(b));if e!=nil||root!=b||m.ID!=id{t.Fatal(root,m,e)}}
