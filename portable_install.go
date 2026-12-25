package main
import("context";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"io";"os";"os/exec";"path/filepath";"runtime";"time")
type runtimePackage struct{Asset,Hash string;Size int64}
const runtimeRelease="v0.40.25"
func runtimeArchive() (runtimePackage,error){
 if runtime.GOOS=="windows"&&runtime.GOARCH=="amd64"{return runtimePackage{"ollama-windows-amd64.zip","200af8fb0c11526e1f35fff6302edd18908e571da77d30a228eeed49a73b0ec1",1808745969},nil}
 switch platformKey(){
 case "linux-amd64":return runtimePackage{"ollama-linux-amd64.tar.zst","48dae470e2cf4a5d42d36dcf8a9364facef4bd277bf2a7a5e7518a9991d4ef99",1756992961},nil
 case "linux-arm64":return runtimePackage{"ollama-linux-arm64.tar.zst","cdc2e8b70f6550fc42979eafc2dc1b8d1d2ed9343f430660696bb0a81027c373",1822796688},nil
 case "darwin-amd64","darwin-arm64":return runtimePackage{"ollama-darwin.tgz","156f23311c9c6fe4c103f9f8dcbb9333856993d670991ab77205cfe23eadd988",195338844},nil
 };return runtimePackage{},fmt.Errorf("Portable runtime bootstrap is not supported on %s",platformKey())
}
func validatePortableTarget(path string,need int64)(string,error){
 if !filepath.IsAbs(path){return "",fmt.Errorf("Select an absolute portable directory")};path=filepath.Clean(path)
 st,e:=os.Stat(path);if e!=nil||!st.IsDir(){return "",fmt.Errorf("Select an existing portable directory")}
 root:=filepath.Join(path,"LocalAI-Portable");if _,e=os.Stat(root);!os.IsNotExist(e){return "",fmt.Errorf("Portable destination already exists")}
 if need<0{return "",fmt.Errorf("Invalid storage requirement")};if _,e=preflightStorage(path,uint64(need),0,true);e!=nil{return "",e}
 if e=os.Mkdir(root,0700);e!=nil{return "",e}
 return root,nil
}
func copyVerified(ctx context.Context,src,dst string,progress func(int64))error{
 in,e:=os.Open(src);if e!=nil{return e};defer in.Close();st,e:=in.Stat();if e!=nil||!st.Mode().IsRegular(){return fmt.Errorf("Invalid source file")}
 if e=preflightTransferStorage(dst,st.Size(),"");e!=nil{return e};if e=os.MkdirAll(filepath.Dir(dst),0700);e!=nil{return e};f,e:=os.CreateTemp(filepath.Dir(dst),".copy-");if e!=nil{return e};defer os.Remove(f.Name())
 h:=sha256.New();n,e:=io.Copy(io.MultiWriter(f,h),cancelReader{ctx,in});if e==nil&&n!=st.Size(){e=fmt.Errorf("Incomplete copy")};if e==nil{e=f.Chmod(st.Mode().Perm())};if e==nil{e=f.Sync()};ce:=f.Close();if e==nil{e=ce};if e!=nil{return e}
 verify,e:=os.Open(f.Name());if e!=nil{return e};h2:=sha256.New();_,e=io.Copy(h2,cancelReader{ctx,verify});verify.Close();if e!=nil{return e};if hex.EncodeToString(h.Sum(nil))!=hex.EncodeToString(h2.Sum(nil)){return fmt.Errorf("Copy verification failed")}
 if e=os.Rename(f.Name(),dst);e!=nil{return e};progress(n);return nil
}
func installRuntime(ctx context.Context,root string,p runtimePackage,report func(map[string]any))error{
 if e:=writeLlamaNotices(root);e!=nil{return e}
 archive:=filepath.Join(root,"temp",p.Asset)
 meter:=transferMeter{};meter.sample(time.Now(),0,p.Size)
 if e:=downloadVerified(ctx,"https://github.com/ollama/ollama/releases/download/"+runtimeRelease+"/"+p.Asset,archive,p.Hash,p.Size,func(n,total int64){now:=time.Now();meter.sample(now,n,total);report(map[string]any{"status":"Downloading portable runtime","percent":pct(n,total),"detail":bytesText(n)+" / "+bytesText(total)+" · "+meter.status(now)})});e!=nil{return e}
 dir:=filepath.Join(root,"runtime","ollama",platformKey());stage:=dir+".stage"
 if e:=os.RemoveAll(stage);e!=nil{return e};if e:=extractRuntime(archive,stage);e!=nil{return e}
 exe:="ollama";if runtime.GOOS=="windows"{exe+=".exe"}else if runtime.GOOS=="linux"{exe=filepath.Join("bin",exe)};if e:=runtimeBinaryCompatible(filepath.Join(stage,exe));e!=nil{return e};if e:=recordRuntimeSignature(filepath.Join(stage,exe));e!=nil{return e}
 if e:=atomicWrite(filepath.Join(stage,"archive-sha256.txt"),[]byte(p.Hash+"  "+p.Asset+"\n"));e!=nil{return e}
 return promoteRuntime(stage,dir)
}
func installPortable(ctx context.Context,destination string,migration migrationRequest,report func(map[string]any)) (string,error){return installPortableWithModel(ctx,destination,migration,nil,report)}
func installPortableWithModel(ctx context.Context,destination string,migration migrationRequest,model *portableModelRequest,report func(map[string]any)) (string,error){
 if isPortable(){return "",fmt.Errorf("Create Portable Edition from Standard Edition")}
 var p runtimePackage;var e error;required:=int64(512<<20);if backendName()=="ollama"{p,e=runtimeArchive();if e!=nil{return "",e};required=p.Size*4}else{if _,e=llamaDistribution();e!=nil{return "",e}};files,e:=collectMigration(migration);if e!=nil{return "",e};need:=required+migrationSize(files);if model!=nil{need+=int64(model.Candidate.Size*(1<<30)*1.15)}
 if migration.Resume{resumeRoot:=filepath.Join(filepath.Clean(destination),"LocalAI-Portable",portableInternal);for _,f:=range files{dst:=filepath.Join(resumeRoot,f.Relative);expected:=f.Hash;if expected==""{expected,_=fullDigest(ctx,f.Source)};if got,e:=fullDigest(ctx,dst);e==nil&&got==expected{need-=f.Size}else if st,e:=os.Stat(dst+".localai-partial");e==nil&&st.Mode().IsRegular()&&st.Size()<=f.Size{need-=st.Size()}}}
 largest:=largestMigrationFile(files);if model!=nil{f,x:=resolveLlamaCandidateFile(ctx,model.Candidate);if x!=nil{return "",x};if uint64(f.Size)>largest{largest=uint64(f.Size)}}
 if _,e=preflightStorage(destination,uint64(max(need,0)),largest,true);e!=nil{return "",e}
 root,identity,e:=preparePortableDestination(destination,need,migration.Resume);if e!=nil{return "",e}
 // No portable marker until the application and verified runtime are complete.
 report(map[string]any{"status":"Preparing portable storage"})
 for _,d:=range []string{"models","data","data/memory","data/history","cache","temp","logs","backups","licenses"}{if e=os.MkdirAll(filepath.Join(root,d),0700);e!=nil{return root,e}}
 exe,e:=os.Executable();if e!=nil{return root,e};if e=copyVerified(ctx,exe,portableExecutable(root),func(int64){});e!=nil{return root,e}
 if backendName()=="ollama"{if e=installRuntime(ctx,root,p,report);e!=nil{return root,e}}else{if e=copyVerifiedRuntimeCache(ctx,filepath.Join(root,"data"));e!=nil{return root,e};if _,e=provisionLlamaAt(ctx,filepath.Join(root,"data"),func(n,total int64){report(map[string]any{"status":"Downloading integrated runtime","percent":pct(n,total),"detail":bytesText(n)+" / "+bytesText(total)})});e!=nil{return root,e}};if e=migrateFiles(ctx,root,files,report);e!=nil{return root,e}
 // Portable language preference is explicitly selected here, not imported
 // automatically from host history or memories.
 if _,e=os.Stat(filepath.Join(root,"data","language.txt"));os.IsNotExist(e){if e=atomicWrite(filepath.Join(root,"data","language.txt"),[]byte(languageID()));e!=nil{return root,e}}
 if e=atomicWrite(filepath.Join(root,"data","backend.txt"),[]byte(backendName()));e!=nil{return root,e}
 if e=writePortableLaunchers(root);e!=nil{return root,e};if model!=nil{if e=installPortableSelected(ctx,root,*model,report);e!=nil{return root,e}}
 b,_:=json.Marshal(portableManifest{1,identity.ID});if e=atomicWrite(filepath.Join(root,portableMarker),b);e!=nil{return root,e};if e=writePortableShell(root,identity.ID);e!=nil{return root,e};identity.State="complete";raw,_:=json.Marshal(identity);if e=atomicWrite(filepath.Join(root,"installation.json"),raw);e!=nil{return root,e}
 return root,nil
}
func launchPortable(root string)error{args:=[]string{"--advisor"};if contains(os.Args,"--no-browser"){args=append(args,"--no-browser")};c:=exec.Command(portableExecutable(root),args...);configureUpdateProcess(c);if e:=c.Start();e!=nil{return e};return c.Process.Release()}
