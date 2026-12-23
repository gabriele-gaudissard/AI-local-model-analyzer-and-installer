package main
import("bytes";"encoding/json";"net/http";"net/http/httptest";"testing")
func TestExplicitMemoryConflictResolution(t *testing.T){
 a:=memoryStore{Dir:t.TempDir(),Origin:"local"};b:=memoryStore{Dir:t.TempDir(),Origin:"usb"}
 r,e:=newMemory("local fact","project");if e!=nil{t.Fatal(e)};if e=a.write(r,"");e!=nil{t.Fatal(e)};if e=b.write(r,"");e!=nil{t.Fatal(e)}
 different,e:=reviseMemory(r,"portable fact","project",false);if e!=nil{t.Fatal(e)};if e=b.write(different,r.Revision);e!=nil{t.Fatal(e)}
 manager:=&memoryManager{hostAllowed:true,local:a,usb:b};mux:=http.NewServeMux();manager.register(mux,&session{})
 body,_:=json.Marshal(map[string]string{"Action":"resolve","Origin":"local","Destination":"usb","ID":r.ID,"Revision":r.Revision,"TargetRevision":different.Revision})
 w:=httptest.NewRecorder();mux.ServeHTTP(w,httptest.NewRequest("POST","/api/memory",bytes.NewReader(body)));if w.Code!=200{t.Fatal(w.Code,w.Body.String())}
 resolved,e:=b.read(r.ID);if e!=nil||resolved.Content!=r.Content{t.Fatal(resolved,e)};if len(mergeMemory([]memoryStore{a,b}).Entries)!=1{t.Fatal("resolution lost identity")}
 w=httptest.NewRecorder();mux.ServeHTTP(w,httptest.NewRequest("POST","/api/memory",bytes.NewReader(body)));if w.Code==200{t.Fatal("stale revision accepted")}
}
