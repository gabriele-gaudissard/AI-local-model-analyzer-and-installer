package main
import("context";"errors";"io";"strings";"testing";"time";"os";"net/http")
func TestRetryTransient(t *testing.T){
 n:=0; e:=retryPull(context.Background(),func(context.Context,func(PullEvent))error{n++;if n<3{return io.ErrUnexpectedEOF};return nil},func(PullEvent){},[]time.Duration{0,0})
 if e!=nil||n!=3{t.Fatal(n,e)}
 n=0;e=retryPull(context.Background(),func(context.Context,func(PullEvent))error{n++;return &httpStatusError{404,"not found"}},func(PullEvent){},[]time.Duration{0,0})
 if e==nil||n!=1{t.Fatal(n,e)}
}
func TestRetryCancellation(t *testing.T){
 ctx,cancel:=context.WithCancel(context.Background());n:=0
 e:=retryPull(ctx,func(context.Context,func(PullEvent))error{n++;return io.ErrUnexpectedEOF},func(PullEvent){cancel()},[]time.Duration{time.Hour})
 if !errors.Is(e,context.Canceled)||n!=1{t.Fatal(n,e)}
}
func TestContextBudget(t *testing.T){
 c:=defaults();c.Options.NumCtx=2048;c.Options.NumPredict=1024
 m:=[]Message{{Role:"user",Content:strings.Repeat("x",2400)},{Role:"assistant",Content:"old"},{Role:"user",Content:"recent"},{Role:"assistant",Content:"answer"},{Role:"user",Content:"latest"}}
 got,e:=prepareMessages(c,m);if e!=nil||len(got)!=3||got[0].Content!="recent"||got[2].Content!="latest"{t.Fatal(got,e)}
 if _,e=prepareMessages(c,[]Message{{Role:"user",Content:strings.Repeat("x",10000)}});e==nil{t.Fatal("oversized prompt accepted")}
}
func TestInstalledCapabilities(t *testing.T){
 stub(t,200,`{"capabilities":["completion"],"model_info":{"general.architecture":"qwen3","qwen3.context_length":4096}}`,nil)
 c:=defaults();c.Think=true;c.Options.NumCtx=8192;c.Options.NumPredict=4096
 c=inspectInstalled(context.Background(),c)
 if !c.ThinkKnown||supportsThinking(c)||c.Think||c.Options.NumCtx!=4096||c.Options.NumPredict!=2048{t.Fatal(c)}
}
func TestAtomicConfigAndExport(t *testing.T){
 t.Setenv("LOCALAPPDATA",t.TempDir())
 c:=defaults();if e:=saveConfig(c);e!=nil{t.Fatal(e)}
 c.Options.Temperature=.25;if e:=saveConfig(c);e!=nil{t.Fatal(e)}
 v,e:=readSavedConfig();if e!=nil||v!=c{t.Fatal(v,e)}
 path,e:=saveTranscript("local test");if e!=nil{t.Fatal(e)}
 b,e:=os.ReadFile(path);if e!=nil||string(b)!="local test"{t.Fatal(string(b),e)}
 if e=os.WriteFile(configPath(),[]byte("broken"),0600);e!=nil{t.Fatal(e)}
 if _,e=readSavedConfig();e==nil{t.Fatal("corrupt config accepted")}
}

func TestFreshCandidate(t *testing.T){
 old:=hfClient;defer func(){hfClient=old}()
 hfClient=&http.Client{Transport:mockRT(func(r *http.Request)(*http.Response,error){
 return &http.Response{StatusCode:200,Body:io.NopCloser(strings.NewReader(`[{"path":"x.Q4_K_M.gguf","size":3000000000,"type":"file"}]`))},nil
 })}
 c:=Candidate{Model:Model{Repo:"test/test"},Quant:Quant{Name:"Q4_K_M"},Size:3,Verified:true}
 if e:=recheckCandidate(context.Background(),c);e!=nil{t.Fatal(e)}
 c.Size=2;if e:=recheckCandidate(context.Background(),c);e==nil{t.Fatal("changed size accepted")}
}
