package main
import "testing"
func TestPersonalizedProfiles(t *testing.T) {
	h:=Hardware{RAM:64,VRAM:16,Cores:16,Disk:200}
	m:=standardModels[0]
	c,ok:=fit(h,m,quants[2],1,"Coding","Balanced");if !ok{t.Fatal("fit")}
	a:=personalizedConfig(c,"Coding","Balanced",h);b:=personalizedConfig(c,"Daily use","Balanced",h);s:=personalizedConfig(c,"Coding","Speed",h)
	if a.Options.Temperature>=b.Options.Temperature || a.Options.NumCtx!=c.Context || a.Options.NumPredict>c.Context/2 || a.Options.NumThread!=8 || s.Options.NumPredict>1024 || s.Think {t.Fatal(a,b,s)}
	if len(standardModels)!=79||len(models)!=73 {t.Fatal(len(standardModels),len(models))}
}
