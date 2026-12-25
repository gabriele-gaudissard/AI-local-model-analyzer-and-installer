package main

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
)

const fat32MaximumFile = uint64(1<<32 - 1)

type storageInfo struct {
	Path, Filesystem                  string
	Total, Available, MaximumFileSize uint64
	ReadOnly                          bool
	Warning                           string `json:",omitempty"`
}
type storageFailure struct {
	Code                  string
	Storage               storageInfo
	Required, LargestFile uint64
	Cause                 error `json:"-"`
}

func (e *storageFailure) Error() string {
	switch e.Code {
	case "filesystem_limit":
		return "FAT32 cannot store a file of 4 GiB or larger. Free space does not remove this limit. Choose exFAT or NTFS, or a smaller supported model. Formatting deletes all data; this application never formats drives."
	case "insufficient_space":
		return "There is not enough available space on the selected destination."
	case "read_only":
		return "The selected filesystem is read-only. Choose a writable destination."
	case "write_denied":
		return "Write access to the selected destination was denied. Check its permissions."
	case "drive_unavailable":
		return "The selected drive or directory is unavailable. Reconnect it without changing the storage destination."
	case "invalid_path":
		return "Select an existing absolute destination directory."
	default:
		return "An I/O error occurred on the selected destination. No alternative destination was selected."
	}
}
func (e *storageFailure) Unwrap() error { return e.Cause }
func normalizeStorageFilesystem(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "fat32", "vfat", "msdos":
		return "FAT32"
	case "exfat":
		return "exFAT"
	case "ntfs", "ntfs3":
		return "NTFS"
	case "apfs":
		return "APFS"
	case "hfs", "hfs+":
		return "HFS+"
	case "":
		return "unknown"
	default:
		return name
	}
}
func inspectStorage(path string) (storageInfo, error) {
	i := storageInfo{Path: path}
	if !filepath.IsAbs(path) {
		return i, &storageFailure{Code: "invalid_path", Storage: i}
	}
	st, e := os.Stat(path)
	if e != nil {
		return i, &storageFailure{Code: "drive_unavailable", Storage: i, Cause: e}
	}
	if !st.IsDir() {
		return i, &storageFailure{Code: "invalid_path", Storage: i}
	}
	i, e = nativeStorageInfo(filepath.Clean(path))
	if e != nil {
		return i, &storageFailure{Code: "storage_io", Storage: i, Cause: e}
	}
	i.Path = filepath.Clean(path)
	i.Filesystem = normalizeStorageFilesystem(i.Filesystem)
	if i.Filesystem == "FAT32" {
		i.MaximumFileSize = fat32MaximumFile
	}
	if i.Filesystem == "exFAT" {
		i.Warning = "exFAT works across platforms but lacks journaling. Keep verified backups and use safe removal."
	}
	if i.Filesystem == "unknown" {
		i.Warning = "Filesystem limits are unknown. File integrity and runtime compatibility still require verification."
	}
	return i, nil
}
func evaluateStorage(i storageInfo, required, largest uint64) error {
	fail := func(code string) error {
		return &storageFailure{Code: code, Storage: i, Required: required, LargestFile: largest}
	}
	if i.ReadOnly {
		return fail("read_only")
	}
	if i.MaximumFileSize > 0 && largest > i.MaximumFileSize {
		return fail("filesystem_limit")
	}
	if i.Available < required {
		return fail("insufficient_space")
	}
	return nil
}
func preflightStorage(path string, required, largest uint64, probe bool) (storageInfo, error) {
	i, e := inspectStorage(path)
	if e != nil {
		return i, e
	}
	if e = evaluateStorage(i, required, largest); e != nil {
		return i, e
	}
	if !probe {
		return i, nil
	}
	f, e := os.CreateTemp(path, ".localai-write-check-")
	if e != nil {
		return i, storageWriteFailure(i, required, largest, e)
	}
	name := f.Name()
	defer os.Remove(name)
	_, e = f.Write([]byte{0})
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e == nil {
		e = os.Remove(name)
	}
	if e != nil {
		return i, storageWriteFailure(i, required, largest, e)
	}
	return i, nil
}
func storageWriteFailure(i storageInfo, required, largest uint64, e error) error {
	code := "storage_io"
	if errors.Is(e, os.ErrPermission) {
		code = "write_denied"
	}
	if errors.Is(e, os.ErrNotExist) {
		code = "drive_unavailable"
	}
	return &storageFailure{Code: code, Storage: i, Required: required, LargestFile: largest, Cause: e}
}

// Inspect the intended filesystem without recreating a disconnected portable
// mount or choosing an alternative download destination.
func preflightDownloadStorage(path string, size int64) error {
	if size < 1 {
		return fmt.Errorf("Invalid download integrity metadata")
	}
	return preflightTransferStorage(path, size, ".partial")
}
func preflightTransferStorage(path string, size int64, partialSuffix string) error {
	if size < 0 || !filepath.IsAbs(path) {
		return fmt.Errorf("Invalid download integrity metadata")
	}
	if root := isolatedStorageRoot(); root != "" {
		if e := verifyPortablePresence(); e != nil {
			return &storageFailure{Code: "drive_unavailable", Storage: storageInfo{Path: root}, Cause: e}
		}
		if st, e := os.Stat(root); e != nil || !st.IsDir() {
			return &storageFailure{Code: "drive_unavailable", Storage: storageInfo{Path: root}, Cause: e}
		}
	}
	dir := filepath.Dir(path)
	for {
		if st, e := os.Stat(dir); e == nil {
			if !st.IsDir() {
				return &storageFailure{Code: "invalid_path", Storage: storageInfo{Path: dir}}
			}
			break
		} else if !os.IsNotExist(e) {
			return storageWriteFailure(storageInfo{Path: dir}, uint64(size), uint64(size), e)
		}
		next := filepath.Dir(dir)
		if next == dir {
			return &storageFailure{Code: "drive_unavailable", Storage: storageInfo{Path: dir}}
		}
		dir = next
	}
	remaining := uint64(size)
	if st, e := os.Lstat(path + partialSuffix); partialSuffix != "" && e == nil && st.Mode().IsRegular() && st.Size() > 0 && st.Size() <= size {
		remaining -= uint64(st.Size())
	}
	if remaining > math.MaxUint64-(64<<20) {
		return fmt.Errorf("Invalid download size")
	}
	_, e := preflightStorage(dir, remaining+(64<<20), uint64(size), true)
	return e
}

func largestMigrationFile(files []migrationFile) uint64 {
	var largest uint64
	for _, f := range files {
		if f.Size > 0 && uint64(f.Size) > largest {
			largest = uint64(f.Size)
		}
	}
	return largest
}

func storageErrorEvent(e error) map[string]any {
	result := map[string]any{"error": e.Error()}
	var runtimeFailure *llamaFailure
	if errors.As(e, &runtimeFailure) {
		result["code"] = runtimeFailure.Code
		result["technical"] = runtimeFailure.technical()
	}
	var failure *storageFailure
	if errors.As(e, &failure) {
		result["code"] = failure.Code
		result["storage"] = failure.Storage
		result["required"] = failure.Required
		result["largestFile"] = failure.LargestFile
		if failure.Cause != nil {
			result["technical"] = failure.Cause.Error()
		}
	}
	return result
}
