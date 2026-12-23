package main
import("fmt";"os";"path/filepath";"regexp";"runtime";"strconv";"strings";"sync";"sync/atomic")
var failedAcceleration sync.Map
func resetAccelerationAttempts(){failedAcceleration.Range(func(key,value any)bool{failedAcceleration.Delete(key);return true})}
type llamaStatus struct{Device,Model,Warning string;OffloadedLayers int}
var llamaStatusValue atomic.Value
func integratedStatus()llamaStatus{if v:=llamaStatusValue.Load();v!=nil{return v.(llamaStatus)};return llamaStatus{Device:"CPU"}}
func accelerationPreference()string{raw,e:=os.ReadFile(filepath.Join(appDir(),"acceleration.txt"));if e==nil&&contains([]string{"auto","cpu","vulkan","metal"},string(raw)){return string(raw)};return "auto"}
func desiredAcceleration()string{
 p:=accelerationPreference();if p!="auto"{return p}
 if runtime.GOOS=="darwin"&&runtime.GOARCH=="arm64"{return "metal"}
 h:=portableHardware();if h.VRAM>0&&!strings.Contains(strings.ToLower(h.GPU),"basic display"){return "vulkan"};return "cpu"
}
func llamaDistributionMode(mode string)(llamaAsset,error){
 if mode=="cpu"||mode=="metal"&&platformKey()=="darwin-arm64"{return llamaDistribution()}
 if mode=="vulkan"{switch platformKey(){
 case "windows-amd64":return llamaAsset{"llama-b13636-bin-win-vulkan-x64.zip","53b2798a10f5a336992037d8801986596dfb0050c068c7cfff16e9ee789596eb",31155240},nil
 case "linux-amd64":return llamaAsset{"llama-b13636-bin-ubuntu-vulkan-x64.tar.gz","3bf050c0099229be0faef2627cf56e345a7c101e05122d2d0cc6abb7c1c19b7c",29495405},nil
 case "linux-arm64":return llamaAsset{"llama-b13636-bin-ubuntu-vulkan-arm64.tar.gz","600d60ae26529885c207fda6146c8db98d0602ef1191fbedf8343d926e3bcd52",24923981},nil
 }}
 return llamaAsset{},fmt.Errorf("Requested acceleration runtime is unavailable for this platform")
}
type llamaLogCapture struct{mu sync.Mutex;text string}
func(l *llamaLogCapture)Write(b []byte)(int,error){l.mu.Lock();defer l.mu.Unlock();l.text+=string(b);if len(l.text)>128<<10{l.text=l.text[len(l.text)-(128<<10):]};return len(b),nil}
var offloadPattern=regexp.MustCompile("offloaded ([0-9]+)/[0-9]+ layers")
func(l *llamaLogCapture)layers()int{l.mu.Lock();defer l.mu.Unlock();m:=offloadPattern.FindAllStringSubmatch(l.text,-1);if len(m)==0{return 0};n,_:=strconv.Atoi(m[len(m)-1][1]);return n}
