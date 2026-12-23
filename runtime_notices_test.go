package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
)

func TestPinnedLicenseBytesAndWrittenNotices(t *testing.T) {
	const base = "licenses/llama.cpp-b13170/"
	raw, err := bundledLicenses.ReadFile(base + "SOURCE.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Tag, Commit string
		Files       []struct{ Path, SHA256 string }
	}
	if err = json.Unmarshal(raw, &source); err != nil {
		t.Fatal(err)
	}
	if source.Tag != "b13170" || source.Commit != "b03a763b5bb0d967ca55f371fc2e671c30615855" || len(source.Files) == 0 {
		t.Fatal("Unexpected pinned notice provenance")
	}
	root := t.TempDir()
	if err = writeLlamaNotices(root); err != nil {
		t.Fatal(err)
	}
	check := func(name, want string) {
		t.Helper()
		embedded, err := bundledLicenses.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		written, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
		if err != nil {
			t.Fatal(err)
		}
		for location, data := range map[string][]byte{"embedded": embedded, "written": written} {
			sum := sha256.Sum256(data)
			if hex.EncodeToString(sum[:]) != want {
				t.Errorf("%s %s differs from pinned upstream bytes", location, name)
			}
		}
	}
	for _, file := range source.Files {
		if path.IsAbs(file.Path) || path.Clean(file.Path) != file.Path || strings.HasPrefix(file.Path, "../") || strings.Contains(file.Path, "\\") {
			t.Fatal("Invalid notice path", file.Path)
		}
		check(base+file.Path, file.SHA256)
	}
	// This public-domain notice has identical original CRLF bytes in both pins.
	check("licenses/llama.cpp-upstream/ui/apps/chat/src/lib/vendors/big-integer/LICENSE", "e9b0e94f628e00b5ed98046cfa041696ff89eebbbdd54108ee350625bc6d0363")
}
