package main
import("context";"encoding/json";"os";"path/filepath";"testing")
func temporaryPortable(t *testing.T)func(){t.Helper();root,id:=portableRoot,portableIdentity;portableRoot=t.TempDir();portableIdentity="1234567890abcdef1234567890abcdef";if e:=os.MkdirAll(appDir(),0700);e!=nil{t.Fatal(e)};raw,_:=json.Marshal(portableManifest{1,portableIdentity});if e:=atomicWrite(filepath.Join(portableRoot,portableMarker),raw);e!=nil{t.Fatal(e)};return func(){portableRoot=root;portableIdentity=id}}
func TestPortableUpdateSnapshotRecovery(t *testing.T){
 defer temporaryPortable(t)();ctx:=context.Background();id,_:=newConversationID()
 state:=portableUpdateState{Schema:1,ID:id,InstallationID:portableIdentity,Target:filepath.ToSlash(relativePortableExecutable()),OldHash:digest([]byte("old")),NewHash:digest([]byte("new")),MemorySchema:memorySchema,ConversationSchema:conversationSchema}
 p:=filepath.Join(appDir(),"history","a.json");if e:=atomicWrite(p,[]byte("{\"text\":\"old\"}"));e!=nil{t.Fatal(e)}
 model:=filepath.Join(appDir(),"gguf","large.gguf");if e:=atomicWrite(model,[]byte("model excluded"));e!=nil{t.Fatal(e)}
 if e:=snapshotPortableData(ctx,&state);e!=nil{t.Fatal(e)};if len(state.Files)!=1{t.Fatal("models included in snapshot",state.Files)}
 if e:=atomicWrite(p,[]byte("{\"text\":\"new\",\"Schema\":9}"));e!=nil{t.Fatal(e)};extra:=filepath.Join(appDir(),"memory","new.json");if e:=atomicWrite(extra,[]byte("{}"));e!=nil{t.Fatal(e)}
 if e:=restorePortableData(ctx,state);e!=nil{t.Fatal(e)};raw,_:=os.ReadFile(p);if string(raw)!="{\"text\":\"old\"}"{t.Fatal(string(raw))};if _,e:=os.Stat(extra);!os.IsNotExist(e){t.Fatal("new schema file survived rollback")};if _,e:=os.Stat(model);e!=nil{t.Fatal("model lost",e)}
 // Corrupt snapshot must fail before changing live data.
 if e:=atomicWrite(filepath.Join(portableUpdateDir(id),"snapshot",state.Files[0].Path),[]byte("bad"));e!=nil{t.Fatal(e)};if e:=restorePortableData(ctx,state);e==nil{t.Fatal("corrupt backup accepted")}
}
func TestPortableManifestSchemas(t *testing.T){
 raw,_:=json.Marshal(portableUpdateManifest{Version:"4.6.1",MemorySchema:memorySchema+1,ConversationSchema:conversationSchema})
 if _,e:=checkPortableUpdateCompatibility(raw,"4.6.1");e==nil{t.Fatal("incompatible schema accepted")}
}
func TestInsufficientDestinationSpace(t *testing.T){parent:=t.TempDir();if _,e:=validatePortableTarget(parent,1<<62);e==nil{t.Fatal("insufficient space accepted")};if _,e:=os.Stat(filepath.Join(parent,"LocalAI-Portable"));!os.IsNotExist(e){t.Fatal("failed preparation left destination")}}
func TestReplacementFailurePreservesTarget(t *testing.T){root:=t.TempDir();target:=filepath.Join(root,"app");original:=[]byte("original application");if e:=os.WriteFile(target,original,0700);e!=nil{t.Fatal(e)};ctx,cancel:=context.WithCancel(context.Background());cancel();if e:=replaceUpdateFile(ctx,filepath.Join(root,"missing"),target,digest(original));e==nil{t.Fatal("replacement failure hidden")};if b,e:=os.ReadFile(target);e!=nil||string(b)!=string(original){t.Fatal("target lost",e)}}

func TestPortableManifestReleaseTagNormalization(t *testing.T){
 m:=portableUpdateManifest{Version:"4.6.0",MemorySchema:memorySchema,ConversationSchema:conversationSchema};m.Assets=map[string]struct{Asset,Hash string;Size int64}{platformKey():{updateAsset(),digest([]byte("asset")),5}};raw,_:=json.Marshal(m)
 if _,e:=checkPortableUpdateCompatibility(raw,"v4.6");e!=nil{t.Fatal("stable tag rejected",e)};if _,e:=checkPortableUpdateCompatibility(raw,"v4.7");e==nil{t.Fatal("different version accepted")}
}
