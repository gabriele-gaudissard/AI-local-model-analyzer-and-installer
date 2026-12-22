package main
import(_ "embed";"encoding/json")
//go:embed extra_ui_locales.json
var extraUIJSON []byte
var extraUI=func()map[string]map[string]string{var m map[string]map[string]string;if e:=json.Unmarshal(extraUIJSON,&m);e!=nil{panic(e)};return m}()
