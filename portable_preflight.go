package main
import("encoding/json";"fmt";"net/http";"os";"path/filepath";"strings")
type migrationChoice struct{ID,Name string;Size int64}
func migrationChoices(directory string)([]migrationChoice,error){
 out:=[]migrationChoice{};if backendName()=="llama.cpp"{root:=directory;if root==""{root=filepath.Join(appDir(),"gguf")};files,e:=os.ReadDir(root);if os.IsNotExist(e){return out,nil};if e!=nil{return out,e};for _,f:=range files{if f.IsDir()||!strings.HasSuffix(f.Name(),".json"){continue};raw,e:=os.ReadFile(filepath.Join(root,f.Name()));if e!=nil{return out,e};var m ggufModel;if len(raw)>1<<20||json.Unmarshal(raw,&m)!=nil||!hashPattern.MatchString(m.Hash)||m.File!=m.Hash+".gguf"{return nil,fmt.Errorf("Invalid GGUF model registry")};out=append(out,migrationChoice{m.Name,m.Name,m.Size})};return out,nil}
 root:=directory;if root==""{root=hostModelDir()};e:=filepath.WalkDir(filepath.Join(root,"manifests"),func(p string,d os.DirEntry,e error)error{if e!=nil{return e};if d.IsDir(){return nil};rel,e:=filepath.Rel(root,p);if e!=nil{return e};out=append(out,migrationChoice{filepath.ToSlash(rel),filepath.ToSlash(strings.TrimPrefix(rel,"manifests"+string(os.PathSeparator))),0});return nil});if os.IsNotExist(e){return out,nil};return out,e
}
func registerPortablePreflight(mux *http.ServeMux,s *session){
 mux.HandleFunc("/api/portable/migration-options",func(w http.ResponseWriter,r *http.Request){var a struct{Directory string};if e:=decode(w,r,&a);e!=nil{problem(w,e);return};rows,e:=migrationChoices(a.Directory);if e!=nil{problem(w,e);return};jsonOut(w,map[string]any{"Choices":rows,"Backend":backendName()})})
 mux.HandleFunc("/api/portable/plan",func(w http.ResponseWriter,r *http.Request){
 var a struct{Destination,Tag string;Migration migrationRequest;InstallSelected,AcceptedExperimental bool;Index int};if e:=decode(w,r,&a);e!=nil{problem(w,e);return};if !a.AcceptedExperimental{problem(w,fmt.Errorf("Portable experimental notice must be accepted"));return}
 if !filepath.IsAbs(a.Destination){problem(w,fmt.Errorf("Select an absolute portable directory"));return};st,e:=os.Stat(a.Destination);if e!=nil||!st.IsDir(){problem(w,fmt.Errorf("Select an existing portable directory"));return}
 files,e:=collectMigration(a.Migration);if e!=nil{problem(w,e);return};need:=int64(512<<20)+migrationSize(files);if backendName()=="ollama"{p,e:=runtimeArchive();if e!=nil{problem(w,e);return};need=p.Size*4+migrationSize(files)}
 if a.InstallSelected{s.Lock();if a.Index<0||a.Index>=len(s.candidates)||!s.candidates[a.Index].Verified||s.candidates[a.Index].Tag()!=a.Tag{s.Unlock();problem(w,fmt.Errorf("Select a live-verified candidate."));return};need+=int64(s.candidates[a.Index].Size*(1<<30)*1.15);s.Unlock()}
 free,fs,e:=portableDisk(a.Destination);if e!=nil{problem(w,e);return};if strings.EqualFold(fs,"FAT32")||strings.EqualFold(fs,"vfat"){problem(w,fmt.Errorf("Insufficient portable storage or unsupported filesystem"));return};if free<uint64(need){problem(w,fmt.Errorf("Insufficient portable storage or unsupported filesystem"));return}
 probe,e:=os.CreateTemp(a.Destination,".localai-write-check-");if e!=nil{problem(w,e);return};probe.Close();os.Remove(probe.Name());if fs==""{fs="unknown"};jsonOut(w,map[string]any{"Required":need,"Available":free,"Filesystem":fs,"Files":len(files)})
 })
}
