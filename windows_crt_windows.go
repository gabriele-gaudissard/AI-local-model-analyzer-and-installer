package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func ensureLlamaDependencies(ctx context.Context, root, server string, report func(int64, int64)) error {
	if err := prepareWindowsCRT(ctx, root, filepath.Dir(server), report); err != nil {
		return fmt.Errorf("Windows runtime dependencies could not be verified or prepared: %w", err)
	}
	return nil
}

func prepareWindowsCRT(ctx context.Context, root, dir string, report func(int64, int64)) error {
	if runtime.GOARCH != "amd64" {
		return fmt.Errorf("Unsupported runtime architecture")
	}
	if windowsCRTReady(ctx, dir) {
		return nil
	} // Offline fast path includes every DLL hash.
	lock, err := lockStorage(ctx, filepath.Join(root, "cache", "microsoft-crt.lock"))
	if err != nil {
		return err
	}
	defer lock.Close()
	if windowsCRTReady(ctx, dir) {
		return nil
	}
	m := pinnedWindowsCRT()
	archive := filepath.Join(root, "cache", "Microsoft-VC-"+m.Version+"-x64.exe")
	if err := downloadVerified(ctx, m.URL, archive, m.Hash, m.Size, report); err != nil {
		return err
	}
	if err := verifyMicrosoftSignatures(ctx, []string{archive}); err != nil {
		return err
	}
	temp := filepath.Join(root, "temp")
	if err := os.MkdirAll(temp, 0700); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(temp, "vc-runtime-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	in, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer in.Close()
	// This range is part of the hash-pinned Burn container, not a byte-pattern scan.
	cab := filepath.Join(stage, "container.cab")
	out, err := os.OpenFile(cab, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = io.CopyN(out, io.NewSectionReader(in, m.ContainerOffset, m.ContainerSize), m.ContainerSize)
	ce := out.Close()
	if err != nil {
		return err
	}
	if ce != nil {
		return ce
	}
	expand := func(input, filter, destination string) error {
		if err := os.MkdirAll(destination, 0700); err != nil {
			return err
		}
		relativeInput, err := filepath.Rel(stage, input)
		if err != nil {
			return err
		}
		relativeDestination, err := filepath.Rel(stage, destination)
		if err != nil {
			return err
		}
		cmd := exec.CommandContext(ctx, filepath.Join(os.Getenv("SystemRoot"), "System32", "expand.exe"), relativeInput, "-F:"+filter, relativeDestination)
		configureUpdateProcess(cmd)
		env, err := portableSubprocessEnv(map[string]string{"TEMP": stage, "TMP": stage, "TMPDIR": stage})
		if err != nil {
			return err
		}
		cmd.Env = env
		cmd.Dir = stage
		raw, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("CAB extraction failed: %w: %s", err, strings.TrimSpace(string(raw)))
		}
		return nil
	}
	payloadDir := filepath.Join(stage, "payload")
	if err = expand(cab, m.Payload, payloadDir); err != nil {
		return err
	}
	payload, _, err := regularBelow(payloadDir, m.Payload)
	if err != nil {
		return err
	}
	if h, err := fullDigest(ctx, payload); err != nil || h != m.PayloadHash {
		return fmt.Errorf("CAB integrity verification failed")
	}
	dllDir := filepath.Join(stage, "dlls")
	if err = expand(payload, "*", dllDir); err != nil {
		return err
	}
	paths := make([]string, 0, len(m.Files))
	for _, f := range m.Files {
		p, err := checkCRTSource(ctx, dllDir, f)
		if err != nil {
			return err
		}
		paths = append(paths, p)
	}
	if err = verifyMicrosoftSignatures(ctx, paths); err != nil {
		return err
	}
	for i, f := range m.Files {
		// Do not write through a link left in an owned runtime directory.
		target := filepath.Join(dir, f.Name)
		if st, err := os.Lstat(target); err == nil && !st.Mode().IsRegular() {
			return fmt.Errorf("Invalid runtime dependency path")
		} else if err != nil && !os.IsNotExist(err) {
			return err
		}
		raw, err := os.ReadFile(paths[i])
		if err != nil {
			return err
		}
		if err = atomicWrite(target, raw); err != nil {
			return err
		}
	}
	if !windowsCRTReady(ctx, dir) {
		return fmt.Errorf("Runtime dependency integrity verification failed")
	}
	return nil
}

func verifyMicrosoftSignatures(ctx context.Context, paths []string) error {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	raw := mustJSON(paths)
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", `$ErrorActionPreference='Stop'; Import-Module (Join-Path $PSHOME 'Modules\Microsoft.PowerShell.Security\Microsoft.PowerShell.Security.psd1') -ErrorAction Stop; $paths=ConvertFrom-Json $env:LOCALAI_MS_SIGNATURE_PATHS; foreach($p in $paths) { $s=Get-AuthenticodeSignature -LiteralPath $p; if($s.Status -ne 'Valid' -or $s.SignerCertificate.Subject -notmatch '(^|, )O=Microsoft Corporation(,|$)') { throw ('Microsoft publisher signature verification failed: '+$p+' '+$s.Status) } }`)
	configureUpdateProcess(cmd)
	env, err := portableSubprocessEnv(map[string]string{"LOCALAI_MS_SIGNATURE_PATHS": string(raw), "PSModulePath": filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "Modules")})
	if err != nil {
		return err
	}
	cmd.Env = env
	if _, err = cmd.Output(); err != nil {
		if failure, ok := err.(*exec.ExitError); ok {
			return fmt.Errorf("Microsoft publisher signature verification failed: %w: %s", err, strings.TrimSpace(string(failure.Stderr)))
		}
		return fmt.Errorf("Microsoft publisher signature verification failed: %w", err)
	}
	return nil
}
