package main
import("bytes";"context";"encoding/json";"fmt";"os";"os/exec";"path/filepath";"runtime";"strings";"time")
type runtimeSignatureInfo struct{Schema int;Status,Subject string;PublisherVerified bool}
func recordRuntimeSignature(path string)error{
 info:=runtimeSignatureInfo{Schema:1,Status:"Publisher signature unavailable"};ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second);defer cancel()
 if runtime.GOOS=="windows"{
  cmd:=exec.CommandContext(ctx,"powershell.exe","-NoProfile","-NonInteractive","-Command",`$ErrorActionPreference='Stop'; $s=Get-AuthenticodeSignature -LiteralPath $env:LOCALAI_SIGNATURE_TARGET; [pscustomobject]@{Status=[string]$s.Status;Subject=[string]$s.SignerCertificate.Subject}|ConvertTo-Json -Compress`);configureUpdateProcess(cmd);env,e:=portableSubprocessEnv(map[string]string{"LOCALAI_SIGNATURE_TARGET":path,"PSModulePath":filepath.Join(os.Getenv("SystemRoot"),"System32","WindowsPowerShell","v1.0","Modules")});if e!=nil{return e};cmd.Env=env;raw,e:=cmd.Output();if e!=nil{return fmt.Errorf("Publisher signature check failed: %w",e)};var result struct{Status,Subject string};if json.Unmarshal(raw,&result)!=nil{return fmt.Errorf("Invalid publisher signature result")};info.Status=result.Status;info.Subject=result.Subject
  if result.Status!="Valid"&&result.Status!="NotSigned"{return fmt.Errorf("Publisher signature is invalid: %s",result.Status)};subject:=strings.ToLower(result.Subject);info.PublisherVerified=result.Status=="Valid"&&(strings.Contains(subject,"ollama")||strings.Contains(subject,"ggml"))
 }else if runtime.GOOS=="darwin"{
  raw,e:=exec.CommandContext(ctx,"codesign","--verify","--strict",path).CombinedOutput();if e!=nil{if !bytes.Contains(raw,[]byte("not signed at all")){return fmt.Errorf("Runtime code signature verification failed: %s",raw)};info.Status="NotSigned"}else{details,e:=exec.CommandContext(ctx,"codesign","--display","--verbose=4",path).CombinedOutput();if e!=nil{return fmt.Errorf("Runtime code signature details unavailable")};info.Status="Valid code signature; notarization not checked";for _,line:=range strings.Split(string(details),"\n"){if strings.HasPrefix(line,"Authority="){info.Subject+=strings.TrimPrefix(line,"Authority=")+"\n"}};info.PublisherVerified=strings.Contains(strings.ToLower(info.Subject),"ollama")||strings.Contains(strings.ToLower(info.Subject),"ggml")}
 }
 raw,_:=json.MarshalIndent(info,"","  ");return atomicWrite(filepath.Join(filepath.Dir(path),"localai-signature.json"),raw)
}
func ensureRuntimeSignatureRecorded(path string)error{if _,e:=os.Stat(filepath.Join(filepath.Dir(path),"localai-signature.json"));e==nil{return nil};return recordRuntimeSignature(path)}
