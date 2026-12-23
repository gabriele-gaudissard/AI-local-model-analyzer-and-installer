package main
import(_ "embed";"encoding/json")
//go:embed portable_notices.json
var portableNoticeJSON []byte
type portableNoticeText struct{Label,Hint,Risks,Title,Continue,Cancel,Body string}
var portableNotices=func()map[string]portableNoticeText{var m map[string]portableNoticeText;if e:=json.Unmarshal(portableNoticeJSON,&m);e!=nil{panic(e)};return m}()
func portableNoticeFor(code string)portableNoticeText{if n,ok:=portableNotices[code];ok{return n};return portableNotices["en"]}
