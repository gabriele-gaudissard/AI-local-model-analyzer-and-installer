package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"github.com/klauspost/compress/zstd"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Resume only pinned content, then hash the entire result before extraction/use.
type verifiedDownloadStatus struct{ Code int }

func (e *verifiedDownloadStatus) Error() string { return fmt.Sprintf("Download HTTP %d", e.Code) }

// Bounded automatic retries retain the pinned partial file and respect cancellation.
func downloadVerified(ctx context.Context, url, path, hash string, size int64, report func(int64, int64)) error {
	for attempt := 0; ; attempt++ {
		e := downloadVerifiedOnce(ctx, url, path, hash, size, report)
		if e == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		var status *verifiedDownloadStatus
		var network net.Error
		retry := errors.Is(e, io.ErrUnexpectedEOF) || errors.As(e, &network)
		if errors.As(e, &status) {
			retry = status.Code == 408 || status.Code == 429 || status.Code >= 500 && status.Code < 600
		}
		if !retry || attempt >= 2 {
			return e
		}
		timer := time.NewTimer(time.Duration(attempt+1) * time.Second)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}
func downloadVerifiedOnce(ctx context.Context, url, path, hash string, size int64, report func(int64, int64)) error {
	if !hashPattern.MatchString(hash) || size <= 0 {
		return fmt.Errorf("Invalid download integrity metadata")
	}
	if h, e := fullDigest(ctx, path); e == nil && h == hash {
		if st, e := os.Stat(path); e != nil || st.Size() != size {
			return fmt.Errorf("Download integrity verification failed")
		}
		return nil
	}
	if e := preflightDownloadStorage(path,size); e != nil { return e }
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return e
	}
	partial := path + ".partial"
	var offset int64
	if st, e := os.Stat(partial); e == nil && st.Size() < size {
		offset = st.Size()
	}
	req, e := http.NewRequestWithContext(ctx, "GET", url, nil)
	if e != nil {
		return e
	}
	if offset > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
	}
	client := &http.Client{Timeout: 2 * time.Hour, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if r.URL.Scheme != "https" || len(via) > 8 {
			return fmt.Errorf("Unsafe download redirect")
		}
		return nil
	}}
	res, e := client.Do(req)
	if e != nil {
		return e
	}
	defer res.Body.Close()
	if offset > 0 && res.StatusCode == 206 {
		if !strings.HasPrefix(res.Header.Get("Content-Range"), fmt.Sprintf("bytes %d-", offset)) {
			return fmt.Errorf("Invalid resumed download")
		}
	} else if res.StatusCode == 200 {
		offset = 0
	} else {
		return &verifiedDownloadStatus{res.StatusCode}
	}
	flags := os.O_CREATE | os.O_WRONLY
	if offset == 0 {
		flags |= os.O_TRUNC
	} else {
		flags |= os.O_APPEND
	}
	f, e := os.OpenFile(partial, flags, 0600)
	if e != nil {
		return e
	}
	n := offset
	buf := make([]byte, 128<<10)
	last := time.Time{}
	for {
		got, err := res.Body.Read(buf)
		if got > 0 {
			n += int64(got)
			if n > size {
				f.Close()
				return fmt.Errorf("Download exceeds expected size")
			}
			if _, e = f.Write(buf[:got]); e != nil {
				f.Close()
				return e
			}
			if time.Since(last) > 250*time.Millisecond {
				report(n, size)
				last = time.Now()
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			f.Close()
			return err
		}
	}
	if e = f.Sync(); e != nil {
		f.Close()
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	h, e := fullDigest(ctx, partial)
	if e != nil {
		return e
	}
	if n < size {
		return io.ErrUnexpectedEOF
	}
	if n != size || h != hash {
		_ = os.Remove(partial)
		return fmt.Errorf("Download integrity verification failed")
	}
	return os.Rename(partial, path)
}
func extractRuntime(archive, destination string) error {
	if e := os.MkdirAll(destination, 0700); e != nil {
		return e
	}
	var total int64
	write := func(name string, mode os.FileMode, size int64, in io.Reader) error {
		clean := filepath.FromSlash(name)
		p := filepath.Join(destination, clean)
		rel, e := filepath.Rel(destination, p)
		if e != nil || filepath.IsAbs(clean) || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) || strings.Contains(clean, ":") || mode&os.ModeSymlink != 0 {
			return fmt.Errorf("Unsafe runtime archive")
		}
		if mode.IsDir() {
			return os.MkdirAll(p, 0700)
		}
		if !mode.IsRegular() || size < 0 || size > 4<<30 {
			return fmt.Errorf("Invalid runtime archive entry")
		}
		total += size
		if total > 8<<30 {
			return fmt.Errorf("Runtime archive too large")
		}
		if _,e=preflightStorage(destination,uint64(size)+(64<<20),uint64(size),false);e!=nil{return e}
		if e = os.MkdirAll(filepath.Dir(p), 0700); e != nil {
			return e
		}
		f, e := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0700)
		if e != nil {
			return e
		}
		n, e := io.CopyN(f, in, size)
		if e == nil && n != size {
			e = io.ErrUnexpectedEOF
		}
		if e == nil {
			e = f.Sync()
		}
		ce := f.Close()
		if e == nil {
			e = ce
		}
		return e
	}
	if strings.HasSuffix(archive, ".zip") {
		z, e := zip.OpenReader(archive)
		if e != nil {
			return e
		}
		defer z.Close()
		for _, a := range z.File {
			in, e := a.Open()
			if e != nil {
				return e
			}
			e = write(a.Name, a.Mode(), int64(a.UncompressedSize64), in)
			in.Close()
			if e != nil {
				return e
			}
		}
		return nil
	}
	f, e := os.Open(archive)
	if e != nil {
		return e
	}
	defer f.Close()
	var compressed io.Reader
	if strings.HasSuffix(archive, ".zst") {
		decoder, e := zstd.NewReader(f, zstd.WithDecoderConcurrency(1), zstd.WithDecoderMaxMemory(256<<20))
		if e != nil {
			return e
		}
		defer decoder.Close()
		compressed = decoder
	} else {
		gz, e := gzip.NewReader(f)
		if e != nil {
			return e
		}
		defer gz.Close()
		compressed = gz
	}
	tr := tar.NewReader(compressed)
	type link struct{ name, target string }
	var links []link
	for {
		h, e := tr.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			return e
		}
		if h.Typeflag == tar.TypeSymlink || h.Typeflag == tar.TypeLink {
			target := h.Linkname
			if h.Typeflag == tar.TypeSymlink {
				target = filepath.Join(filepath.Dir(h.Name), target)
			}
			if filepath.IsAbs(target) || target == ".." || strings.HasPrefix(filepath.Clean(target), ".."+string(os.PathSeparator)) {
				return fmt.Errorf("Unsafe runtime link")
			}
			links = append(links, link{h.Name, target})
			continue
		}
		if h.Typeflag != tar.TypeReg && h.Typeflag != tar.TypeDir {
			return fmt.Errorf("Unsupported runtime archive entry")
		}
		if e = write(h.Name, h.FileInfo().Mode(), h.Size, tr); e != nil {
			return e
		}
	}
	// Materialize safe internal library aliases as regular files, never create
	// filesystem symlinks that could redirect later extraction.
	for len(links) > 0 {
		pending := []link{}
		progress := false
		for _, l := range links {
			source, st, e := regularBelow(destination, filepath.Clean(l.target))
			if e != nil {
				pending = append(pending, l)
				continue
			}
			f, e := os.Open(source)
			if e != nil {
				return e
			}
			e = write(l.name, st.Mode(), st.Size(), f)
			f.Close()
			if e != nil {
				return e
			}
			progress = true
		}
		if !progress {
			return fmt.Errorf("Unresolved runtime library link")
		}
		links = pending
	}
	return nil
}
