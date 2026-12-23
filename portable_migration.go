package main

import(
 "context";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"io";"os";"path/filepath";"regexp";"runtime";"sort";"strings";"time"
)
type migrationRequest struct{Models,Settings,History,Memories,Resume,SelectionExplicit bool;ModelNames []string;ModelDirectory string;ManifestPaths []string}
type migrationFile struct{Source,Relative,Hash string;Size int64}
var blobDigest=regexp.MustCompile("^sha256:[a-f0-9]{64}$")
func hostModelDir()string{if p:=os.Getenv("OLLAMA_MODELS");filepath.IsAbs(p){return p};home,e:=os.UserHomeDir();if e!=nil{return ""};return filepath.Join(home,".ollama","models")}
func fullDigest(ctx context.Context,p string)(string,error){f,e:=os.Open(p);if e!=nil{return "",e};defer f.Close();h:=sha256.New();_,e=io.Copy(h,cancelReader{ctx,f});return hex.EncodeToString(h.Sum(nil)),e}
func regularBelow(root,rel string)(string,os.FileInfo,error){
 if filepath.IsAbs(rel)||rel=="."||rel==".."||strings.HasPrefix(rel,".."+string(os.PathSeparator)){return "",nil,fmt.Errorf("Invalid migration path")}
 p:=filepath.Join(root,rel);resolved,e:=filepath.EvalSymlinks(p);if e!=nil{return "",nil,e};base,e:=filepath.EvalSymlinks(root);if e!=nil{return "",nil,e};inside,e:=filepath.Rel(base,resolved);if e!=nil||inside==".."||strings.HasPrefix(inside,".."+string(os.PathSeparator)){return "",nil,fmt.Errorf("Invalid migration path")};expected:=filepath.Clean(filepath.Join(base,rel));actual:=filepath.Clean(resolved);same:=actual==expected;if runtime.GOOS=="windows"{same=strings.EqualFold(actual,expected)};if !same{return "",nil,fmt.Errorf("Symbolic link in migration source")}
 st,e:=os.Lstat(p);if e!=nil||!st.Mode().IsRegular(){return "",nil,fmt.Errorf("Invalid migration file")};return p,st,nil
}
func collectMigration(req migrationRequest)([]migrationFile,error){
 out:=[]migrationFile{};seen:=map[string]bool{}
 add:=func(root,rel,dest,hash string)error{src,st,e:=regularBelow(root,rel);if e!=nil{return e};if !seen[dest]{seen[dest]=true;out=append(out,migrationFile{src,dest,hash,st.Size()})};return nil}
 walk:=func(root,sub,dest string)error{p:=filepath.Join(root,sub);if _,e:=os.Stat(p);os.IsNotExist(e){return nil};return filepath.WalkDir(p,func(path string,d os.DirEntry,e error)error{if e!=nil{return e};if d.IsDir(){if sub=="memory"&&(d.Name()=="backups"||d.Name()=="quarantine"){return filepath.SkipDir};return nil};if !strings.HasSuffix(path,".json"){return nil};if sub=="memory"{if handled,e:=validateMemoryAuxiliary(path);handled{if e!=nil{return e};rel,e:=filepath.Rel(root,path);if e!=nil{return e};return add(root,rel,filepath.Join(dest,rel),"")};parts:=strings.Split(filepath.ToSlash(path),"/");control:="";if len(parts)>1{control=parts[len(parts)-2]};if control=="forgotten"{store:=memoryStore{Dir:filepath.Dir(filepath.Dir(path))};if _,e:=store.deletions();e!=nil{return e};rel,e:=filepath.Rel(root,path);if e!=nil{return e};return add(root,rel,filepath.Join(dest,rel),"")};if control=="copies"{store:=memoryStore{Dir:filepath.Dir(filepath.Dir(path))};if _,e:=store.copyLocations(strings.TrimSuffix(d.Name(),".json"));e!=nil{return e};rel,e:=filepath.Rel(root,path);if e!=nil{return e};return add(root,rel,filepath.Join(dest,rel),"")};raw,e:=os.ReadFile(path);if e!=nil{return e};var m memoryRecord;if json.Unmarshal(raw,&m)!=nil||!validMemory(m){return fmt.Errorf("Invalid memory migration record")}};rel,e:=filepath.Rel(root,path);if e!=nil{return e};return add(root,rel,filepath.Join(dest,rel),"")})}
 if req.Models&&backendName()=="llama.cpp"{
  root:=filepath.Join(appDir(),"gguf");if req.ModelDirectory!=""{root=req.ModelDirectory};entries,e:=os.ReadDir(root);if e!=nil{return nil,e}
  selected:=map[string]bool{};found:=map[string]bool{};for _,name:=range req.ModelNames{selected[name]=true};if req.SelectionExplicit&&len(selected)==0{return nil,fmt.Errorf("Select at least one installed model")}
  for _,f:=range entries{if f.IsDir()||!strings.HasSuffix(f.Name(),".json"){continue};raw,e:=os.ReadFile(filepath.Join(root,f.Name()));if e!=nil{return nil,e};var m ggufModel
   if len(raw)>1<<20||json.Unmarshal(raw,&m)!=nil||!hashPattern.MatchString(m.Hash)||m.File!=m.Hash+".gguf"{return nil,fmt.Errorf("Invalid GGUF model registry")};if len(selected)>0&&!selected[m.Name]{continue};found[m.Name]=true
   if e=add(root,m.File,filepath.Join("data","gguf",m.File),m.Hash);e!=nil{return nil,e};if e=add(root,f.Name(),filepath.Join("data","gguf",f.Name()),digest(raw));e!=nil{return nil,e}
   if m.ProjectorFile!=""{if !hashPattern.MatchString(m.ProjectorHash)||m.ProjectorFile!=m.ProjectorHash+".gguf"{return nil,fmt.Errorf("Invalid GGUF projector registry")};if e=add(root,m.ProjectorFile,filepath.Join("data","gguf",m.ProjectorFile),m.ProjectorHash);e!=nil{return nil,e}}
  };for name:=range selected{if !found[name]{return nil,fmt.Errorf("Selected model missing: %s",name)}}

 }
 if req.Models&&backendName()!="llama.cpp"{
  root:=req.ModelDirectory;if root==""{root=hostModelDir()};if !filepath.IsAbs(root){return nil,fmt.Errorf("Invalid model storage directory")};root=filepath.Clean(root);if resolved,e:=filepath.EvalSymlinks(root);e==nil{root=resolved}else{return nil,e}
  if req.SelectionExplicit&&len(req.ManifestPaths)==0{return nil,fmt.Errorf("Select at least one installed model")};selected:=map[string]bool{};for _,p:=range req.ManifestPaths{selected[filepath.ToSlash(filepath.Clean(p))]=true};found:=map[string]bool{}
  e:=filepath.WalkDir(filepath.Join(root,"manifests"),func(path string,d os.DirEntry,e error)error{
   if e!=nil{return e};if d.IsDir(){return nil};rel,e:=filepath.Rel(root,path);if e!=nil{return e};if len(selected)>0&&!selected[filepath.ToSlash(rel)]{return nil};found[filepath.ToSlash(rel)]=true
   src,st,e:=regularBelow(root,rel);if e!=nil||st.Size()>2<<20{return fmt.Errorf("Invalid model manifest")};raw,e:=os.ReadFile(src);if e!=nil{return e}
   type layer struct{Digest string;Size int64};var m struct{Config layer;Layers []layer}
   if json.Unmarshal(raw,&m)!=nil||len(m.Layers)==0||len(m.Layers)>10000{return fmt.Errorf("Invalid model manifest")}
   for _,l:=range append(m.Layers,m.Config){if !blobDigest.MatchString(l.Digest)||l.Size<0{return fmt.Errorf("Invalid model blob digest")};blob:=filepath.Join("blobs",strings.Replace(l.Digest,":","-",1));p,st,e:=regularBelow(root,blob);if e!=nil||st.Size()!=l.Size{return fmt.Errorf("Missing or incomplete model blob: %s",p)};if e=add(root,blob,filepath.Join("models",blob),strings.TrimPrefix(l.Digest,"sha256:"));e!=nil{return e}}
   return add(root,rel,filepath.Join("models",rel),digest(raw))
  });if e!=nil{return nil,e};for p:=range selected{if !found[p]{return nil,fmt.Errorf("Selected model manifest missing: %s",p)}}
 }
 host:=hostAppDir()
 if req.Settings{for _,p:=range []string{"config.json","language.txt","chat-model.txt","auto-update.txt","acceleration.txt","backend-models.json"}{if _,e:=os.Stat(filepath.Join(host,p));e==nil{if e=add(host,p,filepath.Join("data",p),"");e!=nil{return nil,e}}};for _,p:=range []string{"profiles","recommended"}{if e:=walk(host,p,"data");e!=nil{return nil,e}}}
 if req.History{if e:=walk(host,"history","data");e!=nil{return nil,e}}
 if req.Memories{if e:=walk(host,"memory","data");e!=nil{return nil,e}}
 // Complete blobs before publishing manifests.
 sort.SliceStable(out,func(i,j int)bool{return strings.HasPrefix(filepath.ToSlash(out[i].Relative),"models/blobs/")&&!strings.HasPrefix(filepath.ToSlash(out[j].Relative),"models/blobs/")})
 return out,nil
}
func migrationSize(files []migrationFile)int64{var n int64;for _,f:=range files{n+=f.Size};return n}
func migrateFiles(ctx context.Context,root string,files []migrationFile,report func(map[string]any))error{
 q,cancel:=context.WithCancel(ctx);defer cancel();lock,e:=lockStorage(q,filepath.Join(root,"migration.lock"));if e!=nil{return e};defer lock.Close()
 progress,e:=readMigrationProgress(root);if e!=nil{return e}
 var done int64;total:=migrationSize(files);meter:=transferMeter{};meter.sample(time.Now(),0,total)
 for _,f:=range files{
  if e=ctx.Err();e!=nil{return e};hash:=f.Hash;if hash==""{hash,e=fullDigest(ctx,f.Source);if e!=nil{return e}}
  rel:=filepath.Clean(f.Relative);if filepath.IsAbs(rel)||rel==".."||strings.HasPrefix(rel,".."+string(os.PathSeparator)){return fmt.Errorf("Invalid migration destination")}
  if prior,ok:=progress.Files[filepath.ToSlash(rel)];ok&&prior!=hash{return fmt.Errorf("Migration source changed since checkpoint")}
  progress.Files[filepath.ToSlash(rel)]=hash;raw,_:=json.Marshal(progress);if e=atomicWrite(filepath.Join(root,"migration-progress.json"),raw);e!=nil{return e}
  if strings.HasSuffix(rel,".json"){raw,e:=os.ReadFile(f.Source);if e!=nil||!json.Valid(raw){return fmt.Errorf("Invalid JSON migration source: %s",rel)}}
  dst:=filepath.Join(root,rel);if e=migrateResumableFile(ctx,f.Source,dst,hash,func(n int64){done+=n;now:=time.Now();meter.sample(now,done,total);report(map[string]any{"status":"Migrating selected files","percent":pct(done,total),"detail":bytesText(done)+" / "+bytesText(total)+" · "+meter.status(now)})});e!=nil{return e}
  if strings.HasPrefix(filepath.ToSlash(rel),"data/memory/"){if e=recordMigratedMemoryOrigin(f.Source,dst);e!=nil{return e}}
 }
 return nil
}
