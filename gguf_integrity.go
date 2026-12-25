package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Storage sizes follow the GGML tensor block layouts. Unknown layouts are not
// guessed: a future quantization needs explicit runtime/layout verification.
var ggufTensorLayouts = map[uint32][2]uint64{
	0: {1, 4}, 1: {1, 2}, 2: {32, 18}, 3: {32, 20}, 6: {32, 22}, 7: {32, 24}, 8: {32, 34}, 9: {32, 36},
	10: {256, 84}, 11: {256, 110}, 12: {256, 144}, 13: {256, 176}, 14: {256, 210}, 15: {256, 292},
	16: {256, 66}, 17: {256, 74}, 18: {256, 98}, 19: {256, 50}, 20: {32, 18}, 21: {256, 110}, 22: {256, 82}, 23: {256, 136},
	24: {1, 1}, 25: {1, 2}, 26: {1, 4}, 27: {1, 8}, 28: {1, 8}, 29: {256, 56}, 30: {1, 2}, 34: {256, 54}, 35: {256, 66}, 39: {32, 17}, 40: {64, 36}, 41: {128, 18}, 42: {64, 18}, 43: {1, 1}, 143: {128, 28},
}

func inspectCompleteGGUF(path string) (ggufMetadata, error) {
	f, e := os.Open(path)
	if e != nil {
		return ggufMetadata{}, e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || !st.Mode().IsRegular() {
		return ggufMetadata{}, fmt.Errorf("Invalid GGUF file.")
	}
	m, g, e := readGGUFHeader(f)
	if e != nil {
		return m, e
	}
	if m.Tensors == 0 {
		return m, fmt.Errorf("GGUF tensor data is missing or incomplete.")
	}
	if m.SplitCount > 1 {
		return m, fmt.Errorf("This model requires split-file support. Do not load an individual part as a complete model.")
	}
	if m.Type != "" && m.Type != "model" {
		return m, fmt.Errorf("This GGUF is an auxiliary MTP head or projector. Select the main model file instead.")
	}
	if m.Alignment > 1<<20 || m.Alignment&(m.Alignment-1) != 0 {
		return m, fmt.Errorf("Invalid GGUF tensor alignment.")
	}
	type extent struct{ start, end uint64 }
	extents := make([]extent, 0, m.Tensors)
	names := map[string]bool{}
	for i := uint64(0); i < m.Tensors; i++ {
		name, e := g.text()
		if e != nil {
			return m, e
		}
		if name == "" || names[name] {
			return m, fmt.Errorf("Invalid GGUF tensor directory.")
		}
		names[name] = true
		var dims uint32
		if e = g.read(&dims); e != nil {
			return m, e
		}
		if dims < 1 || dims > 4 {
			return m, fmt.Errorf("Invalid GGUF tensor dimensions.")
		}
		shape := make([]uint64, dims)
		elements := uint64(1)
		for j := range shape {
			if e = g.read(&shape[j]); e != nil {
				return m, e
			}
			if shape[j] == 0 || elements > math.MaxUint64/shape[j] {
				return m, fmt.Errorf("Invalid GGUF tensor dimensions.")
			}
			elements *= shape[j]
		}
		var kind uint32
		var offset uint64
		if e = g.read(&kind); e != nil {
			return m, e
		}
		if e = g.read(&offset); e != nil {
			return m, e
		}
		block, known := ggufTensorLayouts[kind]
		if !known {
			return m, &llamaFailure{Code: "unverified_quantization", Summary: "This GGUF tensor quantization has not been verified.", RuntimeVersion: llamaRuntimeVersion(), Backend: "llama.cpp", Architecture: m.Architecture, Log: fmt.Sprintf("GGML tensor type: %d", kind)}
		}
		if shape[0]%block[0] != 0 || elements/block[0] > math.MaxUint64/block[1] {
			return m, fmt.Errorf("Invalid GGUF tensor dimensions.")
		}
		size := elements / block[0] * block[1]
		if offset%m.Alignment != 0 || offset > math.MaxUint64-size {
			return m, fmt.Errorf("Invalid GGUF tensor directory.")
		}
		extents = append(extents, extent{offset, offset + size})
	}
	sort.Slice(extents, func(i, j int) bool { return extents[i].start < extents[j].start })
	for i := 1; i < len(extents); i++ {
		if extents[i].start < extents[i-1].end {
			return m, fmt.Errorf("Invalid GGUF tensor directory.")
		}
	}
	position, e := f.Seek(0, 1)
	if e != nil {
		return m, e
	}
	data := (uint64(position) + m.Alignment - 1) &^ (m.Alignment - 1)
	end := extents[len(extents)-1].end
	if data > math.MaxUint64-end || data+end > uint64(st.Size()) {
		return m, fmt.Errorf("GGUF tensor data is missing or incomplete.")
	}
	return m, nil
}
func movableModelStage(path, hash string) bool {
	clean := filepath.Clean(path)
	if clean == filepath.Join(appDir(), "downloads", hash+".gguf") {
		return true
	}
	for _, dir := range dedicatedGGUFDirectories() {
		if filepath.Dir(clean) == dir && !hashPattern.MatchString(strings.TrimSuffix(filepath.Base(clean), ".gguf")) {
			_, _, e := regularBelow(dir, filepath.Base(clean))
			if e == nil {
				return true
			}
		}
	}
	dir := filepath.Join(appDir(), "downloads", "imports")
	if filepath.Dir(filepath.Dir(clean)) == dir && conversationID.MatchString(filepath.Base(filepath.Dir(clean))) && validModelUploadName(filepath.Base(clean)) {
		_, _, e := regularBelow(dir, filepath.Join(filepath.Base(filepath.Dir(clean)), filepath.Base(clean)))
		return e == nil
	}
	if filepath.Dir(clean) != dir || !conversationID.MatchString(strings.TrimSuffix(filepath.Base(clean), ".gguf")) {
		return false
	}
	_, _, e := regularBelow(dir, filepath.Base(clean))
	return e == nil
}
