package main

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"unicode/utf8"
)

// Leave space for worst-case JSON escaping in existing bounded 1MiB registries.
const maxModelTemplate = 128 << 10
const maxModelTemplateConfig = 1 << 20

var errModelTemplateMissing = errors.New("No model-provided chat template was found. Include chat_template.jinja or tokenizer_config.json with the GGUF, or install from its verified repository.")
var errModelTemplateAmbiguous = errors.New("Multiple chat templates were provided without a default. Include a single model-provided chat_template.jinja file.")

type modelChatTemplate struct {
	Template, Origin, File, Repository, Revision, Hash, SourceHash, Format string
}

func checkedModelTemplate(text, origin, file, repo, revision, sourceHash string) (modelChatTemplate, error) {
	text = strings.TrimPrefix(text, "\ufeff")
	if strings.TrimSpace(text) == "" {
		return modelChatTemplate{}, errModelTemplateMissing
	}
	if len(text) > maxModelTemplate || !utf8.ValidString(text) || strings.ContainsRune(text, 0) {
		return modelChatTemplate{}, fmt.Errorf("The model chat template is invalid or exceeds the supported size limit.")
	}
	format := "jinja"
	if modelProvidedBuiltinTemplate(text) {
		format = "builtin"
	}
	if format != "builtin" && !strings.Contains(text, "messages") {
		return modelChatTemplate{}, fmt.Errorf("The provided chat template does not reference chat messages. Use the template supplied for this instruction model.")
	}
	return modelChatTemplate{Template: text, Origin: origin, File: file, Repository: repo, Revision: revision, Hash: digest([]byte(text)), SourceHash: sourceHash, Format: format}, nil
}
func selectNamedTemplate(values map[string]string) (string, error) {
	if text := values["default"]; text != "" {
		return text, nil
	}
	if len(values) == 1 {
		for _, text := range values {
			if text != "" {
				return text, nil
			}
		}
	}
	if len(values) > 1 {
		return "", errModelTemplateAmbiguous
	}
	return "", errModelTemplateMissing
}
func templateFromTokenizerJSON(raw []byte) (string, error) {
	if len(raw) > maxModelTemplateConfig || !utf8.Valid(raw) {
		return "", fmt.Errorf("The model chat template is invalid or exceeds the supported size limit.")
	}
	var v map[string]json.RawMessage
	if e := json.Unmarshal(bytes.TrimPrefix(raw, []byte{0xef, 0xbb, 0xbf}), &v); e != nil {
		return "", fmt.Errorf("The model template configuration is not valid JSON.")
	}
	value, ok := v["chat_template"]
	if !ok {
		return "", errModelTemplateMissing
	}
	var text string
	if json.Unmarshal(value, &text) == nil {
		if text == "" {
			return "", errModelTemplateMissing
		}
		return text, nil
	}
	var named map[string]string
	if json.Unmarshal(value, &named) == nil {
		return selectNamedTemplate(named)
	}
	var rows []struct{ Name, Template string }
	if json.Unmarshal(value, &rows) != nil || len(rows) > 32 {
		return "", fmt.Errorf("The model template configuration is not valid JSON.")
	}
	named = map[string]string{}
	for _, row := range rows {
		if row.Name == "" || named[row.Name] != "" {
			return "", errModelTemplateAmbiguous
		}
		named[row.Name] = row.Template
	}
	return selectNamedTemplate(named)
}
func templateSidecarNames(model string) []string {
	stem := strings.TrimSuffix(filepath.Base(model), filepath.Ext(model))
	return []string{stem + ".chat_template.jinja", "chat_template.jinja", "tokenizer_config.json", "chat_template.json"}
}
func readTemplateSidecar(raw []byte, filename, origin, repo, revision string) (modelChatTemplate, error) {
	text := string(raw)
	if strings.EqualFold(filepath.Ext(filename), ".json") {
		var e error
		text, e = templateFromTokenizerJSON(raw)
		if e != nil {
			return modelChatTemplate{}, e
		}
	}
	return checkedModelTemplate(text, origin, filename, repo, revision, digest(raw))
}
func localModelChatTemplate(model string, meta ggufMetadata) (modelChatTemplate, error) {
	if meta.Template != "" {
		return checkedModelTemplate(meta.Template, "gguf", "tokenizer.chat_template", "", "", "")
	}
	dir := filepath.Dir(model)
	for _, name := range templateSidecarNames(model) {
		p, info, e := regularBelow(dir, name)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return modelChatTemplate{}, e
		}
		if info.Size() > maxModelTemplateConfig {
			return modelChatTemplate{}, fmt.Errorf("The model chat template is invalid or exceeds the supported size limit.")
		}
		file, e := os.Open(p)
		if e != nil {
			return modelChatTemplate{}, e
		}
		raw, e := io.ReadAll(io.LimitReader(file, maxModelTemplateConfig+1))
		file.Close()
		if e != nil || len(raw) > maxModelTemplateConfig {
			return modelChatTemplate{}, fmt.Errorf("The model chat template is invalid or exceeds the supported size limit.")
		}
		t, e := readTemplateSidecar(raw, name, "local", "", "")
		if errors.Is(e, errModelTemplateMissing) {
			continue
		}
		return t, e
	}
	return modelChatTemplate{}, errModelTemplateMissing
}

type templateRepositoryFile struct {
	Name string `json:"rfilename"`
	Blob string `json:"blobId"`
	Size int64  `json:"size"`
	LFS  struct {
		SHA256 string `json:"sha256"`
		Size   int64  `json:"size"`
	} `json:"lfs"`
}
type templateRepository struct {
	SHA   string                   `json:"sha"`
	Files []templateRepositoryFile `json:"siblings"`
	Card  struct {
		Base     json.RawMessage `json:"base_model"`
		Relation string          `json:"base_model_relation"`
	} `json:"cardData"`
}

func modelTemplateRepository(ctx context.Context, repo, revision string) (templateRepository, error) {
	var meta templateRepository
	if !repoPattern.MatchString(repo) || strings.Contains(repo, "..") {
		return meta, fmt.Errorf("Invalid model repository")
	}
	endpoint := "https://huggingface.co/api/models/" + repo
	if revision != "" {
		endpoint += "/revision/" + url.PathEscape(revision)
	}
	req, e := http.NewRequestWithContext(ctx, "GET", endpoint+"?blobs=true", nil)
	if e != nil {
		return meta, e
	}
	r, e := hfClient.Do(req)
	if e != nil {
		return meta, e
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return meta, fmt.Errorf("Model template source HTTP %d", r.StatusCode)
	}
	raw, e := io.ReadAll(io.LimitReader(r.Body, (8<<20)+1))
	if e != nil {
		return meta, e
	}
	if len(raw) > 8<<20 || json.Unmarshal(raw, &meta) != nil || len(meta.SHA) != 40 {
		return meta, fmt.Errorf("Invalid model template source metadata")
	}
	if _, e = hex.DecodeString(meta.SHA); e != nil {
		return meta, fmt.Errorf("Invalid model revision")
	}
	if revision != "" && meta.SHA != revision {
		return meta, fmt.Errorf("Model template source revision changed")
	}
	return meta, nil
}
func downloadModelTemplateFile(ctx context.Context, repo, revision string, f templateRepositoryFile) ([]byte, error) {
	if f.Size > maxModelTemplateConfig || f.LFS.Size > maxModelTemplateConfig {
		return nil, fmt.Errorf("The model chat template is invalid or exceeds the supported size limit.")
	}
	req, e := http.NewRequestWithContext(ctx, "GET", "https://huggingface.co/"+repo+"/resolve/"+url.PathEscape(revision)+"/"+url.PathEscape(f.Name), nil)
	if e != nil {
		return nil, e
	}
	r, e := hfClient.Do(req)
	if e != nil {
		return nil, e
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil, fmt.Errorf("Model template source HTTP %d", r.StatusCode)
	}
	raw, e := io.ReadAll(io.LimitReader(r.Body, maxModelTemplateConfig+1))
	if e != nil {
		return nil, e
	}
	if len(raw) > maxModelTemplateConfig {
		return nil, fmt.Errorf("The model chat template is invalid or exceeds the supported size limit.")
	}
	if f.LFS.SHA256 != "" {
		if !hashPattern.MatchString(f.LFS.SHA256) || digest(raw) != f.LFS.SHA256 || int64(len(raw)) != f.LFS.Size {
			return nil, fmt.Errorf("Model chat template integrity check failed")
		}
	} else if f.Blob != "" {
		h := sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00", len(raw))), raw...))
		if hex.EncodeToString(h[:]) != f.Blob {
			return nil, fmt.Errorf("Model chat template integrity check failed")
		}
	}
	return raw, nil
}

var modelTemplateCache = struct {
	sync.Mutex
	values map[string]modelChatTemplate
}{values: map[string]modelChatTemplate{}}

func repositoryModelChatTemplate(ctx context.Context, repo, revision, modelFile string, allowSource bool) (modelChatTemplate, error) {
	key := fmt.Sprint(allowSource) + ":" + repo + "@" + revision + "/" + modelFile
	if revision != "" {
		modelTemplateCache.Lock()
		cached, ok := modelTemplateCache.values[key]
		modelTemplateCache.Unlock()
		if ok {
			return cached, nil
		}
	}
	t, e := fetchRepositoryModelChatTemplate(ctx, repo, revision, modelFile, allowSource)
	if e == nil && revision != "" {
		modelTemplateCache.Lock()
		if len(modelTemplateCache.values) >= 64 {
			modelTemplateCache.values = map[string]modelChatTemplate{}
		}
		modelTemplateCache.values[key] = t
		modelTemplateCache.Unlock()
	}
	return t, e
}
func fetchRepositoryModelChatTemplate(ctx context.Context, repo, revision, modelFile string, allowSource bool) (modelChatTemplate, error) {
	meta, e := modelTemplateRepository(ctx, repo, revision)
	if e != nil {
		return modelChatTemplate{}, e
	}
	candidates := []string{}
	folder := path.Dir(modelFile)
	for _, name := range templateSidecarNames(path.Base(modelFile)) {
		if folder != "." {
			candidates = append(candidates, path.Join(folder, name))
		}
		candidates = append(candidates, name)
	}
	for _, name := range candidates {
		for _, f := range meta.Files {
			if f.Name != name {
				continue
			}
			raw, e := downloadModelTemplateFile(ctx, repo, meta.SHA, f)
			if e != nil {
				return modelChatTemplate{}, e
			}
			t, e := readTemplateSidecar(raw, name, "repository", repo, meta.SHA)
			if errors.Is(e, errModelTemplateMissing) {
				continue
			}
			return t, e
		}
	}
	// Only an explicit unambiguous quantization-source declaration is followed.
	// A finetune's base model is not silently treated as its own chat template.
	if allowSource && meta.Card.Relation == "quantized" {
		var source string
		if json.Unmarshal(meta.Card.Base, &source) != nil {
			var sources []string
			if json.Unmarshal(meta.Card.Base, &sources) == nil && len(sources) == 1 {
				source = sources[0]
			}
		}
		if source != "" && source != repo && repoPattern.MatchString(source) {
			t, e := repositoryModelChatTemplate(ctx, source, "", modelFile, false)
			if e == nil {
				t.Origin = "model-source"
			}
			return t, e
		}
	}
	return modelChatTemplate{}, errModelTemplateMissing
}

func installationModelChatTemplate(ctx context.Context, model string, meta ggufMetadata, repo, revision, sourceFile string) (modelChatTemplate, error) {
	if meta.Template != "" {
		return checkedModelTemplate(meta.Template, "gguf", "tokenizer.chat_template", "", "", "")
	}
	// Download staging is shared by multiple models. Never borrow an unrelated
	// generic sidecar there; only this immutable publisher identity is consulted.
	return repositoryModelChatTemplate(ctx, repo, revision, sourceFile, true)
}

func applyModelChatTemplate(m *ggufModel, t modelChatTemplate) {
	m.Template = t.Template
	m.TemplateOrigin = t.Origin
	m.TemplateFile = t.File
	m.TemplateRepository = t.Repository
	m.TemplateRevision = t.Revision
	m.TemplateHash = t.Hash
	m.TemplateSourceHash = t.SourceHash
	m.TemplateFormat = t.Format
}
func runtimeChatTemplateFile(m ggufModel) (string, error) {
	t, e := checkedModelTemplate(m.Template, m.TemplateOrigin, m.TemplateFile, m.TemplateRepository, m.TemplateRevision, m.TemplateSourceHash)
	if e != nil {
		return "", e
	}
	if m.TemplateHash != "" && m.TemplateHash != t.Hash {
		return "", fmt.Errorf("Model chat template integrity check failed")
	}
	dest := filepath.Join(appDir(), "cache", "chat-templates", t.Hash+".jinja")
	if raw, e := os.ReadFile(dest); e == nil && string(raw) == t.Template {
		return dest, nil
	}
	if e = atomicWrite(dest, []byte(t.Template)); e != nil {
		return "", e
	}
	return dest, nil
}

func modelProvidedBuiltinTemplate(text string) bool {
	for _, name := range strings.Fields("bailing bailing-think bailing2 chatglm3 chatglm4 chatml command-r deepseek deepseek-ocr deepseek2 deepseek3 exaone-moe exaone3 exaone4 falcon3 gemma gigachat glmedge gpt-oss granite granite-4.0 granite-4.1 grok-2 hunyuan-dense hunyuan-moe hunyuan-vl kimi-k2 llama2 llama2-sys llama2-sys-bos llama2-sys-strip llama3 llama4 megrez minicpm mistral-v1 mistral-v3 mistral-v3-tekken mistral-v7 mistral-v7-tekken monarch openchat orion pangu-embedded phi3 phi4 rwkv-world seed_oss smolvlm solar-open vicuna vicuna-orca yandex zephyr") {
		if text == name {
			return true
		}
	}
	return false
}
func runtimeModelTemplateArgs(m ggufModel) ([]string, error) {
	t, e := checkedModelTemplate(m.Template, m.TemplateOrigin, m.TemplateFile, m.TemplateRepository, m.TemplateRevision, m.TemplateSourceHash)
	if e != nil {
		return nil, e
	}
	if m.TemplateHash != "" && m.TemplateHash != t.Hash {
		return nil, fmt.Errorf("Model chat template integrity check failed")
	}
	if t.Format == "builtin" {
		return []string{"--chat-template", t.Template}, nil
	}
	file, e := runtimeChatTemplateFile(m)
	if e != nil {
		return nil, e
	}
	return []string{"--jinja", "--chat-template-file", file}, nil
}
