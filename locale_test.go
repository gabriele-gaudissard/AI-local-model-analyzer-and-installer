package main
import("testing";"strings")
func TestLocales(t *testing.T){
 if len(languageCodes)!=10||len(languageNames)!=10{t.Fatal("language count")}
 rows:=strings.Split(localeRowsA+"\n"+localeRowsB+"\n"+localeRowsC+"\n"+localeRowsD+"\n"+localeRowsE+"\n"+localeRowsF,"\n")
 seen:=map[string]bool{}
 for _,row:=range rows{f:=strings.Split(row,"|");if len(f)!=10||seen[f[0]]{t.Fatal("bad or duplicate row",f[0])};seen[f[0]]=true;for _,v:=range f{if strings.TrimSpace(v)==""{t.Fatal("missing translation",f[0])}}}
 for _,m:=range dictionaries{for _,k:=range []string{"Language","Send","Check for updates","Update integrity check failed","Install selected model","Model type","No valid saved configuration. Run the model installer again."}{if m[k]==""{t.Fatal(k)}}}
}
func TestLanguagePreference(t *testing.T){t.Setenv("LOCALAPPDATA",t.TempDir());old:=currentLanguage.Load();defer currentLanguage.Store(old);if e:=saveLanguage("it");e!=nil{t.Fatal(e)};loadLanguage();if languageID()!="it"{t.Fatal(languageID())};if e:=saveLanguage("invalid");e==nil{t.Fatal("invalid language accepted")}}
