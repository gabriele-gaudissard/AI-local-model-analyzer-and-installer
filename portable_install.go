package main
import("archive/zip";"context";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"io";"net/http";"os";"os/exec";"path/filepath";"runtime";"strings";"time")
type runtimePackage struct{Asset,Hash string;Size int64}
const runtimeRelease="v0.40.25"
func runtimeArchive() (runtimePackage,error){
 if runtime.GOOS=="windows"&&runtime.GOARCH=="amd64"{return runtimePackage{"ollama-windows-amd64.zip","200af8fb0c11526e1f35fff6302edd18908e571da77d30a228eeed49a73b0ec1",1808745969},nil}
 return runtimePackage{},fmt.Errorf("Portable runtime bootstrap is not supported on %s",platformKey())
}
func validatePortableTarget(path string,need int64)(string,error){
 if !filepath.IsAbs(path){return "",fmt.Errorf("Select an absolute portable directory")};path=filepath.Clean(path)
 st,e:=os.Stat(path);if e!=nil||!st.IsDir(){return "",fmt.Errorf("Select an existing portable directory")}
 root:=filepath.Join(path,"LocalAI-Portable");if _,e=os.Stat(root);!os.IsNotExist(e){return "",fmt.Errorf("Portable destination already exists")}
 if e=os.Mkdir(root,0700);e!=nil{return "",e};probe,e:=os.CreateTemp(root,".write-test-");if e!=nil{os.Remove(root);return "",e};probe.Close();os.Remove(probe.Name())
 if free,fs,e:=portableDisk(root);e!=nil||free<uint64(need)||strings.EqualFold(fs,"FAT32")||strings.EqualFold(fs,"vfat"){os.Remove(root);return "",fmt.Errorf("Insufficient portable storage or unsupported filesystem")}
 return root,nil
}
func copyVerified(ctx context.Context,src,dst string,progress func(int64))error{
 in,e:=os.Open(src);if e!=nil{return e};defer in.Close();st,e:=in.Stat();if e!=nil||!st.Mode().IsRegular(){return fmt.Errorf("Invalid source file")}
 if e=os.MkdirAll(filepath.Dir(dst),0700);e!=nil{return e};f,e:=os.CreateTemp(filepath.Dir(dst),".copy-");if e!=nil{return e};defer os.Remove(f.Name())
 h:=sha256.New();n,e:=io.Copy(io.MultiWriter(f,h),cancelReader{ctx,in});if e==nil&&n!=st.Size(){e=fmt.Errorf("Incomplete copy")};if e==nil{e=f.Chmod(st.Mode().Perm())};if e==nil{e=f.Sync()};ce:=f.Close();if e==nil{e=ce};if e!=nil{return e}
 verify,e:=os.Open(f.Name());if e!=nil{return e};h2:=sha256.New();_,e=io.Copy(h2,cancelReader{ctx,verify});verify.Close();if e!=nil{return e};if hex.EncodeToString(h.Sum(nil))!=hex.EncodeToString(h2.Sum(nil)){return fmt.Errorf("Copy verification failed")}
 if e=os.Rename(f.Name(),dst);e!=nil{return e};progress(n);return nil
}
func installRuntime(ctx context.Context,root string,p runtimePackage,report func(map[string]any))error{
 temp:=filepath.Join(root,"temp");if e:=os.MkdirAll(temp,0700);e!=nil{return e}
 archive:=filepath.Join(temp,p.Asset+".partial");f,e:=os.OpenFile(archive,os.O_CREATE|os.O_TRUNC|os.O_WRONLY,0600);if e!=nil{return e}
 url:="https://github.com/ollama/ollama/releases/download/"+runtimeRelease+"/"+p.Asset
 req,e:=http.NewRequestWithContext(ctx,"GET",url,nil);if e!=nil{f.Close();return e}
 client:=&http.Client{CheckRedirect:updateClient.CheckRedirect};res,e:=client.Do(req);if e!=nil{f.Close();return e};defer res.Body.Close()
 if res.StatusCode!=200{f.Close();return fmt.Errorf("Portable runtime download failed: HTTP %d",res.StatusCode)}
 hash:=sha256.New();buf:=make([]byte,128<<10);var n int64;meter:=transferMeter{};start:=time.Now();meter.sample(start,0,p.Size);last:=start
 for{got,err:=res.Body.Read(buf);if got>0{n+=int64(got);if n>p.Size{f.Close();return fmt.Errorf("Portable runtime size verification failed")};if _,e=io.MultiWriter(f,hash).Write(buf[:got]);e!=nil{f.Close();return e};if time.Since(last)>500*time.Millisecond{last=time.Now();meter.sample(last,n,p.Size);report(map[string]any{"status":"Downloading portable runtime","percent":pct(n,p.Size),"detail":bytesText(n)+" / "+bytesText(p.Size)+" · "+meter.status(last)})}};if err==io.EOF{break};if err!=nil{f.Close();return err}}
 if e=f.Sync();e!=nil{f.Close();return e};if e=f.Close();e!=nil{return e};if n!=p.Size||hex.EncodeToString(hash.Sum(nil))!=p.Hash{return fmt.Errorf("Portable runtime integrity verification failed")}
 dir:=filepath.Join(root,"runtime","ollama",platformKey());if e=os.MkdirAll(dir,0700);e!=nil{return e}
 z,e:=zip.OpenReader(archive);if e!=nil{return e};defer z.Close()
 var total uint64;for _,a:=range z.File{total+=a.UncompressedSize64;if total>20<<30||a.UncompressedSize64>8<<30{return fmt.Errorf("Portable runtime archive exceeds size limit")}}
 free,_,e:=portableDisk(root);if e!=nil||free<total{return fmt.Errorf("Insufficient portable storage")}
 report(map[string]any{"status":"Extracting verified portable runtime"})
 for _,a:=range z.File{if e=ctx.Err();e!=nil{return e};name:=filepath.FromSlash(a.Name);dest:=filepath.Join(dir,name);rel,e:=filepath.Rel(dir,dest);if e!=nil||filepath.IsAbs(name)||strings.Contains(name,":")||rel==".."||strings.HasPrefix(rel,".."+string(os.PathSeparator))||a.Mode()&os.ModeSymlink!=0{return fmt.Errorf("Unsafe runtime archive entry")}
 if a.FileInfo().IsDir(){if e=os.MkdirAll(dest,0700);e!=nil{return e};continue};if !a.Mode().IsRegular(){return fmt.Errorf("Unsafe runtime archive entry")}
 if e=os.MkdirAll(filepath.Dir(dest),0700);e!=nil{return e};in,e:=a.Open();if e!=nil{return e};out,e:=os.OpenFile(dest,os.O_CREATE|os.O_EXCL|os.O_WRONLY,0700);if e!=nil{in.Close();return e};_,e=io.Copy(out,cancelReader{ctx,in});in.Close();if e==nil{e=out.Sync()};ce:=out.Close();if e==nil{e=ce};if e!=nil{return e}}
 if st,e:=os.Stat(filepath.Join(dir,"ollama.exe"));e!=nil||!st.Mode().IsRegular(){return fmt.Errorf("Portable runtime executable missing")}
 if e=atomicWrite(filepath.Join(dir,"archive-sha256.txt"),[]byte(p.Hash+"  "+p.Asset+"\n"));e!=nil{return e};z.Close();return os.Remove(archive)
}
func installPortable(ctx context.Context,destination string,migration migrationRequest,report func(map[string]any)) (string,error){
 if isPortable(){return "",fmt.Errorf("Create Portable Edition from Standard Edition")}
 var p runtimePackage;var e error;required:=int64(512<<20);if backendName()=="ollama"{p,e=runtimeArchive();if e!=nil{return "",e};required=p.Size*4}else{if _,e=llamaDistribution();e!=nil{return "",e}};files,e:=collectMigration(migration);if e!=nil{return "",e};root,e:=validatePortableTarget(destination,required+migrationSize(files));if e!=nil{return "",e}
 // No portable marker until the application and verified runtime are complete.
 report(map[string]any{"status":"Preparing portable storage"})
 for _,d:=range []string{"models","data","data/memory","data/history","cache","temp","logs","backups","licenses"}{if e=os.MkdirAll(filepath.Join(root,d),0700);e!=nil{return root,e}}
 exe,e:=os.Executable();if e!=nil{return root,e};if e=copyVerified(ctx,exe,portableExecutable(root),func(int64){});e!=nil{return root,e}
 if backendName()=="ollama"{if e=installRuntime(ctx,root,p,report);e!=nil{return root,e}}else{if _,e=provisionLlamaAt(ctx,filepath.Join(root,"data"),func(n,total int64){report(map[string]any{"status":"Downloading integrated runtime","percent":pct(n,total),"detail":bytesText(n)+" / "+bytesText(total)})});e!=nil{return root,e}};if e=migrateFiles(ctx,root,files,report);e!=nil{return root,e}
 // Portable language preference is explicitly selected here, not imported
 // automatically from host history or memories.
 if _,e=os.Stat(filepath.Join(root,"data","language.txt"));os.IsNotExist(e){if e=atomicWrite(filepath.Join(root,"data","language.txt"),[]byte(languageID()));e!=nil{return root,e}}
 if e=atomicWrite(filepath.Join(root,"data","backend.txt"),[]byte(backendName()));e!=nil{return root,e}
 id,e:=newConversationID();if e!=nil{return root,e};b,_:=json.Marshal(portableManifest{1,id});if e=atomicWrite(filepath.Join(root,portableMarker),b);e!=nil{return root,e}
 return root,nil
}
func launchPortable(root string)error{args:=[]string{"--advisor"};if contains(os.Args,"--no-browser"){args=append(args,"--no-browser")};c:=exec.Command(portableExecutable(root),args...);configureUpdateProcess(c);if e:=c.Start();e!=nil{return e};return c.Process.Release()}
