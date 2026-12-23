package main
import("fmt";"math")
// Temporary, conservative host adaptation. The saved Config is never mutated.
func adaptPortableProfile(c Config,h Hardware,modelBytes int64)(Config,string){
 if h.Cores>0&&c.Options.NumThread>h.Cores{c.Options.NumThread=h.Cores}
 available:=h.Available;if available<=0{available=h.RAM};available=math.Max(0,available)
 vram:=h.VRAM;if h.VRAMAvailable!=nil{vram=max(0,*h.VRAMAvailable)}
 modelGiB:=float64(modelBytes)/(1<<30)
 if modelGiB>0&&available+vram<modelGiB+2{return c,fmt.Sprintf(translateUI("Model may exceed available host memory: %.1f GiB model, %.1f GiB available RAM plus VRAM. Use a smaller model or close other applications."),modelGiB,available+vram)}
 if available+vram-modelGiB<4&&c.Options.NumCtx>4096{c.Options.NumCtx=4096;c.Options.NumPredict=min(c.Options.NumPredict,2048)}
 return c,""
}
