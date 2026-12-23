//go:build darwin || linux
package main
import("os";"errors";"syscall")
func syncStorageDirectory(path string)error{f,e:=os.Open(path);if e!=nil{return e};defer f.Close();e=f.Sync();if errors.Is(e,syscall.EINVAL)||errors.Is(e,syscall.ENOTSUP){return nil};return e}
