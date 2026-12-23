package main

import("encoding/json";"fmt";"io";"os";"os/exec")
// A private pipe stays open for the owner's lifetime. EOF also arrives after a
// crash, so Unix children cannot outlive an abruptly terminated UI/broker.
func startGuardedRuntime(c *exec.Cmd)(*processTree,error){
 original:=append([]string{},c.Args...);self,e:=os.Executable();if e!=nil{return nil,e}
 c.Path=self;c.Args=[]string{self,"--owned-runtime"};pipe,e:=c.StdinPipe();if e!=nil{return nil,e}
 if e=c.Start();e!=nil{pipe.Close();return nil,e}
 tree,e:=ownProcess(c);if e!=nil{pipe.Close();c.Process.Kill();c.Wait();return nil,e}
 if e=json.NewEncoder(pipe).Encode(original);e!=nil{pipe.Close();tree.stop();c.Process.Kill();c.Wait();return nil,e}
 return tree,nil
}
func handleRuntimeGuardian()bool{
 if len(os.Args)!=2||os.Args[1]!="--owned-runtime"{return false}
 return runRuntimeGuardian()
}
func runRuntimeGuardian()bool{
 var args []string;decoder:=json.NewDecoder(io.LimitReader(os.Stdin,64<<10));if decoder.Decode(&args)!=nil||len(args)==0||len(args)>128{return true}
 c:=exec.Command(args[0],args[1:]...);c.Stdout=os.Stdout;c.Stderr=os.Stderr
 if e:=c.Start();e!=nil{fmt.Fprintln(os.Stderr,e);return true}
 dead:=make(chan struct{});go func(){_ = c.Wait();close(dead)}();lost:=make(chan struct{});go func(){_,_=io.Copy(io.Discard,os.Stdin);close(lost)}()
 select{case <-dead:return true;case <-lost:stopGuardianRuntime(c);<-dead;return true}
}
