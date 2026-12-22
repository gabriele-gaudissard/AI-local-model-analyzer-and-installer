package main
import("context";"path/filepath";"testing")
func TestChatAssociatedMemoryDestinations(t *testing.T){
 c:=chatStorage{Local:t.TempDir(),USB:t.TempDir()};ctx:=context.Background();conv:=conversation{Title:"association"};st,e:=c.apply(ctx,conv,chatLocations{Local:true},false);if e!=nil{t.Fatal(e)};conv.ID=st.ID
 local:=memoryStore{Dir:filepath.Join(c.Local,"memory","default"),Origin:"local"};usb:=memoryStore{Dir:filepath.Join(c.USB,"memory","default"),Origin:"usb"}
 exclusive,_:=newMemory("exclusive","");exclusive.ConversationIDs=[]string{conv.ID};if e=local.write(exclusive,"");e!=nil{t.Fatal(e)}
 independent,_:=newMemory("independent","");if e=local.write(independent,"");e!=nil{t.Fatal(e)}
 other,_:=newConversationID();shared,_:=newMemory("shared","");shared.ConversationIDs=[]string{conv.ID,other};if e=local.write(shared,"");e!=nil{t.Fatal(e)}
 st,e=c.apply(ctx,conv,chatLocations{USB:true},false);if e!=nil{t.Fatal(e)}
 moved,e:=usb.read(exclusive.ID);if e!=nil||moved.Deleted{t.Fatal(moved,e)};gone,_:=local.read(exclusive.ID);if !gone.Deleted{t.Fatal("exclusive source retained")}
 retained,_:=local.read(shared.ID);if retained.Deleted||memoryHasChat(retained,conv.ID)||!memoryHasChat(retained,other){t.Fatal("shared references lost",retained)}
 if r,e:=local.read(independent.ID);e!=nil||r.Deleted{t.Fatal("independent lost")}
 if _,e=c.apply(ctx,conv,chatLocations{},true);e!=nil{t.Fatal(e)};if r,_:=usb.read(exclusive.ID);!r.Deleted{t.Fatal("exclusive memory survived session-only transition")}
}
