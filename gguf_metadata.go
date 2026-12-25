package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"strings"
)

type ggufMetadata struct {
	Architecture, Template, Name, Type                 string
	Context                                            uint64
	Quant                                              uint32
	Embedding, Tensors, SplitCount, SplitNo, Alignment uint64
}
type ggufReader struct {
	r    io.Reader
	used int64
}

func (g *ggufReader) read(v any) error {
	n := binary.Size(v)
	if n < 0 {
		return fmt.Errorf("Invalid GGUF value")
	}
	g.used += int64(n)
	if g.used > 32<<20 {
		return fmt.Errorf("GGUF metadata exceeds limit")
	}
	return binary.Read(g.r, binary.LittleEndian, v)
}
func (g *ggufReader) text() (string, error) {
	var n uint64
	if e := g.read(&n); e != nil {
		return "", e
	}
	if n > 4<<20 || g.used+int64(n) > 32<<20 {
		return "", fmt.Errorf("GGUF metadata string exceeds limit")
	}
	b := make([]byte, n)
	_, e := io.ReadFull(g.r, b)
	g.used += int64(n)
	return string(b), e
}
func (g *ggufReader) value(kind uint32, depth int) (any, error) {
	if depth > 2 {
		return nil, fmt.Errorf("GGUF metadata nesting exceeds limit")
	}
	switch kind {
	case 0, 1, 7:
		var n uint8
		e := g.read(&n)
		return uint64(n), e
	case 2, 3:
		var n uint16
		e := g.read(&n)
		return uint64(n), e
	case 4, 5:
		var n uint32
		e := g.read(&n)
		return uint64(n), e
	case 6:
		var n float32
		e := g.read(&n)
		return n, e
	case 8:
		return g.text()
	case 9:
		var subtype uint32
		var count uint64
		if e := g.read(&subtype); e != nil {
			return nil, e
		}
		if e := g.read(&count); e != nil {
			return nil, e
		}
		if count > 2<<20 {
			return nil, fmt.Errorf("GGUF array exceeds limit")
		}
		for i := uint64(0); i < count; i++ {
			if _, e := g.value(subtype, depth+1); e != nil {
				return nil, e
			}
		}
		return nil, nil
	case 10, 11:
		var n uint64
		e := g.read(&n)
		return n, e
	case 12:
		var n float64
		e := g.read(&n)
		return n, e
	default:
		return nil, fmt.Errorf("Unsupported GGUF metadata type")
	}
}
func inspectGGUF(path string) (ggufMetadata, error) {
	f, e := os.Open(path)
	if e != nil {
		return ggufMetadata{}, e
	}
	defer f.Close()
	result, _, e := readGGUFHeader(f)
	return result, e
}
func readGGUFHeader(f io.ReadSeeker) (ggufMetadata, *ggufReader, error) {
	var e error
	var result ggufMetadata
	var magic [4]byte
	if _, e = io.ReadFull(f, magic[:]); e != nil || string(magic[:]) != "GGUF" {
		return result, nil, fmt.Errorf("Invalid GGUF file")
	}
	g := ggufReader{r: f}
	var version uint32
	var tensors, count uint64
	if e = g.read(&version); e != nil || version != 3 {
		return result, nil, fmt.Errorf("Only GGUF v3 files are supported")
	}
	if e = g.read(&tensors); e != nil {
		return result, nil, e
	}
	if e = g.read(&count); e != nil || count > 100000 || tensors > 1000000 {
		return result, nil, fmt.Errorf("Invalid GGUF metadata counts")
	}
	numbers := map[string]uint64{}
	namedTemplates := map[string]string{}
	for i := uint64(0); i < count; i++ {
		key, e := g.text()
		if e != nil {
			return result, nil, e
		}
		var kind uint32
		if e = g.read(&kind); e != nil {
			return result, nil, e
		}
		value, e := g.value(kind, 0)
		if e != nil {
			return result, nil, e
		}
		switch key {
		case "general.name":
			result.Name, _ = value.(string)
		case "general.type":
			result.Type, _ = value.(string)
		case "general.architecture":
			result.Architecture, _ = value.(string)
		case "tokenizer.chat_template":
			result.Template, _ = value.(string)
		case "general.file_type":
			n, _ := value.(uint64)
			result.Quant = uint32(n)
		}
		if strings.HasPrefix(key, "tokenizer.chat_template.") {
			if text, ok := value.(string); ok {
				namedTemplates[strings.TrimPrefix(key, "tokenizer.chat_template.")] = text
			}
		}
		if n, ok := value.(uint64); ok {
			numbers[key] = n
		}
	}
	if result.Template == "" && len(namedTemplates) > 0 {
		template, e := selectNamedTemplate(namedTemplates)
		if e != nil {
			return result, nil, e
		}
		result.Template = template
	}
	result.Tensors = tensors
	result.SplitCount = numbers["split.count"]
	result.SplitNo = numbers["split.no"]
	result.Alignment = numbers["general.alignment"]
	if result.Alignment == 0 {
		result.Alignment = 32
	}
	result.Context = numbers[result.Architecture+".context_length"]
	result.Embedding = numbers[result.Architecture+".embedding_length"]
	if result.Architecture == "" {
		return result, nil, fmt.Errorf("GGUF architecture metadata is missing")
	}
	return result, &g, nil
}
