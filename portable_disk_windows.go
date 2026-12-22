//go:build windows

package main
import("fmt";"path/filepath";"syscall";"unsafe")
var volumeInfo=syscall.NewLazyDLL("kernel32.dll").NewProc("GetVolumeInformationW")
func portableDisk(p string)(uint64,string,error){
 free:=diskFree(p);if free==0{return 0,"",fmt.Errorf("Portable storage is unavailable")}
 root:=filepath.VolumeName(p)+"\\";a,e:=syscall.UTF16PtrFromString(root);if e!=nil{return 0,"",e};var fs [32]uint16
 r,_,err:=volumeInfo.Call(uintptr(unsafe.Pointer(a)),0,0,0,0,0,uintptr(unsafe.Pointer(&fs[0])),uintptr(len(fs)));if r==0{return 0,"",err};return free,syscall.UTF16ToString(fs[:]),nil
}
