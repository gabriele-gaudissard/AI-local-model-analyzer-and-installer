package main

import (
 "context"
 "io"
 "net/http"
 "strings"
 "testing"
)
func TestHubCandidate(t *testing.T){
 good:=hubModel{ID:"unsloth/Qwen3-8B-GGUF",Pipeline:"text-generation"}
 if m,ok:=hubCandidate(good,"Standard");!ok||m.Total!=8{t.Fatal(m,ok)}
 good.ID="unsloth/Qwen3-8B-heretic-GGUF"
 if _,ok:=hubCandidate(good,"Standard");ok{t.Fatal("modified in standard")}
 if _,ok:=hubCandidate(good,"Uncensored");!ok{t.Fatal("missing modified")}
 good.ID="unsloth/Qwen3-8B-embedding-GGUF"
 if _,ok:=hubCandidate(good,"Standard");ok{t.Fatal("embedding")}
 good.ID="unknown/Qwen3-8B-GGUF"
 if _,ok:=hubCandidate(good,"Standard");ok{t.Fatal("unknown standard publisher")}
 good.ID="unsloth/Qwen3-8B-GGUF";good.Gated="auto"
 if _,ok:=hubCandidate(good,"Standard");ok{t.Fatal("gated")}
 good.Gated=false;good.ID="unsloth/Qwen4-35B-A3B-GGUF"
 if m,ok:=hubCandidate(good,"Standard");!ok||m.Total!=56||m.Active!=3{t.Fatal(m,ok)}
}
func TestDiscoveryDedupAndBudget(t *testing.T){
 old:=hfClient;defer func(){hfClient=old}()
 hfClient=&http.Client{Transport:mockRT(func(r *http.Request)(*http.Response,error){
 return &http.Response{StatusCode:200,Body:io.NopCloser(strings.NewReader(`[{"id":"unsloth/Qwen3-8B-GGUF","pipeline_tag":"text-generation"},{"id":"unsloth/Qwen3-8B-GGUF","pipeline_tag":"text-generation"},{"id":"unsloth/Qwen3-235B-A22B-GGUF","pipeline_tag":"text-generation"}]`))},nil
 })}
 result:=discoverModels(context.Background(),"Standard",Hardware{RAM:16,Disk:30},nil)
 if len(result)!=1||result[0].Total!=8{t.Fatal(result)}
}
