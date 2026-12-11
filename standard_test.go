package main
import "testing"
func TestModelTypes(t *testing.T) {
	h := Hardware{RAM:64, VRAM:16, Cores:16, Disk:200}
	for _, kind := range []string{"Standard","Uncensored"} {
		allowed := map[string]bool{}
		for _, m := range modelCatalog(kind) { allowed[m.Repo]=true }
		cs := rankType(h,"Coding","Balanced",kind)
		if len(cs)==0 { t.Fatal(kind) }
		for _, c := range cs { if !allowed[c.Model.Repo] { t.Fatal("cross-catalog candidate",kind,c) } }
	}
	if len(standardModels) < 15 { t.Fatal("standard catalog too small") }
}
