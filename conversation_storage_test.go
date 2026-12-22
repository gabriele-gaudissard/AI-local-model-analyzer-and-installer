package main
import("context";"errors";"os";"testing")
func TestConversationDestinations(t *testing.T){
 stores:=chatStorage{Local:t.TempDir(),USB:t.TempDir()};ctx:=context.Background();c:=conversation{Title:"test",Messages:[]Message{{Role:"user",Content:"one"}}}
 st,e:=stores.apply(ctx,c,chatLocations{Local:true},false);if e!=nil{t.Fatal(e)};c.ID=st.ID
 st,e=stores.apply(ctx,c,chatLocations{USB:true},false);if e!=nil||st.Applied.Local||!st.Applied.USB{t.Fatal(st,e)}
 if _,e=readConversationIn(stores.Local,c.ID);!os.IsNotExist(e){t.Fatal("source retained")}
 c.Messages=append(c.Messages,Message{Role:"assistant",Content:"two"});st,e=stores.apply(ctx,c,chatLocations{Local:true,USB:true},false);if e!=nil{t.Fatal(e)}
 rows,_:=stores.list();if len(rows)!=1{t.Fatal("duplicate logical chat")}
 stores.CheckUSB=func()error{return errors.New("disconnected")}
 _,e=stores.apply(ctx,c,chatLocations{USB:true},false);if e==nil{t.Fatal("missing drive accepted")};if _,e=readConversationIn(stores.Local,c.ID);e!=nil{t.Fatal("source lost")}
 stores.CheckUSB=nil
 if _,e=stores.apply(ctx,c,chatLocations{},false);e==nil{t.Fatal("missing confirmation")}
 st,e=stores.apply(ctx,c,chatLocations{},true);if e!=nil||st.Applied.Local||st.Applied.USB{t.Fatal(st,e)}
}
