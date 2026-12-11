package main

import (
	"context"
	"io"
	"math"
	"net/http"
	"strings"
	"testing"
)

func TestIntegratedDoesNotDoubleCount(t *testing.T) {
	h := Hardware{RAM: 8, VRAM: 16, Disk: 200, Cores: 8, Integrated: true}
	for _, c := range rank(h, "Daily use", "Balanced") {
		if c.VRAM != 0 || c.RAM > 8*1.073741824-4 {
			t.Fatalf("invalid %+v", c)
		}
	}
}
func TestNoFit(t *testing.T) {
	if len(rank(Hardware{RAM: 2, Disk: 100, Cores: 2}, "Daily use", "Balanced")) != 0 {
		t.Fatal("low RAM")
	}
}
func TestDiskLimit(t *testing.T) {
	if len(rank(Hardware{RAM: 64, VRAM: 24, Disk: 1, Cores: 12}, "Coding", "Capability")) != 0 {
		t.Fatal("low disk")
	}
}
func TestLaptopAndGPU(t *testing.T) {
	for _, h := range []Hardware{{RAM: 32, Cores: 8, Disk: 100, Integrated: true}, {RAM: 64, VRAM: 16, Cores: 16, Disk: 200}, {RAM: 128, VRAM: 48, Cores: 24, Disk: 500}} {
		for _, p := range []string{"Speed", "Balanced", "Capability"} {
			cs := rank(h, "Coding", p)
			if len(cs) == 0 {
				t.Fatal(h, p)
			}
			c := cs[0]
			t.Log(p, c.Tag(), c.RAM, c.VRAM)
			for i, v := range cs {
				if math.IsNaN(v.Score) || v.RAM < 0 || v.VRAM < 0 || i > 0 && cs[i-1].Score < v.Score {
					t.Fatal(v)
				}
			}
		}
	}
}
func TestVerifiedSizes(t *testing.T) {
	orig := hfClient
	defer func() { hfClient = orig }()
	hfClient = &http.Client{Transport: mockRT(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`[{"path":"x.Q4_K_M.gguf","size":6000000000,"type":"file"},{"path":"x.mmproj.Q5_K_M.gguf","size":1000000000,"type":"file"},{"path":"x.Q8_0-00001-of-00002.gguf","size":10000000000,"type":"file"}]`))}, nil
	})}
	m, e := sizesFor(context.Background(), "test/test")
	if e != nil || len(m) != 1 || m["Q4_K_M"] != 6 {
		t.Fatal(m, e)
	}
}
func TestUniversalConfig(t *testing.T) {
	old := edition
	defer func() { edition = old }()
	edition = "universal"
	c := configFor(rank(Hardware{RAM: 32, Disk: 100, Cores: 8, Integrated: true}, "Daily use", "Speed")[0], "Speed")
	if c.Options.NumCtx != 2048 || c.Options.NumPredict != 1024 || c.Think {
		t.Fatal(c)
	}
}
