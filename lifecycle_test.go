package main
import("testing";"time")
func TestTabLifecycle(t *testing.T){
 now:=time.Now();l:=newLifecycle(now);a:="aaaaaaaaaaaaaaaa";b:="bbbbbbbbbbbbbbbb"
 if !l.touch(a,false,now)||!l.touch(b,false,now){t.Fatal("lease")}
 l.touch(a,true,now);if l.scheduleClose(now.Add(sessionGrace)){t.Fatal("other tab closed")}
 l.touch(b,true,now);if l.scheduleClose(now.Add(sessionGrace-time.Second)){t.Fatal("no refresh grace")}
 l.touch(a,false,now.Add(sessionGrace-time.Second));if l.scheduleClose(now.Add(sessionGrace+time.Second)){t.Fatal("refresh closed")}
 l.touch(a,true,now.Add(sessionGrace+time.Second));if !l.scheduleClose(now.Add(2*sessionGrace+time.Second)){t.Fatal("final tab did not close")}
}
func TestSilentTabLease(t *testing.T){now:=time.Now();l:=newLifecycle(now);l.touch("aaaaaaaaaaaaaaaa",false,now);if l.scheduleClose(now.Add(time.Minute)){t.Fatal("background tab closed")};if l.scheduleClose(now.Add(sessionLease+time.Second)){t.Fatal("no lease grace")};if !l.scheduleClose(now.Add(sessionLease+sessionGrace+time.Second)){t.Fatal("silent tab leaked")}}
