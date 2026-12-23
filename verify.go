package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"
	"sync"
)

type HFFile struct {
	Path string `json:"path"`
	Size int64  `json:"size"`
	Type string `json:"type"`
}

var hfClient = &http.Client{Timeout: 12 * time.Second,CheckRedirect:func(r *http.Request,via []*http.Request)error{if r.URL.Scheme!="https"||len(via)>8{return fmt.Errorf("Unsafe model metadata redirect")};return nil}}

type sizeCacheEntry struct{ sizes map[string]float64; at time.Time }
var sizeCache=struct{sync.Mutex; entries map[string]sizeCacheEntry}{entries:map[string]sizeCacheEntry{}}
func cachedSizes(ctx context.Context,repo string)(map[string]float64,error){
 sizeCache.Lock();v,ok:=sizeCache.entries[repo];sizeCache.Unlock()
 if ok&&time.Since(v.at)<10*time.Minute{return v.sizes,nil}
 sizes,e:=sizesFor(ctx,repo)
 if e==nil&&len(sizes)>0{sizeCache.Lock();if len(sizeCache.entries)>=512{sizeCache.entries=map[string]sizeCacheEntry{}};sizeCache.entries[repo]=sizeCacheEntry{sizes,time.Now()};sizeCache.Unlock()}
 return sizes,e
}
func sizesFor(ctx context.Context, repo string) (map[string]float64, error) {
	req, e := http.NewRequestWithContext(ctx, "GET", "https://huggingface.co/api/models/"+repo+"/tree/main", nil)
	if e != nil {
		return nil, e
	}
	r, e := hfClient.Do(req)
	if e != nil {
		return nil, e
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil, fmt.Errorf("Hugging Face HTTP %d", r.StatusCode)
	}
	var files []HFFile
	if e = json.NewDecoder(io.LimitReader(r.Body, 8<<20)).Decode(&files); e != nil {
		return nil, e
	}
	result := map[string]float64{}
	ambiguous:=map[string]bool{}
	ordered:=append([]Quant(nil),quants...)
	sort.SliceStable(ordered,func(i,j int)bool{return len(ordered[i].Name)>len(ordered[j].Name)})
	for _, f := range files {
		n := strings.ToUpper(f.Path)
		if f.Type != "file" || f.Size <= 0 || strings.Contains(n, "MMPROJ") || strings.Contains(n, "/") {
			continue
		}
		for _, q := range ordered {
			if strings.HasSuffix(n, "."+q.Name+".GGUF") || strings.HasSuffix(n, "-"+q.Name+".GGUF") || strings.HasSuffix(n, "_"+q.Name+".GGUF") {
				if _,exists:=result[q.Name];exists{ambiguous[q.Name]=true}
				result[q.Name] = float64(f.Size) / 1e9
				break
			}
		}
	}
	for q:=range ambiguous{delete(result,q)}
	return result, nil
}
func verifiedRank(h Hardware, use, priority string, progress func(int, int)) ([]Candidate, int) {
	cs,n,_:=verifiedRankType(h, use, priority, "Uncensored", progress)
	return cs,n
}
func verifiedRankType(h Hardware, use, priority, kind string, progress func(int, int)) ([]Candidate, int, int) {
	builtIn := modelCatalog(kind)
	progress(0,0)
	discoveryCtx,stopDiscovery:=context.WithTimeout(context.Background(),12*time.Second)
	extra:=discoverModels(discoveryCtx,kind,h,builtIn)
	stopDiscovery()
	catalog:=append(append([]Model(nil),builtIn...),extra...)
	type report struct {
		m Model
		s map[string]float64
		e error
	}
	ch := make(chan report, len(catalog))
	sem := make(chan struct{}, 12)
	ctx, cancel := context.WithTimeout(context.Background(), 85*time.Second)
	defer cancel()
	for _, m := range catalog {
		go func(m Model) { sem <- struct{}{}; s, e := cachedSizes(ctx, m.Repo); <-sem; ch <- report{m, s, e} }(m)
	}
	var result []Candidate
	checked := 0
	for i := 0; i < len(catalog); i++ {
		r := <-ch
		if r.e == nil && len(r.s)>0 {
			checked++
			for _, q := range quants {
				if size, ok := r.s[q.Name]; ok {
					if c, yes := fit(h, r.m, q, size, use, priority); yes {
						c.Verified = true
						result = append(result, c)
					}
				}
			}
		}
		progress(i+1, len(catalog))
	}
	sort.SliceStable(result, func(i, j int) bool { if result[i].Score==result[j].Score{return result[i].Tag()<result[j].Tag()};return result[i].Score > result[j].Score })
	return result, checked, len(catalog)
}

// The cached ranking is advisory; check the selected file against fresh metadata
// before starting any new download. Previously installed models need no recheck.
func recheckCandidate(ctx context.Context,c Candidate)error{
 sizes,e:=sizesFor(ctx,c.Model.Repo);if e!=nil{return fmt.Errorf("Could not recheck selected model: %w. Retry when Hugging Face is reachable.",e)}
 size,ok:=sizes[c.Quant.Name]
 if !ok||size!=c.Size{return fmt.Errorf("Model file availability or size changed. Reopen the advisor and analyze again.")}
 return nil
}
