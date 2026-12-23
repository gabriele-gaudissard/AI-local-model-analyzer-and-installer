package main
import("context";"testing")
func TestConversationCASAndIdempotence(t *testing.T){
 stores:=chatStorage{Local:t.TempDir()};ctx:=context.Background();c:=conversation{Title:"CAS",Messages:[]Message{{Role:"user",Content:"one"}}};op,_:=newConversationID()
 st,e:=stores.applyRevision(ctx,c,chatLocations{Local:true},false,nil,op,false);if e!=nil{t.Fatal(e)};c.ID=st.ID
 old:=map[string]string{"local":st.Tokens["local"]};c.Messages=append(c.Messages,Message{Role:"assistant",Content:"two"});op2,_:=newConversationID()
 updated,e:=stores.applyRevision(ctx,c,chatLocations{Local:true},false,old,op2,false);if e!=nil{t.Fatal(e)}
 retry,e:=stores.applyRevision(ctx,c,chatLocations{Local:true},false,old,op2,false);if e!=nil||retry.Tokens["local"]!=updated.Tokens["local"]{t.Fatal(retry,e)}
 stale,_:=newConversationID();if _,e=stores.applyRevision(ctx,c,chatLocations{Local:true},false,old,stale,false);e==nil{t.Fatal("stale writer accepted")}
 del,_:=newConversationID();deleted,e:=stores.applyRevision(ctx,c,chatLocations{},true,updated.Tokens,del,true);if e!=nil{t.Fatal(e)}
 resurrect,_:=newConversationID();if _,e=stores.applyRevision(ctx,c,chatLocations{Local:true},false,updated.Tokens,resurrect,false);e==nil{t.Fatal("deleted chat resurrected")}
 if !deleted.Deleted{t.Fatal("missing deletion state")}
}
