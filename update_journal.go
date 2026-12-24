package main

import (
	"fmt"
	"io"
	"os"
)

// Journals are bounded regular files, never a reason to follow an unexpected
// link or allocate memory according to an unchecked corrupt file size.
func readUpdateJournal(path string, limit int64) ([]byte, error) {
	st, e := os.Lstat(path)
	if e != nil {
		return nil, e
	}
	if !st.Mode().IsRegular() || st.Size() > limit {
		return nil, fmt.Errorf("Invalid update recovery journal")
	}
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	opened, e := f.Stat()
	if e != nil {
		return nil, e
	}
	if !os.SameFile(st, opened) || !opened.Mode().IsRegular() {
		return nil, fmt.Errorf("Update recovery journal changed while opening")
	}
	b, e := io.ReadAll(io.LimitReader(f, limit+1))
	if e != nil {
		return nil, e
	}
	if int64(len(b)) > limit {
		return nil, fmt.Errorf("Update recovery journal exceeds size limit")
	}
	return b, nil
}
