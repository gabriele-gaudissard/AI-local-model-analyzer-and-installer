package main
import("context";"fmt";"net/http";"net/http/httptest";"os";"path/filepath";"testing")
func TestVerifiedDownloadResume(t *testing.T){
 data:=[]byte("verified-download-content");srv:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){if r.Header.Get("Range")!="bytes=8-"{t.Error("resume range",r.Header.Get("Range"))};w.Header().Set("Content-Range",fmt.Sprintf("bytes 8-%d/%d",len(data)-1,len(data)));w.WriteHeader(206);_,_=w.Write(data[8:])}));defer srv.Close()
 path:=filepath.Join(t.TempDir(),"runtime");if e:=os.WriteFile(path+".partial",data[:8],0600);e!=nil{t.Fatal(e)};if e:=downloadVerified(context.Background(),srv.URL,path,digest(data),int64(len(data)),func(int64,int64){});e!=nil{t.Fatal(e)};if b,e:=os.ReadFile(path);e!=nil||string(b)!=string(data){t.Fatal(string(b),e)}
}
