package main
import("context";"encoding/json";"fmt";"io";"net/http";"net/url";"os";"path/filepath";"strings")
func installLlamaCandidate(ctx context.Context,c Candidate,cfg Config,send func(any))error{
 // Fetch commit-pinned source and LFS SHA-256; mutable branch names are not used in downloads.
 req,e:=http.NewRequestWithContext(ctx,"GET","https://huggingface.co/api/models/"+c.Model.Repo+"?blobs=true",nil);if e!=nil{return e}
 r,e:=hfClient.Do(req);if e!=nil{return e};defer r.Body.Close();if r.StatusCode!=200{return fmt.Errorf("Model metadata HTTP %d",r.StatusCode)}
 var meta struct{SHA string `json:"sha"`;Files []struct{Name string `json:"rfilename"`;LFS struct{SHA256 string `json:"sha256"`;Size int64 `json:"size"`} `json:"lfs"`} `json:"siblings"`}
 if e=json.NewDecoder(io.LimitReader(r.Body,8<<20)).Decode(&meta);e!=nil{return e};if len(meta.SHA)!=40{return fmt.Errorf("Invalid model revision")}
 type selected struct{Name,Hash string;Size int64};var matches []selected
 for _,f:=range meta.Files{n:=strings.ToUpper(f.Name);q:=strings.ToUpper(c.Quant.Name);if strings.Contains(n,"MMPROJ")||strings.Contains(n,"/"){continue};if strings.HasSuffix(n,"."+q+".GGUF")||strings.HasSuffix(n,"-"+q+".GGUF")||strings.HasSuffix(n,"_"+q+".GGUF"){matches=append(matches,selected{f.Name,f.LFS.SHA256,f.LFS.Size})}}
 if len(matches)!=1||!hashPattern.MatchString(matches[0].Hash)||matches[0].Size<=0{return fmt.Errorf("Model file or trustworthy integrity metadata unavailable")}
 f:=matches[0];if isPortable(){free,fs,e:=portableDisk(portableRoot);if e!=nil||free<uint64(f.Size)*2||f.Size>=4<<30&&strings.EqualFold(fs,"FAT32"){return fmt.Errorf("Insufficient portable storage or unsupported filesystem")}}
 path:=filepath.Join(appDir(),"downloads",f.Hash+".gguf")
 send(map[string]any{"status":"Downloading GGUF for integrated backend","detail":bytesText(f.Size)})
 if e=downloadVerified(ctx,"https://huggingface.co/"+c.Model.Repo+"/resolve/"+url.PathEscape(meta.SHA)+"/"+url.PathEscape(f.Name),path,f.Hash,f.Size,func(n,total int64){send(map[string]any{"status":"Downloading GGUF for integrated backend","percent":pct(n,total),"completed":n,"total":total,"detail":bytesText(n)+" / "+bytesText(total)})});e!=nil{return e}
 if e=importLlama(ctx,path,cfg.Model,func(status string){send(map[string]any{"status":status})});e!=nil{return e}
 m,e:=findLlamaModel(cfg.Model);if e!=nil{return e};m.SourceRepo=c.Model.Repo;m.SourceRevision=meta.SHA;m.SourceFile=f.Name;if e=saveLlamaModel(m);e!=nil{return e};_=os.Remove(path);if _,e=provisionLlama(ctx,func(n,total int64){send(map[string]any{"status":"Downloading integrated runtime","percent":pct(n,total),"completed":n,"total":total})});e!=nil{return e}
 if e=saveConfig(cfg);e!=nil{return e};_,e=installChatShortcut();return e
}
