//go:build windows

package main
import("fmt";"os/exec";"syscall";"unsafe")
type processTree struct{handle syscall.Handle}
var (
 kernelJob=syscall.NewLazyDLL("kernel32.dll")
 createJob=kernelJob.NewProc("CreateJobObjectW")
 assignJob=kernelJob.NewProc("AssignProcessToJobObject")
 setJob=kernelJob.NewProc("SetInformationJobObject")
 terminateJob=kernelJob.NewProc("TerminateJobObject")
)
type jobBasicLimit struct{PerProcessTime,PerJobTime int64;Flags uint32;MinWS,MaxWS uintptr;ActiveLimit uint32;Affinity uintptr;Priority,Scheduling uint32}
type jobIO struct{ReadOps,WriteOps,OtherOps,ReadBytes,WriteBytes,OtherBytes uint64}
type jobExtended struct{Basic jobBasicLimit;IO jobIO;ProcessMemory,JobMemory,PeakProcessMemory,PeakJobMemory uintptr}
func configureOwnedProcess(c *exec.Cmd){configureUpdateProcess(c)}
func ownProcess(c *exec.Cmd)(*processTree,error){
 h,_,e:=createJob.Call(0,0);if h==0{return nil,e};handle:=syscall.Handle(h)
 info:=jobExtended{};info.Basic.Flags=0x2000 // JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
 r,_,e:=setJob.Call(h,9,uintptr(unsafe.Pointer(&info)),unsafe.Sizeof(info));if r==0{syscall.CloseHandle(handle);return nil,e}
 process,e:=syscall.OpenProcess(0x0100|0x0001|0x0400,false,uint32(c.Process.Pid));if e!=nil{syscall.CloseHandle(handle);return nil,e};defer syscall.CloseHandle(process)
 r,_,e=assignJob.Call(h,uintptr(process));if r==0{syscall.CloseHandle(handle);return nil,fmt.Errorf("Could not contain portable runtime: %w",e)};return &processTree{handle},nil
}
func(t *processTree)stop(){if t!=nil&&t.handle!=0{_,_,_=terminateJob.Call(uintptr(t.handle),0);_ = syscall.CloseHandle(t.handle);t.handle=0}}

func(t *processTree)closeAfterExit(){t.stop()}
