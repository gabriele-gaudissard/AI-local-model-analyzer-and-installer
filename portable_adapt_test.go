package main
import("testing")
func TestTemporaryHardwareAdaptation(t *testing.T){c:=defaults();c.Options.NumThread=32;c.Options.NumCtx=8192;c.Options.NumPredict=4096;adjusted,_:=adaptPortableProfile(c,Hardware{Cores:4,RAM:8,Available:6},4<<30);if adjusted.Options.NumThread!=4||adjusted.Options.NumCtx!=4096||c.Options.NumCtx!=8192{t.Fatal("temporary adaptation was not isolated")};_,warning:=adaptPortableProfile(c,Hardware{Cores:2,RAM:4,Available:2},8<<30);if warning==""{t.Fatal("oversized model not warned")}}
