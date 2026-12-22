package main
import("strings";"testing")
func TestPortableNoticeLocalesComplete(t *testing.T){for _,lang:=range languageCodes{n,ok:=portableNotices[lang];if !ok{t.Fatal("missing",lang)};for _,text:=range []string{n.Label,n.Hint,n.Risks,n.Title,n.Continue,n.Cancel,n.Body}{if strings.TrimSpace(text)==""{t.Fatal("empty",lang)}};if strings.Count(n.Body,"•")!=8{t.Fatal("risk sections missing",lang)}};if portableNotices["it"].Continue!="Continua comunque"||portableNotices["it"].Cancel!="Annulla"{t.Fatal("Italian exact labels")}}
