package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestArchivalWorkflowsCannotPublishOrMoveSource(t *testing.T) {
	for _, name := range []string{"publish-v3.yml", "publish-v4.yml", "capture-screenshots.yml"} {
		raw, err := os.ReadFile(filepath.Join(".github", "workflows", name))
		if err != nil {
			t.Fatal(err)
		}
		s := strings.ReplaceAll(string(raw), "\r\n", "\n")
		if !strings.Contains(s, "workflow_dispatch:") || !strings.Contains(s, "contents: read") {
			t.Errorf("%s must remain a manual read-only archive", name)
		}
		for _, forbidden := range []string{"\n  push:", "contents: write", "gh release", "git push", "--clobber"} {
			if strings.Contains(s, forbidden) {
				t.Errorf("%s contains forbidden archival operation %q", name, forbidden)
			}
		}
		if !strings.Contains(s, "actions/upload-artifact@") {
			t.Errorf("%s must save build/capture results as artifacts", name)
		}
	}
}

func TestStablePublicationDraftTagLifecycle(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("publisher shell runs on Linux; native application gates are separate")
	}
	cmd := exec.Command("python3", "scripts/test-publish-v46.py")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("publication lifecycle regression: %v\n%s", err, out)
	}
}

func TestStablePublicationKeepsVerificationAndPreviousReleaseGuards(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(".github", "workflows", "publish-v46.yml"))
	if err != nil {
		t.Fatal(err)
	}
	s := strings.ReplaceAll(string(raw), "\r\n", "\n")
	for _, required := range []string{"needs: [validate, packages]", `gh release view "$RELEASE_TAG"`, "git/ref/tags/$RELEASE_TAG", "Refusing to overwrite", `gh release download "$RELEASE_TAG"`, "sha256sum -c SHA256SUMS.txt", "commits/$RELEASE_TAG", "releases/latest", "scripts/release_context.py --github-output", "RELEASE_TAG: ${{ steps.release.outputs.tag }}"} {
		if !strings.Contains(s, required) {
			t.Errorf("stable publication lost guard %q", required)
		}
	}
	start := strings.Index(s, "\n  publish:\n")
	if start < 0 {
		t.Fatal("stable publication job is missing")
	}
	jobHeader := strings.SplitN(s[start:], "\n    steps:", 2)[0] + "\n"
	if !strings.Contains(jobHeader, "\n      actions: read\n") || !strings.Contains(jobHeader, "\n      contents: write\n") {
		t.Fatal("publisher needs read access to verified Actions artifacts and write access to new release contents")
	}
	if strings.Contains(s, "--clobber") {
		t.Fatal("stable publication must never replace existing release assets")
	}
}
