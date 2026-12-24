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
 if llamaRuntimeVersion()=="b13636"{return legacyLlamaDistributionMode(mode)}
 if mode=="cpu"||mode=="metal"&&platformKey()=="darwin-arm64"{return llamaDistribution()}
 if mode=="vulkan"{switch platformKey(){
 case "windows-amd64":return llamaAsset{"llama-b13698-bin-win-vulkan-x64.zip","3df0a4dc7baa7a341b331b5469bca1d5bbb0550456388e2f40f7de7c2f72d8ec",31177446},nil
 case "linux-amd64":return llamaAsset{"llama-b13698-bin-ubuntu-vulkan-x64.tar.gz","1bab57d478dc29b2889b559330733677c9562c18b2deb7fc175a74e8518bb41e",29511965},nil
 case "linux-arm64":return llamaAsset{"llama-b13698-bin-ubuntu-vulkan-arm64.tar.gz","59ab8a1066b63c0e6e8f4ccbc17d3538fa707da20e20a8afaeab42451503e725",24948827},nil
 }}
 return llamaAsset{},fmt.Errorf("Requested acceleration runtime is unavailable for this platform")
}
type llamaLogCapture struct{mu sync.Mutex;text string}
func(l *llamaLogCapture)Write(b []byte)(int,error){l.mu.Lock();defer l.mu.Unlock();l.text+=string(b);if len(l.text)>128<<10{l.text=l.text[len(l.text)-(128<<10):]};return len(b),nil}
var offloadPattern=regexp.MustCompile("offloaded ([0-9]+)/[0-9]+ layers")
func(l *llamaLogCapture)layers()int{l.mu.Lock();defer l.mu.Unlock();m:=offloadPattern.FindAllStringSubmatch(l.text,-1);if len(m)==0{return 0};n,_:=strconv.Atoi(m[len(m)-1][1]);return n}
