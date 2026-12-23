package main
import(_ "embed";"encoding/json";"sort";"strings")
//go:embed localized_errors.json
var localizedErrorsJSON []byte
var errorCatalog=func()struct{Messages map[string]map[string]string;Prefixes map[string]string}{var m struct{Messages map[string]map[string]string;Prefixes map[string]string};if e:=json.Unmarshal(localizedErrorsJSON,&m);e!=nil{panic(e)};return m}()
var localizedErrorPrefixes=func()[]string{keys:=[]string{};for k:=range errorCatalog.Prefixes{keys=append(keys,k)};sort.Slice(keys,func(i,j int)bool{return len(keys[i])>len(keys[j])});return keys}()
func localizedError(raw string)string{
 normalized:=normalizeUI(raw);if translated,ok:=dictionaries[currentLanguage.Load()][normalized];ok{return translated}
 code:="generic";for _,key:=range localizedErrorPrefixes{if strings.HasPrefix(raw,key)||strings.HasPrefix(normalized,key){code=errorCatalog.Prefixes[key];break}}
 if code=="generic"{lower:=strings.ToLower(raw);if strings.Contains(lower,"permission denied")||strings.Contains(lower,"no such file")||strings.Contains(lower,"read-only"){code="storage"};if strings.Contains(lower,"no space"){code="space"}}
 text:=errorCatalog.Messages[code][languageID()];if text==""{text=errorCatalog.Messages[code]["en"]};return text
}
