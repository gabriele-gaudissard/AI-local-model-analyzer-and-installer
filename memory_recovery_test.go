package main
import("os";"testing")
func TestRecoverCorruptedMemory(t *testing.T){s:=memoryStore{Dir:t.TempDir()};r,e:=newMemory("original","");if e!=nil{t.Fatal(e)};if e=s.write(r,"");e!=nil{t.Fatal(e)};updated,e:=reviseMemory(r,"edited","",false);if e!=nil{t.Fatal(e)};if e=s.write(updated,r.Revision);e!=nil{t.Fatal(e)}
 if e=os.WriteFile(s.path(r.ID),[]byte("corrupt"),0600);e!=nil{t.Fatal(e)};backups,e:=s.backups();if e!=nil||len(backups)!=1{t.Fatal(backups,e)};if e=s.recover(r.ID,r.Revision);e!=nil{t.Fatal(e)};fixed,e:=s.read(r.ID);if e!=nil||fixed.Content!="original"||fixed.Revision==r.Revision{t.Fatal(fixed,e)}}
