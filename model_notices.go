package main
import("context";"encoding/json";"fmt";"io";"net/http";"net/url";"os";"path/filepath")
// Retain the publisher's license/notices beside prepared weights, without sending
// conversation content or local paths to the model repository.
func saveModelNotices(ctx context.Context,repo,revision,hash string)error{
 if !repoPattern.MatchString(repo)||len(revision)!=40||!hashPattern.MatchString(hash){return fmt.Errorf("Invalid model notice provenance")}
 root:=filepath.Join(appDir(),"licenses","models",hash);marker:=filepath.Join(root,"SOURCE.json");if raw,e:=os.ReadFile(marker);e==nil{var prior struct{Revision string};if json.Unmarshal(raw,&prior)==nil&&prior.Revision==revision{return nil}}
 type notice struct{Name,Hash string};files:=[]notice{}
 for _,name:=range []string{"LICENSE","LICENSE.md","LICENSE.txt","NOTICE","NOTICE.md","README.md"}{req,e:=http.NewRequestWithContext(ctx,"GET","https://huggingface.co/"+repo+"/resolve/"+url.PathEscape(revision)+"/"+name,nil);if e!=nil{return e};r,e:=hfClient.Do(req);if e!=nil{return e};if r.StatusCode==404{r.Body.Close();continue};if r.StatusCode!=200{r.Body.Close();return fmt.Errorf("Model notice HTTP %d",r.StatusCode)};raw,e:=io.ReadAll(io.LimitReader(r.Body,(1<<20)+1));r.Body.Close();if e!=nil{return e};if len(raw)>1<<20{return fmt.Errorf("Model notice exceeds size limit")};if e=atomicWrite(filepath.Join(root,name),raw);e!=nil{return e};files=append(files,notice{name,digest(raw)})}
 raw,_:=json.MarshalIndent(map[string]any{"Schema":1,"Repository":repo,"Revision":revision,"WeightSHA256":hash,"Notices":files,"Integrity":"HTTPS from commit-pinned publisher repository; these notice digests record local integrity, not a publisher signature"},"","  ");return atomicWrite(marker,raw)
}
