package main
import("debug/elf";"debug/macho";"debug/pe";"fmt";"runtime")
func runtimeBinaryCompatible(path string)error{
 bad:=fmt.Errorf("Runtime binary does not match the current operating system and architecture")
 switch runtime.GOOS{
 case "windows":f,e:=pe.Open(path);if e!=nil{return bad};defer f.Close();if runtime.GOARCH=="amd64"&&f.Machine==pe.IMAGE_FILE_MACHINE_AMD64{return nil}
 case "linux":f,e:=elf.Open(path);if e!=nil{return bad};defer f.Close();if runtime.GOARCH=="amd64"&&f.Machine==elf.EM_X86_64||runtime.GOARCH=="arm64"&&f.Machine==elf.EM_AARCH64{return nil}
 case "darwin":want:=macho.CpuAmd64;if runtime.GOARCH=="arm64"{want=macho.CpuArm64};if f,e:=macho.Open(path);e==nil{defer f.Close();if f.Cpu==want{return nil}}else if fat,e:=macho.OpenFat(path);e==nil{defer fat.Close();for _,arch:=range fat.Arches{if arch.Cpu==want{return nil}}}
 };return bad
}
