package main
import "testing"
func TestUpdateVersions(t *testing.T){for _,x:=range []string{"v4.5","v4.4.1","v5.0"}{if !newer(x,"4.4.0"){t.Fatal(x)}};for _,x:=range []string{"v4.4","v4.3","v4.4-beta","v4.4/evil",""}{if newer(x,"4.4.0"){t.Fatal(x)}}}
func TestUpdateHash(t *testing.T){h:=digest([]byte("test"));if got,e:=manifestHash([]byte(h+"  model\n"),"model");e!=nil||got!=h{t.Fatal(got,e)};if _,e:=manifestHash([]byte(h+" model\n"+h+" model"),"model");e==nil{t.Fatal("duplicate")}}
