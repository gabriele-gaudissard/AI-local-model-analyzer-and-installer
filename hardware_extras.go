package main
import("context";"os/exec";"runtime";"strconv";"strings";"time")
func hardwareCommand(name string,args ...string)string{ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second);defer cancel();cmd:=exec.CommandContext(ctx,name,args...);configureUpdateProcess(cmd);if isolatedStorageRoot()!=""{env,e:=portableSubprocessEnv(nil);if e!=nil{return ""};cmd.Env=env};raw,_:=cmd.Output();return strings.TrimSpace(string(raw))}
func completeHardware(h Hardware)Hardware{
 h.OS=runtime.GOOS;h.Architecture=runtime.GOARCH
 lines:=hardwareCommand("nvidia-smi","--query-gpu=name,memory.total,memory.free,driver_version","--format=csv,noheader,nounits")
 for _,line:=range strings.Split(lines,"\n"){f:=strings.Split(line,",");if len(f)!=4{continue};total,_:=strconv.ParseFloat(strings.TrimSpace(f[1]),64);free,e:=strconv.ParseFloat(strings.TrimSpace(f[2]),64);if e==nil&&total/1024>=h.VRAM{free/=1024;h.VRAMAvailable=&free;h.GPUDriver=strings.TrimSpace(f[3])}}
 if runtime.GOOS=="darwin"{page,_:=strconv.ParseFloat(hardwareCommand("sysctl","-n","hw.pagesize"),64);var pages float64;for _,line:=range strings.Split(hardwareCommand("vm_stat"),"\n"){key,value,ok:=strings.Cut(line,":");if !ok{continue};if key=="Pages free"||key=="Pages inactive"||key=="Pages speculative"{n,_:=strconv.ParseFloat(strings.TrimRight(strings.TrimSpace(value),"."),64);pages+=n}};if page>0&&pages>0{h.Available=min(h.RAM,pages*page/(1<<30))}}
 return h
}
