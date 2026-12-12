package main

import (
 "context"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "math"
 "net"
 "net/http"
 "os"
 "path/filepath"
 "strings"
 "time"
)

// Retry only transient transport / server errors, not invalid models or disk errors.
type httpStatusError struct { Code int; Detail string }
func (e *httpStatusError) Error() string {return fmt.Sprintf("Ollama HTTP %d: %s",e.Code,e.Detail)}
var errPullInterrupted=errors.New("download ended without success confirmation; retry")
func transientPull(e error) bool {
 if errors.Is(e,context.Canceled)||errors.Is(e,context.DeadlineExceeded){return false}
 if errors.Is(e,errPullInterrupted)||errors.Is(e,io.ErrUnexpectedEOF){return true}
 var status *httpStatusError
 if errors.As(e,&status){return status.Code==408||status.Code==429||status.Code>=500}
 var ne net.Error
 if errors.As(e,&ne){return true}
 s:=strings.ToLower(e.Error())
 if strings.Contains(s,"no space")||strings.Contains(s,"disk full")||strings.Contains(s,"unauthorized")||strings.Contains(s,"not found")||strings.Contains(s,"unsupported")||strings.Contains(s,"checksum")||strings.Contains(s,"digest mismatch"){return false}
 return strings.Contains(s,"unexpected eof")||strings.Contains(s,"connection reset")||strings.Contains(s,"connection refused")||strings.Contains(s,"network error")||strings.Contains(s,"timeout")||strings.Contains(s,"temporary failure")||strings.Contains(s,"max retries exceeded")
}
func retryPull(ctx context.Context,attempt func(context.Context,func(PullEvent))error,onEvent func(PullEvent),delays []time.Duration)error{
 for i:=0;;i++{
  if e:=ctx.Err();e!=nil{return e}
  e:=attempt(ctx,onEvent)
  if e==nil{return nil}
  if i>=len(delays)||!transientPull(e)||ctx.Err()!=nil{return e}
  onEvent(PullEvent{Status:fmt.Sprintf("Connection interrupted. Retrying download (%d/%d)...",i+1,len(delays))})
  timer:=time.NewTimer(delays[i])
  select{case <-ctx.Done():timer.Stop();return ctx.Err();case <-timer.C:}
 }
}
func pullResilient(ctx context.Context,onEvent func(PullEvent))error {
 return retryPull(ctx,pull,onEvent,[]time.Duration{2*time.Second,5*time.Second,10*time.Second})
}

// A conservative approximate budget, not an exact tokenizer. Never cut the
// current prompt, and remove old complete turns rather than individual replies.
func prepareMessages(c Config,m []Message)([]Message,error){
 if len(m)==0{return m,nil}
 limit:=c.Options.NumCtx-c.Options.NumPredict-192
 if limit<256{limit=256}
 cost:=func(x Message)int{return (len(x.Content)+2)/3+24}
 end:=len(m)-1
 if cost(m[end])>limit{return nil,fmt.Errorf("Message is too long for the saved context. Shorten it or install a model with a larger context.")}
 start:=end
 remaining:=limit-cost(m[end])
 for start>=2{
  if m[start-2].Role!="user"||m[start-1].Role!="assistant"{break}
  n:=cost(m[start-2])+cost(m[start-1]);if n>remaining{break};remaining-=n;start-=2
 }
 if start==1&&m[0].Role=="system"&&cost(m[0])<=remaining{return append([]Message{m[0]},m[start:]...),nil}
 return m[start:],nil
}
func atomicWrite(path string,b []byte)error{
 if e:=os.MkdirAll(filepath.Dir(path),0700);e!=nil{return e}
 f,e:=os.CreateTemp(filepath.Dir(path),".localai-config-*");if e!=nil{return e}
 defer os.Remove(f.Name())
 if e=f.Chmod(0600);e==nil{_,e=f.Write(b)}
 if e==nil{e=f.Sync()};ce:=f.Close();if e==nil{e=ce};if e!=nil{return e}
 return os.Rename(f.Name(),path)
}
func readSavedConfig()(Config,error){
 b,e:=os.ReadFile(configPath());if e!=nil{return Config{},e}
 var v Config
 if e=json.Unmarshal(b,&v);e!=nil{return Config{},e}
 if v.Model!=modelName&&(!universal()||!validModelTag(v.Model)){return Config{},fmt.Errorf("Invalid saved model tag")}
 o:=v.Options
 if o.NumCtx<2048||o.NumCtx>16384||o.NumPredict<1||o.NumPredict>=o.NumCtx||o.NumThread<0||o.NumThread>1024||o.Temperature<0||o.Temperature>2||o.TopP<0||o.TopP>1||o.TopK<0||o.TopK>1024||o.RepeatPenalty<0||o.RepeatPenalty>3||math.IsNaN(o.Temperature){return Config{},fmt.Errorf("Invalid saved generation settings")}
 return v,nil
}
func validModelTag(tag string)bool{
 if !strings.HasPrefix(tag,"hf.co/"){return false}
 r,q,ok:=strings.Cut(strings.TrimPrefix(tag,"hf.co/"),":");if !ok||!repoPattern.MatchString(r)||strings.Contains(r,".."){return false}
 for _,v:=range quants{if q==v.Name{return true}}
 return false
}
// Ask the installed engine about supported capabilities and native context.
// Missing metadata is not evidence that a feature is supported.
func inspectInstalled(ctx context.Context,c Config)Config{
 q,cancel:=context.WithTimeout(ctx,10*time.Second);defer cancel()
 r,e:=api(q,"POST","/api/show",map[string]string{"model":c.Model});if e!=nil{return c};defer r.Body.Close()
 var v struct{Capabilities []string `json:"capabilities"`;Info map[string]any `json:"model_info"`}
 if json.NewDecoder(io.LimitReader(r.Body,4<<20)).Decode(&v)!=nil{return c}
 if len(v.Capabilities)>0 {
  c.ThinkKnown=true;c.ThinkSupported=false
  for _,x:=range v.Capabilities{if strings.EqualFold(x,"thinking"){c.ThinkSupported=true}}
  c.Think=c.Think&&c.ThinkSupported
 }
 arch,_:=v.Info["general.architecture"].(string)
 if arch!=""{if n,ok:=v.Info[arch+".context_length"].(float64);ok&&n>=512&&n<float64(c.Options.NumCtx){
  c.Options.NumCtx=int(n);c.Options.NumPredict=min(c.Options.NumPredict,max(128,c.Options.NumCtx/2))
 }}
 return c
}
func supportsThinking(c Config)bool{
 if c.ThinkKnown{return c.ThinkSupported}
 return modelSupportsThink(c.Model)
}
func saveTranscript(text string)(string,error){
 dir:=filepath.Join(appDir(),"chats");if e:=os.MkdirAll(dir,0700);e!=nil{return "",e}
 f,e:=os.CreateTemp(dir,"chat-"+time.Now().Format("20060102-150405")+"-*.txt");if e!=nil{return "",e}
 if e=f.Chmod(0600);e==nil{_,e=f.WriteString(text)}
 ce:=f.Close();if e==nil{e=ce};if e!=nil{_ = os.Remove(f.Name());return "",e}
 return f.Name(),nil
}
