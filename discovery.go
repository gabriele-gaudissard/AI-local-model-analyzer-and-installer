package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

const discoveryLimit = 120
type hubModel struct {
	ID string `json:"id"`
	ModelID string `json:"modelId"`
	Pipeline string `json:"pipeline_tag"`
	Private bool `json:"private"`
	Disabled bool `json:"disabled"`
	Gated any `json:"gated"`
	Tags []string `json:"tags"`
	GGUF struct { Total float64 `json:"total"` } `json:"gguf"`
}
var repoPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,95}/[A-Za-z0-9][A-Za-z0-9_.-]{0,95}$`)
var sizePattern = regexp.MustCompile(`(?:^|[-_])([0-9]+(?:\.[0-9]+)?)([bm])(?:[-_]|$)`)
var activePattern = regexp.MustCompile(`(?:^|[-_])a([0-9]+(?:\.[0-9]+)?)b(?:[-_]|$)`)
func hasAny(s string, words ...string) bool {
	for _, w := range words { if strings.Contains(s,w) {return true} };return false
}
func hubCandidate(row hubModel,kind string) (Model,bool) {
	id:=row.ID;if id=="" {id=row.ModelID}
	if !repoPattern.MatchString(id)||strings.Contains(id,"..")||row.Private||row.Disabled{return Model{},false}
	if row.Gated!=nil&&row.Gated!=false {return Model{},false}
	if row.Pipeline!="text-generation"&&row.Pipeline!="image-text-to-text"{return Model{},false}
	parts:=strings.SplitN(id,"/",2);author,name:=strings.ToLower(parts[0]),strings.ToLower(parts[1])
	meta:=name+" "+strings.ToLower(strings.Join(row.Tags," "))
	if hasAny(name,"mmproj","embedding","reranker","rerank","lora","adapter","audio","whisper","diffusion","tokenizer","vision-projector","-base-","-base.gguf"){return Model{},false}
	if strings.HasSuffix(name,"-base")||hasAny(meta,"text-to-image","automatic-speech-recognition","feature-extraction"){return Model{},false}
	modified:=hasAny(meta,"uncensored","abliterated","heretic","obliterated","dealign","unbound","uncensor")
	if kind=="Uncensored" {
		if !modified{return Model{},false}
	} else {
		// Standard discovery is limited to known publishers/converters and recognizable
		// instruction model families without explicit refusal-removal markers.
		if modified||!hasAny(name,"qwen","gemma","llama","mistral","ministral","deepseek","phi-","phi_","gpt-oss","granite","smollm","lfm","minicpm","nemotron","inkling","hermes"){return Model{},false}
		switch author{case "unsloth","ggml-org","qwen","bartowski","liquidai","ibm-granite","openbmb","microsoft","nvidia","mistralai":default:return Model{},false}
		if hasAny(name,"merge","dolphin","josiefied","roleplay","nsfw","distill-claude","distill-gpt"){return Model{},false}
	}
	total:=row.GGUF.Total/1e9
	if m:=sizePattern.FindStringSubmatch(name);len(m)>0 {
		x,_:=strconv.ParseFloat(m[1],64);if m[2]=="m"{x/=1000}
		if total<x{total=x}
	}
	// Prefer a conservative known lower bound for marketing names that omit
	// part of the actual parameter count; skip unknown or absurd metadata.
	if strings.Contains(name,"qwen4-35b-a3b")&&total<56{total=56}
	if total<.1||total>1000||math.IsNaN(total)||math.IsInf(total,0){return Model{},false}
	active:=total
	if m:=activePattern.FindStringSubmatch(name);len(m)>0{if x,e:=strconv.ParseFloat(m[1],64);e==nil&&x>0&&x<total{active=x}}
	// Discovery scores are conservative size-based estimates, not benchmarks.
	quality:=math.Min(8.5,math.Max(1.0,2.4+1.25*math.Log2(total+0.5)))
	code,reason:=quality-.25,quality-.15
	if hasAny(name,"coder","code-"){code=math.Min(9,quality+.6)}
	if hasAny(name,"reason","deepseek-r1"){reason=math.Min(9,quality+.4)}
	// Keep automatic thinking off for uncurated repos; chat templates vary.
	label:=parts[1];if len(label)>92{label=label[:92]+"…"}
	return Model{id,label,total,active,quality,code,reason,false},true
}
type hubQuery struct { Key, Value, Sort string }
func discoveryQueries(kind string) []hubQuery {
	if kind=="Uncensored"{
		return []hubQuery{{"search","abliterated","downloads"},{"search","heretic","downloads"},{"search","uncensored","downloads"},{"search","abliterated","lastModified"},{"search","heretic","lastModified"},{"search","uncensored","lastModified"}}
	}
	var q []hubQuery
	for _,a:=range []string{"unsloth","ggml-org","Qwen","bartowski","LiquidAI","ibm-granite","openbmb","nvidia"}{q=append(q,hubQuery{"author",a,"downloads"})}
	return q
}
func queryHub(ctx context.Context,q hubQuery) ([]hubModel,error) {
	v:=url.Values{"filter":{"gguf"},"sort":{q.Sort},"direction":{"-1"},"limit":{"100"},"full":{"true"},q.Key:{q.Value}}
	req,e:=http.NewRequestWithContext(ctx,"GET","https://huggingface.co/api/models?"+v.Encode(),nil);if e!=nil{return nil,e}
	r,e:=hfClient.Do(req);if e!=nil{return nil,e};defer r.Body.Close()
	if r.StatusCode!=200{return nil,fmt.Errorf("Hub discovery HTTP %d",r.StatusCode)}
	var rows []hubModel
	e=json.NewDecoder(io.LimitReader(r.Body,8<<20)).Decode(&rows)
	return rows,e
}
func discoverModels(ctx context.Context,kind string,h Hardware,builtIn []Model) []Model {
	queries:=discoveryQueries(kind)
	results:=make([][]hubModel,len(queries))
	var wg sync.WaitGroup
	for i,q:=range queries{wg.Add(1);go func(i int,q hubQuery){defer wg.Done();rows,e:=queryHub(ctx,q);if e==nil{results[i]=rows}}(i,q)}
	wg.Wait()
	seen:=map[string]bool{}
	for _,m:=range builtIn{seen[strings.ToLower(m.Repo)]=true}
	var out []Model
	// Round robin across sources to avoid one publisher or model family
	// monopolizing the bounded verification queue.
	for row:=0;row<100&&len(out)<discoveryLimit;row++ {
		for _,rows:=range results {
			if row>=len(rows){continue}
			m,ok:=hubCandidate(rows[row],kind);if !ok{continue}
			key:=strings.ToLower(m.Repo);if seen[key]{continue}
			// Very large models cannot fit even at the smallest supported quant.
			mem:=h.RAM;if !h.Integrated{mem+=h.VRAM}
			if mem>0&&m.Total*.28>mem*1.073741824{continue}
			if h.Disk>0&&m.Total*.28>h.Disk*1.073741824{continue}
			seen[key]=true;out=append(out,m)
			if len(out)>=discoveryLimit{break}
		}
	}
	return out
}
