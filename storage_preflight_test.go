package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestStorageLimitsUseLargestFileNotAggregate(t *testing.T) {
	b := storageInfo{Filesystem: "FAT32", Available: 250 << 30, Total: 256 << 30, MaximumFileSize: fat32MaximumFile}
	for _, size := range []uint64{1, 1 << 30, fat32MaximumFile} {
		if e := evaluateStorage(b, 20<<30, size); e != nil {
			t.Fatal("compatible individual file blocked", size, e)
		}
	}
	var f *storageFailure
	if e := evaluateStorage(b, 10<<30, 4<<30); !errors.As(e, &f) || f.Code != "filesystem_limit" {
		t.Fatal(e)
	}
	for _, fs := range []string{"exFAT", "NTFS", "APFS", "ext4", "unknown"} {
		v := b
		v.Filesystem = fs
		v.MaximumFileSize = 0
		if e := evaluateStorage(v, 30<<30, 20<<30); e != nil {
			t.Fatal(fs, e)
		}
	}
	b.ReadOnly = true
	if e := evaluateStorage(b, 1, 1); !errors.As(e, &f) || f.Code != "read_only" {
		t.Fatal(e)
	}
	b.ReadOnly = false
	b.Available = 0
	if e := evaluateStorage(b, 1, 1); !errors.As(e, &f) || f.Code != "insufficient_space" {
		t.Fatal(e)
	}
}
func TestStoragePreflightReportsAndPreservesMissingDestination(t *testing.T) {
	p := filepath.Join(t.TempDir(), "USB with spaces-é-日本語")
	if e := os.Mkdir(p, 0700); e != nil {
		t.Fatal(e)
	}
	i, e := preflightStorage(p, 1, 1, true)
	if e != nil || i.Total == 0 || i.Total < i.Available {
		t.Fatal(i, e)
	}
	files, e := os.ReadDir(p)
	if e != nil || len(files) != 0 {
		t.Fatal("write probe leaked", files, e)
	}
	missing := filepath.Join(p, "missing")
	_, e = preflightStorage(missing, 1, 1, true)
	var f *storageFailure
	if !errors.As(e, &f) || f.Code != "drive_unavailable" {
		t.Fatal(e)
	}
	if _, e = os.Stat(missing); !os.IsNotExist(e) {
		t.Fatal("missing destination created")
	}
}
func TestStorageFilesystemNames(t *testing.T) {
	for raw, want := range map[string]string{"vfat": "FAT32", "FAT32": "FAT32", "exfat": "exFAT", "ntfs3": "NTFS", "apfs": "APFS", "": "unknown"} {
		if got := normalizeStorageFilesystem(raw); got != want {
			t.Fatal(raw, got, want)
		}
	}
}
