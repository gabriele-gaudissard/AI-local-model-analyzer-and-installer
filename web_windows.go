package main
import("context";"os";"path/filepath")
func portableHardware()Hardware{h,_:=detectHardware();if isPortable(){free,_,e:=portableDisk(portableRoot);if e==nil{h.Disk=float64(free)/(1<<30)}};return completeHardware(h)}
func portableOllama(ctx context.Context)error{if backendName()=="llama.cpp"{return nil};if isPortable(){return startPortableRuntime(ctx)};return prepareStandardRuntime(ctx,func(map[string]any){})}
func launchBrowser(url string)error{c:=hidden("rundll32.exe","url.dll,FileProtocolHandler",url);if e:=c.Start();e!=nil{return e};go func(){_ = c.Wait()}();return nil}
func installChatShortcut()(string,error){if isPortable(){return portableExecutable(portableRoot),nil};target,e:=ensureChatBinary();if e!=nil{return "",e};if e=os.WriteFile(filepath.Join(appDir(),"cyber.ico"),cyberIcon,0600);e!=nil{return "",e};return target,shortcut(target)}
func startInstalledChat()error{c:=hidden(chatExecutable(),"--chat");if e:=c.Start();e!=nil{return e};return c.Process.Release()}
