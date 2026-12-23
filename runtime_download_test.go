package main
import("archive/tar";"compress/gzip";"os";"path/filepath";"testing")
func TestRuntimeArchiveLinks(t *testing.T){dir:=t.TempDir();p:=filepath.Join(dir,"runtime.tar.gz");f,e:=os.Create(p);if e!=nil{t.Fatal(e)};gz:=gzip.NewWriter(f);tw:=tar.NewWriter(gz);data:=[]byte("library")
 for _,h:=range []*tar.Header{{Name:"bin/lib.so.1",Mode:0700,Size:int64(len(data)),Typeflag:tar.TypeReg},{Name:"bin/lib.so",Linkname:"lib.so.1",Typeflag:tar.TypeSymlink}}{if e=tw.WriteHeader(h);e!=nil{t.Fatal(e)};if h.Typeflag==tar.TypeReg{if _,e=tw.Write(data);e!=nil{t.Fatal(e)}}};tw.Close();gz.Close();f.Close();dst:=filepath.Join(dir,"out");if e=extractRuntime(p,dst);e!=nil{t.Fatal(e)};st,e:=os.Lstat(filepath.Join(dst,"bin","lib.so"));if e!=nil||!st.Mode().IsRegular(){t.Fatal(st,e)}
}
