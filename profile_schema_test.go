package main
import("encoding/json";"os";"path/filepath";"testing")
func TestLegacyProfileSchemaBackupAndFutureRejection(t *testing.T){
 path:=filepath.Join(t.TempDir(),"config.json");c:=defaults();c.Schema=0;raw,_:=json.Marshal(c);if e:=os.WriteFile(path,raw,0600);e!=nil{t.Fatal(e)};c.Options.Temperature=.25;if e:=writeVersionedProfile(path,c);e!=nil{t.Fatal(e)};b,e:=os.ReadFile(filepath.Join(filepath.Dir(path),"backups",filepath.Base(path)+"-"+digest(raw)+".json"));if e!=nil||string(b)!=string(raw){t.Fatal("legacy profile not preserved",e)}
 c.Schema=99;future,_:=json.Marshal(c);if e=os.WriteFile(path,future,0600);e!=nil{t.Fatal(e)};c.Schema=1;if e=writeVersionedProfile(path,c);e==nil{t.Fatal("future schema overwritten")};b,_=os.ReadFile(path);if string(b)!=string(future){t.Fatal("future data changed")}
}
