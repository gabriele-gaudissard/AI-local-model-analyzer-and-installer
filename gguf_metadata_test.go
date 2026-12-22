package main
import("encoding/binary";"os";"path/filepath";"testing")
func TestGGUFMetadataBounds(t *testing.T){p:=filepath.Join(t.TempDir(),"model.gguf");f,e:=os.Create(p);if e!=nil{t.Fatal(e)};f.Write([]byte("GGUF"));binary.Write(f,binary.LittleEndian,uint32(3));binary.Write(f,binary.LittleEndian,uint64(0));binary.Write(f,binary.LittleEndian,uint64(2))
 text:=func(s string){binary.Write(f,binary.LittleEndian,uint64(len(s)));f.Write([]byte(s))}
 text("general.architecture");binary.Write(f,binary.LittleEndian,uint32(8));text("llama")
 text("tokenizer.chat_template");binary.Write(f,binary.LittleEndian,uint32(8));text("{{ messages }}");f.Close()
 m,e:=inspectGGUF(p);if e!=nil||m.Architecture!="llama"||m.Template==""{t.Fatal(m,e)}
 if e=os.WriteFile(p,[]byte("GGUF"),0600);e!=nil{t.Fatal(e)};if _,e=inspectGGUF(p);e==nil{t.Fatal("truncated metadata accepted")}
}
func TestAccelerationAssetSelection(t *testing.T){for _,mode:=range []string{"cpu","vulkan","metal"}{a,e:=llamaDistributionMode(mode);if e==nil&&(!hashPattern.MatchString(a.Hash)||a.Size<=0){t.Fatal(mode,a)}};if _,e:=llamaDistributionMode("invalid");e==nil{t.Fatal("unknown mode accepted")}}
