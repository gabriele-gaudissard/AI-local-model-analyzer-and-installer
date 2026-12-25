package main
import("context";"fmt";"time")
func settleSession(ctx context.Context,s *session,cancelActive bool)error{
 s.Lock();if s.busy&&!cancelActive&&!s.backgroundModelScan{s.Unlock();return fmt.Errorf("Another operation is running.")};s.closing=true;if s.cancel!=nil&&(cancelActive||s.backgroundModelScan){s.cancel()};s.Unlock()
 q,cancel:=context.WithTimeout(ctx,30*time.Second);defer cancel();ticker:=time.NewTicker(25*time.Millisecond);defer ticker.Stop()
 for{s.Lock();busy:=s.busy;s.Unlock();if !busy{return nil};select{case <-q.Done():s.Lock();s.closing=false;s.Unlock();return fmt.Errorf("Operation has not stopped; storage is still in use");case <-ticker.C:}}
}
