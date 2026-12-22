package main
import("strings";"testing")
func TestExtraLocaleCoverage(t *testing.T){for key,translations:=range extraUI{for _,lang:=range languageCodes{if strings.TrimSpace(translations[lang])==""{t.Fatal(key,lang)}}};for code,translations:=range errorCatalog.Messages{for _,lang:=range languageCodes{if strings.TrimSpace(translations[lang])==""{t.Fatal(code,lang)}}};for prefix,code:=range errorCatalog.Prefixes{if _,ok:=errorCatalog.Messages[code];!ok{t.Fatal(prefix,code)}}}
