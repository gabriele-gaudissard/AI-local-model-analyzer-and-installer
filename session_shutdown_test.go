package main
import("context";"testing";"time")
func TestExplicitExitCancelsAndWaitsForWrites(t *testing.T){
 t.Setenv("LOCALAPPDATA",t.TempDir());s:=&session{};ctx,done,ok:=s.acquire();if !ok{t.Fatal("acquire")};if e:=settleSession(context.Background(),s,false);e==nil{done();t.Fatal("busy operation closed without consent")}
 finished:=make(chan struct{});go func(){<-ctx.Done();time.Sleep(20*time.Millisecond);done();close(finished)}()
 if e:=settleSession(context.Background(),s,true);e!=nil{t.Fatal(e)};select{case <-finished:default:t.Fatal("exit returned before pending writer released")};if _,_,ok:=s.acquire();ok{t.Fatal("closing session accepted a new operation")}
}
func TestExitDoesNotClaimUnreleasedStorage(t *testing.T){s:=&session{busy:true};ctx,cancel:=context.WithTimeout(context.Background(),time.Millisecond);defer cancel();if e:=settleSession(ctx,s,true);e==nil{t.Fatal("unresponsive writer was reported stopped")}}

func TestExitCancelsBackgroundModelDiscoveryWithoutDownloadConfirmation(t *testing.T){
 t.Setenv("LOCALAPPDATA",t.TempDir());s:=&session{};ctx,done,ok:=s.acquireOperation(true);if !ok{t.Fatal("background scan acquire")}
 released:=make(chan struct{});go func(){<-ctx.Done();done();close(released)}()
 if e:=settleSession(context.Background(),s,false);e!=nil{t.Fatal("background discovery blocked controlled exit",e)}
 select{case <-released:case <-time.After(time.Second):t.Fatal("background discovery did not finish releasing storage")}
}
