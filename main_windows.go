package main

import (
	"context"
 "bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32     = syscall.NewLazyDLL("user32.dll")
	kernel32   = syscall.NewLazyDLL("kernel32.dll")
	gdi32      = syscall.NewLazyDLL("gdi32.dll")
	comctl     = syscall.NewLazyDLL("comctl32.dll")
	create     = user32.NewProc("CreateWindowExW")
	def        = user32.NewProc("DefWindowProcW")
	register   = user32.NewProc("RegisterClassExW")
	show       = user32.NewProc("ShowWindow")
	update     = user32.NewProc("UpdateWindow")
	send       = user32.NewProc("SendMessageW")
	setText    = user32.NewProc("SetWindowTextW")
	getText    = user32.NewProc("GetWindowTextW")
	getLen     = user32.NewProc("GetWindowTextLengthW")
	move       = user32.NewProc("MoveWindow")
	enable     = user32.NewProc("EnableWindow")
	msgbox     = user32.NewProc("MessageBoxW")
	postquit   = user32.NewProc("PostQuitMessage")
	getmsg     = user32.NewProc("GetMessageW")
	translate  = user32.NewProc("TranslateMessage")
	dispatch   = user32.NewProc("DispatchMessageW")
	timer      = user32.NewProc("SetTimer")
	clientRect = user32.NewProc("GetClientRect")
	destroy    = user32.NewProc("DestroyWindow")
	cursor     = user32.NewProc("LoadCursorW")
	focus      = user32.NewProc("SetFocus")
	getModule  = kernel32.NewProc("GetModuleHandleW")
	fontProc   = gdi32.NewProc("CreateFontW")
	getDisk    = kernel32.NewProc("GetDiskFreeSpaceExW")
	initCC     = comctl.NewProc("InitCommonControlsEx")
)

const (
	wmDestroy = 2
	wmSize    = 5
	wmClose   = 16
	wmCommand = 0x111
	wmTimer   = 0x113
	wmSetFont = 0x30
	wsChild   = 0x40000000
	wsVisible = 0x10000000
	wsTab     = 0x10000
	wsVScroll = 0x200000
	wsBorder  = 0x800000
)

type rect struct{ L, T, R, B int32 }
type point struct{ X, Y int32 }
type winmsg struct {
	Hwnd           uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	Pt             point
	Private        uint32
}
type wndclass struct {
	Size, Style                        uint32
	Proc                               uintptr
	ClsExtra, WndExtra                 int32
	Instance, Icon, Cursor, Background uintptr
	Menu, Class                        *uint16
	IconSmall                          uintptr
}

func u16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(strings.ReplaceAll(s, "\x00", ""))
	return p
}
func text(h uintptr, s string) {
	raw:=h==hLog||h==hInput
	for _,f:=range fields{if f==h{raw=true;break}}
	if !raw {
		s = translateUI(s)
	}
	p, _ := syscall.UTF16PtrFromString(strings.ReplaceAll(s, "\x00", ""))
	setText.Call(h, uintptr(unsafe.Pointer(p)))
	runtime.KeepAlive(p)
}
func read(h uintptr) string {
	n, _, _ := getLen.Call(h)
	buf := make([]uint16, n+1)
	getText.Call(h, uintptr(unsafe.Pointer(&buf[0])), n+1)
	return syscall.UTF16ToString(buf)
}
func dialog(s string, flags uintptr) uintptr {
	s = translateUI(s)
	r, _, _ := msgbox.Call(window, uintptr(unsafe.Pointer(u16(s))), uintptr(unsafe.Pointer(u16("Local AI"))), flags)
	return r
}
func active(h uintptr, b bool) {
	var x uintptr
	if b {
		x = 1
	}
	enable.Call(h, x)
}
func pos(h uintptr, x, y, w, z int) {
	if w < 1 {
		w = 1
	}
	if z < 1 {
		z = 1
	}
	move.Call(h, uintptr(x), uintptr(y), uintptr(w), uintptr(z), 1)
}
func child(cls, label string, style, ex, id uintptr) uintptr {
	label = translateUI(label)
	if cls=="BUTTON"{label=strings.ReplaceAll(label,"&","&&")}
	h, _, _ := create.Call(ex, uintptr(unsafe.Pointer(u16(cls))), uintptr(unsafe.Pointer(u16(label))), wsChild|wsVisible|style, 0, 0, 10, 10, window, id, instance, 0)
	send.Call(h, wmSetFont, normalFont, 1)
	return h
}
func makeFont(height int, weight uintptr) uintptr {
	f, _, _ := fontProc.Call(uintptr(height), 0, 0, 0, weight, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(u16("Segoe UI"))))
	return f
}

var window, instance, normalFont, titleFont, hSub2 uintptr
var modeChat bool
var wizardMode bool
var selectedConfig Config
var hLogo uintptr
var hTitle, hSub, hPhase, hDetail, hTime, hBar, hBar2, hButton, hClose, hLog, hInput, hSend, hStop, hNew, hThink, hCPU, hExport uintptr
var start = time.Now()
var mu sync.Mutex
var setupState = struct {
	phase, detail       string
	step, progress      int
	known, done, failed bool
}{phase: "Preparazione", detail: "Avvio dell'installazione..."}
var setupMeter transferMeter
var installing bool
var setupStarted time.Time
var setupExe string

func setSetup(step, progress int, known bool, phase, detail string) {
	mu.Lock()
	setupState.step = step
	setupState.progress = progress
	setupState.known = known
	setupState.phase = phase
	setupState.detail = detail
	setupMeter = transferMeter{}
	mu.Unlock()
}
func setTransfer(step, progress int, known bool, phase, detail string, meter transferMeter) {
	mu.Lock()
	setupState.step, setupState.progress, setupState.known = step, progress, known
	setupState.phase, setupState.detail = phase, detail
	setupMeter = meter
	mu.Unlock()
}
func finishSetup(e error) {
	mu.Lock()
	defer mu.Unlock()
	setupMeter = transferMeter{}
	setupState.done = e == nil
	setupState.failed = e != nil
	if e != nil {
		setupState.phase = "Installazione non completata"
		setupState.detail = e.Error() + "\r\nRiprova: le parti già scaricate da Ollama non vengono eliminate."
	} else {
		setupState.phase = "Installazione completata"
		setupState.detail = "Local AI Chat is on your desktop."
		setupState.step = 100
		setupState.progress = 100
		setupState.known = true
	}
}
func hidden(name string, args ...string) *exec.Cmd {
	c := exec.Command(name, args...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	return c
}
func ps(script string, vars ...string) (string, error) {
	p := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	c := hidden(p, "-NoProfile", "-NonInteractive", "-Command", "[Console]::OutputEncoding=[Text.Encoding]::UTF8; "+script)
 c.Env=append(os.Environ(),vars...)
 if isolatedStorageRoot()!=""{overrides:=map[string]string{};for _,v:=range vars{key,value,ok:=strings.Cut(v,"=");if ok{overrides[key]=value}};var e error;c.Env,e=portableSubprocessEnv(overrides);if e!=nil{return "",e}}

 var output bytes.Buffer;c.Stdout=&output;c.Stderr=&output
 if e:=c.Start();e!=nil{return "",e};tree,e:=ownProcess(c);if e!=nil{c.Process.Kill();c.Wait();return "",e};e=c.Wait();tree.closeAfterExit();return strings.TrimSpace(output.String()),e
}
func findOllama() string {
	if x, e := exec.LookPath("ollama.exe"); e == nil {
		return x
	}
	for _, x := range []string{filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "Ollama", "ollama.exe"), filepath.Join(os.Getenv("ProgramFiles"), "Ollama", "ollama.exe")} {
		if i, e := os.Stat(x); e == nil && !i.IsDir() {
			return x
		}
	}
	out, _ := ps(`$g='{44E83376-CE68-45EB-8FC1-393500EB558C}_is1'; foreach($r in @('HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\','HKLM:\Software\Microsoft\Windows\CurrentVersion\Uninstall\','HKLM:\Software\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall\')) { $v=Get-ItemProperty -LiteralPath ($r+$g) -ErrorAction SilentlyContinue; if($v.InstallLocation){$p=Join-Path $v.InstallLocation 'ollama.exe';if(Test-Path -LiteralPath $p){[Console]::Write($p);break}} }`)
	if out != "" {
		if i, e := os.Stat(out); e == nil && !i.IsDir() {
			return out
		}
	}
	return ""
}
func ensureOllama(ctx context.Context)error{return startStandardRuntime(ctx)}
func diskFree(path string) uint64 {
	var avail uint64
	p, _ := syscall.UTF16PtrFromString(path)
	r, _, _ := getDisk.Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&avail)), 0, 0)
	if r == 0 {
		return 0
	}
	return avail
}
func downloadInstaller(ctx context.Context, path string) error {
	req, e := http.NewRequestWithContext(ctx, "GET", installerURL, nil)
	if e != nil {
		return e
	}
	client := &http.Client{Timeout: 2 * time.Hour}
	r, e := client.Do(req)
	if e != nil {
		return e
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return fmt.Errorf("Download Ollama: HTTP %d", r.StatusCode)
	}
	f, e := os.Create(path)
	if e != nil {
		return e
	}
	defer f.Close()
	var n int64
	buf := make([]byte, 128*1024)
	last := time.Now()
	meter := transferMeter{}
	meter.sample(last, 0, r.ContentLength)
	for {
		l, err := r.Body.Read(buf)
		if l > 0 {
			if _, e = f.Write(buf[:l]); e != nil {
				return e
			}
			n += int64(l)
		}
		if time.Since(last) >= 500*time.Millisecond || err != nil {
			now := time.Now()
			meter.sample(now, n, r.ContentLength)
			last = now
			detail := bytesText(n) + " scaricati"
			if r.ContentLength > 0 {
				detail = fmt.Sprintf("%s / %s  •  %d%%", bytesText(n), bytesText(r.ContentLength), pct(n, r.ContentLength))
			}
			setTransfer(10+pct(n, r.ContentLength)*19/100, pct(n, r.ContentLength), r.ContentLength > 0, "Download di Ollama", detail, meter)

		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
	}
	if r.ContentLength > 0 && n != r.ContentLength {
		return fmt.Errorf("Download Ollama incompleto")
	}
	return f.Sync()
}
func installOllama(ctx context.Context) error {
	d, e := os.MkdirTemp("", "LocalAI-Ollama-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(d)
	p := filepath.Join(d, "OllamaSetup.exe")
	setSetup(10, 0, false, "Download di Ollama", "Connessione al sito ufficiale...")
	if e = downloadInstaller(ctx, p); e != nil {
		return e
	}
	setSetup(30, 0, false, "Verifica del pacchetto", "Controllo firma digitale di Ollama Inc.")
	out, e := ps(`$ErrorActionPreference='Stop'; $s=Get-AuthenticodeSignature -LiteralPath $env:LOCALAI_PACKAGE; if($s.Status -ne 'Valid' -or $s.SignerCertificate.Subject -notmatch '(^|, )O=Ollama Inc\.(,|$)'){throw ('Firma non valida: '+$s.Status)}; 'OK'`, "LOCALAI_PACKAGE="+p)
	if e != nil || !strings.Contains(out, "OK") {
		return fmt.Errorf("Firma del pacchetto non valida o non verificabile: %s", out)
	}
	setSetup(35, 0, false, "Installazione di Ollama", "Attendi il completamento del programma ufficiale.")
	_ = os.MkdirAll(filepath.Join(os.Getenv("LOCALAPPDATA"), "Ollama"), 0755)
	_ = os.WriteFile(filepath.Join(os.Getenv("LOCALAPPDATA"), "Ollama", "upgraded"), nil, 0600)
	cmd := hidden(p, "/VERYSILENT", "/NORESTART", "/SUPPRESSMSGBOXES")
	if e = cmd.Run(); e != nil {
		return fmt.Errorf("Installazione Ollama: %w", e)
	}
	return nil
}
func copySelf() (string,error){return ensureChatBinary()}
func linkName() string {
	if universal() {
		return "Local AI Chat.lnk"
	}
	return "Local AI.lnk"
}
func shortcut(target string) error {
	out, e := ps(`$ErrorActionPreference='Stop'; $desktop=[Environment]::GetFolderPath('DesktopDirectory'); if(-not $desktop){throw 'Desktop non trovato'}; $shell=New-Object -ComObject WScript.Shell; $link=$shell.CreateShortcut((Join-Path $desktop $env:LOCALAI_LINK)); $link.TargetPath=$env:LOCALAI_TARGET; $link.Arguments='--chat'; $link.WorkingDirectory=[IO.Path]::GetDirectoryName($env:LOCALAI_TARGET); $link.Description=$env:LOCALAI_DESCRIPTION; $link.IconLocation=(Join-Path ([IO.Path]::GetDirectoryName($env:LOCALAI_TARGET)) 'cyber.ico')+',0'; $link.Save(); if($env:LOCALAI_LINK -eq 'Local AI Chat.lnk'){ $legacy=Join-Path $desktop 'Local AI Universal.lnk'; if(Test-Path -LiteralPath $legacy){$old=$shell.CreateShortcut($legacy); if($old.TargetPath -eq $env:LOCALAI_TARGET -and $old.Arguments -eq '--chat'){Remove-Item -LiteralPath $legacy -Force}} }; if(-not (Test-Path (Join-Path $desktop $env:LOCALAI_LINK))){throw 'Collegamento non creato'}; 'OK'`, "LOCALAI_TARGET="+target, "LOCALAI_LINK="+linkName(), "LOCALAI_DESCRIPTION="+translateUI("Local AI - Chat privata"))
	if e != nil || !strings.Contains(out, "OK") {
		return fmt.Errorf("Collegamento desktop: %s", out)
	}
	return nil
}
func setup(ctx context.Context) error {
 if universal(){q,cancel:=context.WithTimeout(ctx,3*time.Second);lock,e:=lockStorage(q,filepath.Join(appDir(),"mutation.lock"));cancel();if e!=nil{return fmt.Errorf("Another operation is running.")};defer lock.Close()}
 if universal()&&backendName()=="llama.cpp"{
  var meter transferMeter
  e:=installLlamaCandidate(ctx,selectedCandidate,selectedConfig,func(v any){
   if m,ok:=v.(map[string]any);ok{phase,_:=m["status"].(string);detail,_:=m["detail"].(string);progress,_:=m["percent"].(int);done,_:=m["completed"].(int64);total,_:=m["total"].(int64);if total>0{meter.sample(time.Now(),done,total);setTransfer(progress,progress,true,phase,detail,meter)}else{setSetup(progress,progress,m["percent"]!=nil,phase,detail)}}
  });if e==nil{setupExe,_=ensureChatBinary()};return e
 }
	if e := os.MkdirAll(appDir(), 0755); e != nil {
		return e
	}
	setSetup(5, 0, false, "Controllo dei componenti", "Cerco Ollama e il modello già presenti.")
	if !ready() && findOllama() == "" {
		free := diskFree(os.Getenv("LOCALAPPDATA"))
		if free > 0 && free < 4_000_000_000 {
			return fmt.Errorf("Spazio insufficiente per Ollama: %s liberi", bytesText(int64(free)))
		}
		if e := installOllama(ctx); e != nil {
			return e
		}
	} else {
		setSetup(35, 100, true, "Ollama già presente", "Installazione di Ollama saltata.")
	}
	setSetup(40, 0, false, "Avvio del motore AI", "Connessione al servizio locale...")
	if e := ensureOllama(ctx); e != nil {
		return e
	}
	if installed(ctx) {
		setSetup(85, 100, true, "Modello già presente", "Download del modello saltato.")
	} else {
		if universal(){setSetup(42,0,false,"Checking model file","Rechecking selected GGUF metadata...");if e:=recheckCandidate(ctx,selectedCandidate);e!=nil{return e}}
		setSetup(45, 0, false, "Download del modello AI", "Contatto Hugging Face tramite Ollama.")
		type record struct{ done, total int64 }
		layers := map[string]record{}
		var meter transferMeter
		var mainDigest string
		var mainTotal int64
		var lastPhase string
		e := pullResilient(ctx, func(p PullEvent) {
			if p.Digest != "" && p.Total > 0 {
				layers[p.Digest] = record{p.Completed, p.Total}
				if p.Total > mainTotal {
					mainDigest = p.Digest
					mainTotal = p.Total
					meter = transferMeter{}
				}
				l := layers[mainDigest]
				if p.Digest == mainDigest {
					meter.sample(time.Now(), l.done, l.total)
				}
				pr := pct(l.done, l.total)
				desc := fmt.Sprintf("File principale: %s / %s  •  %d%%", bytesText(l.done), bytesText(l.total), pr)
				if p.Digest != mainDigest && pr == 100 {
					desc += "\r\nDownload dei componenti del modello in corso."
					setSetup(80, 100, true, "Download del modello AI", desc)
				} else {
					setTransfer(45+pr*35/100, pr, true, "Download del modello AI", desc, meter)
				}

			} else if p.Status != lastPhase {
				lastPhase = p.Status
				switch {
				case strings.HasPrefix(p.Status,"Connection interrupted."):
					setSetup(45,0,false,"Download del modello AI",p.Status)
				case strings.Contains(p.Status, "verifying"):
					setSetup(82, 100, true, "Verifica del modello", "Ollama verifica i dati scaricati.")
				case strings.Contains(p.Status, "writing"):
					setSetup(84, 100, true, "Salvataggio del modello", "Ollama sta completando il manifest.")
				case p.Status == "success":
					setSetup(85, 100, true, "Modello scaricato", "Download completato.")
				default:
					if mainTotal == 0 {
						setSetup(45, 0, false, "Preparazione del download", p.Status)
					}
				}
			}
		})
		if e != nil {
			return fmt.Errorf("Download del modello: %w", e)
		}
		if !installed(ctx) {
			return fmt.Errorf("Il modello non risulta disponibile dopo il download.")
		}
	}
	setSetup(90, 100, true, "Configurazione dell'app", "Salvataggio dei parametri ottimizzati.")
	cfg := defaults()
	if universal() {
		cfg = selectedConfig
	}
	cfg = inspectInstalled(ctx,cfg)
	if e := saveConfig(cfg); e != nil {
		return e
	}
	target, e := copySelf()
	if e != nil {
		return e
	}
	setupExe = target
	if e := os.WriteFile(filepath.Join(appDir(), "cyber.ico"), cyberIcon, 0600); e != nil {
		return e
	}
	setSetup(96, 100, true, "Creazione del collegamento", "Aggiungo Local AI al desktop.")
	return shortcut(target)
}
func beginSetup() {
	mu.Lock()
	if installing {
		mu.Unlock()
		return
	}
	installing = true
	setupState.done = false
	setupState.failed = false
	setupState.phase = "Preparazione"
	setupState.detail = "Controllo dei componenti..."
	setupState.step = 0
	setupState.progress = 0
	setupMeter = transferMeter{}
	setupState.known = false
	setupStarted = time.Now()
	mu.Unlock()
	go func() { e := setup(context.Background()); finishSetup(e); mu.Lock(); installing = false; mu.Unlock() }()
}

var chatConfig Config
var chatHistory []Message
var chatState = struct {
	transcript, status string
	busy, ready        bool
	started            time.Time
	cancel             context.CancelFunc
}{status: "Connessione a Ollama..."}
var lastTranscript, lastStatus string
var cachedText = map[uintptr]string{}
var cachedProgress = map[uintptr]int{}

func changedText(h uintptr, s string) {
	if prev, ok := cachedText[h]; !ok || prev != s {
		text(h, s)
		cachedText[h] = s
	}
}
func changedProgress(h uintptr, v int) {
	if prev, ok := cachedProgress[h]; !ok || prev != v {
		send.Call(h, 0x402, uintptr(v), 0)
		cachedProgress[h] = v
	}
}

func chatReady() {
	mu.Lock()
	chatState.busy = true
	chatState.status = "Avvio del servizio locale..."
	mu.Unlock()
	go func() {
		e := ensureOllama(context.Background())
		if e == nil && !installed(context.Background()) {
			e = fmt.Errorf("Modello non trovato. Riapri LocalAI_Setup.exe per completare l'installazione.")
		}
		mu.Lock()
		defer mu.Unlock()
		chatState.busy = false
		chatState.ready = e == nil
		if e != nil {
			chatState.status = e.Error()
		} else {
			chatState.status = "Pronto • le conversazioni restano sul computer"
			if universal() { chatState.transcript = translateUI("Local AI is ready. Type /help for commands.")+"\r\n\r\n" }
		}
	}()
}
func checked(h uintptr) bool { r, _, _ := send.Call(h, 0xF0, 0, 0); return r == 1 }
func chatSend() {
	prompt := strings.TrimSpace(read(hInput))
	if prompt == "" {
		return
	}
	mu.Lock()
	if chatState.busy || !chatState.ready {
		mu.Unlock()
		return
	}
	if strings.HasPrefix(prompt, "/") {
		switch strings.ToLower(prompt) {
		case "/help": chatState.transcript += crlf(translateUI(chatHelp))+"\r\n"
		case "/settings": chatState.transcript += crlf(translateUI(profileText(chatConfig)))+"\r\n"
		case "/new": chatHistory=nil;chatState.transcript=""
		case "/save":
			if path,e:=saveTranscript(chatState.transcript);e!=nil{chatState.transcript+=translateUI("Export failed: ")+e.Error()+"\r\n"}else{chatState.transcript+=translateUI("Saved chat: ")+path+"\r\n"}
		case "/stop": chatState.transcript += translateUI("No generation in progress. Use Stop while generating.")+"\r\n"
		default: goto sendPrompt
		}
		mu.Unlock();text(hInput,"");return
	}
	sendPrompt:
	c := chatConfig
	c.Think = checked(hThink)
	if checked(hCPU) {
		z := 0
		c.Options.NumGPU = &z
	} else {
		c.Options.NumGPU = nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	chatState.cancel = cancel
	chatState.busy = true
	chatState.started = time.Now()
	chatState.status = "Caricamento del modello..."
	role := "Tu"
	if universal() {
		role = translateUI("You")
	}
	chatState.transcript += role + "\r\n" + crlf(prompt) + "\r\n\r\nLocal AI\r\n"
	m := append(append([]Message{}, chatHistory...), Message{Role: "user", Content: prompt})
	mu.Unlock()
	text(hInput, "")
	go func() {
		var answer, thinking strings.Builder
		var speed float64
		wasThinking := false
		beganAnswer := false
		e := chat(ctx, c, m, func(v ChatEvent) {
			mu.Lock()
			defer mu.Unlock()
			if v.Message.Thinking != "" {
				thinking.WriteString(v.Message.Thinking)
				if !wasThinking {
					chatState.transcript += translateUI("[Ragionamento]\r\n")
					wasThinking = true
				}
				chatState.transcript += crlf(v.Message.Thinking)
				chatState.status = "Ragionamento in corso..."
			}
			if v.Message.Content != "" {
				if wasThinking && !beganAnswer {
					chatState.transcript += translateUI("\r\n\r\n[Risposta]\r\n")
				}
				beganAnswer = true
				answer.WriteString(v.Message.Content)
				chatState.transcript += crlf(v.Message.Content)
				chatState.status = "Generazione in corso..."
			}
			if v.EvalDuration > 0 {
				speed = float64(v.EvalCount) / (float64(v.EvalDuration) / 1e9)
			}
		})
		mu.Lock()
		defer mu.Unlock()
		if e != nil {
			if ctx.Err() != nil {
				chatState.transcript += translateUI("\r\n[Interrotto]")
				chatState.status = "Risposta interrotta"
			} else {
				chatState.transcript += translateUI("\r\n[Errore: " + crlf(e.Error()) + "]")
				chatState.status = "Errore nella risposta. Puoi riprovare."
			}
		} else if answer.Len() == 0 {
			chatState.transcript += translateUI("\r\n[Nessuna risposta testuale. Disattiva il ragionamento e riprova.]")
			chatState.status = "Pronto"
		} else {
			chatHistory = append(m, Message{Role: "assistant", Content: answer.String()})
			if len(chatHistory)>100{chatHistory=append([]Message(nil),chatHistory[len(chatHistory)-100:]...)}
			chatState.status = "Pronto"
			if speed > 0 {
				chatState.status += fmt.Sprintf(" • %.1f token/s", speed)
			}
		}
		chatState.transcript += "\r\n\r\n"
		chatState.busy = false
		chatState.cancel = nil
		cancel()
	}()
}
func crlf(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\n", "\r\n")
}
func layout() {
	if wizardMode {
		wizardLayout()
		return
	}
	if hTitle == 0 {
		return
	}
	var r rect
	clientRect.Call(window, uintptr(unsafe.Pointer(&r)))
	w, h := int(r.R), int(r.B)
	if modeChat {
		pos(hLogo, 20, 14, 32, 32)
		pos(hTitle, 62, 14, w-390, 33)
		pos(hLang,w-310,14,115,230)
		pos(hUpdate,w-185,14,165,33)
		pos(hSub, 20, 52, w-40, 24)
		pos(hNew, 20, 82, 120, 31)
		pos(hThink, 153, 85, 155, 25)
		pos(hCPU, 318, 85, 115, 25)
		pos(hLog, 20, 126, w-40, h-265)
		pos(hInput, 20, h-126, w-166, 79)
		pos(hSend, w-134, h-126, 114, 36)
		pos(hStop, w-134, h-83, 114, 36)
		pos(hDetail, 20, h-36, w-40, 26)
	} else {
		pos(hLogo, 25, 22, 32, 32)
		pos(hTitle, 67, 22, w-92, 36)
		pos(hSub, 25, 65, w-50, 48)
		pos(hPhase, 25, 124, w-50, 32)
		pos(hDetail, 25, 165, w-50, 68)
		pos(hBar, 25, 240, w-50, 23)
		pos(hTime, 25, 272, w-50, 27)
		pos(hBar2, 25, 327, w-50, 10)
		pos(hSub2, 25, 304, w-50, 22)
		pos(hButton, w-190, h-62, 165, 36)
		pos(hClose, 25, h-62, 105, 36)
	}
}
func tick() {
	if wizardMode {
		wizardTick()
		return
	}
	if modeChat {
		mu.Lock()
		s := chatState
		mu.Unlock()
		if s.transcript != lastTranscript {
			text(hLog, s.transcript)
			send.Call(hLog, 0xB1, ^uintptr(0), ^uintptr(0))
			send.Call(hLog, 0xB7, 0, 0)
			lastTranscript = s.transcript
		}
		st := s.status
		if s.busy && !s.started.IsZero() {
			st += " • " + elapsed(time.Since(s.started))
		}
		if st != lastStatus {
			text(hDetail, st)
			lastStatus = st
		}
		active(hSend, s.ready && !s.busy)
		active(hStop, s.busy && s.cancel != nil)
		active(hNew, !s.busy)
		active(hThink, !s.busy && supportsThinking(chatConfig))
		active(hCPU, !s.busy)
	} else {
		mu.Lock()
		s := setupState
		meter := setupMeter
		running := installing
		st := setupStarted
		mu.Unlock()
		changedText(hPhase, s.phase)
		detail := s.detail
		if m := meter.status(time.Now()); m != "" {
			detail += "\r\n" + m
		}
		changedText(hDetail, detail)
		progress := s.progress
		if !s.known {
			progress = 0
		}
		changedProgress(hBar, progress)
		changedProgress(hBar2, s.step)
		t := "Tempo trascorso: " + elapsed(time.Since(st))
		if running {
			t += "  •  In corso"
		}
		if !s.known && running {
			t += "  •  Verifica / preparazione"
		}
		changedText(hTime, t)
		if s.done {
			changedText(hButton, "Apri Local AI")
			active(hButton, true)
			changedText(hClose, "Chiudi")
		} else if s.failed {
			changedText(hButton, "Riprova")
			active(hButton, true)
			changedText(hClose, "Chiudi")
		} else {
			active(hButton, false)
			changedText(hClose, "Esci")
		}
	}
}
var moveNativeMemory = syscall.NewLazyDLL("kernel32.dll").NewProc("RtlMoveMemory")
func wndProc(h uintptr, msg uint32, w, l uintptr) uintptr {
	switch msg {
	case wmSize:
		layout()
		return 0
	case 0x24: // WM_GETMINMAXINFO
		if l != 0 {
			var p [10]int32
			moveNativeMemory.Call(uintptr(unsafe.Pointer(&p[0])), l, unsafe.Sizeof(p))
			if wizardMode {
				p[6] = 820
				p[7] = 720
			} else if modeChat {
				p[6] = 630
				p[7] = 490
			} else {
				p[6] = 620
				p[7] = 475
			}
			moveNativeMemory.Call(l, uintptr(unsafe.Pointer(&p[0])), unsafe.Sizeof(p))
		}
		return 0
	case wmTimer:
		tick()
		if universal(){nativeUpdateTick()}
		return 0
	case wmCommand:
		if universal()&&preferenceCommand(w){return 0}
		if nativeInstallingUpdate(){return 0}
		if wizardMode {
			wizardCommand(w)
			return 0
		}
		if w>>16 != 0 {
			return 0
		}
		switch w & 0xffff {
		case 100:
			if !modeChat {
				mu.Lock()
				done := setupState.done
				failed := setupState.failed
				mu.Unlock()
				if done {
					c := hidden(setupExe, "--chat")
					if e := c.Start(); e != nil {
						dialog(localizedError(e.Error())+"\r\n\r\n"+translateUI("Technical details")+":\r\n"+e.Error(), 0x10)
					} else {
						destroy.Call(h)
					}
				} else if failed {
					beginSetup()
				}
			}
		case 101:
			send.Call(h, wmClose, 0, 0)
		case 200:
			chatSend()
		case 201:
			mu.Lock()
			if chatState.cancel != nil {
				chatState.cancel()
			}
			mu.Unlock()
		case 202:
			mu.Lock()
			if !chatState.busy {
				chatHistory = nil
				chatState.transcript = ""
			}
			mu.Unlock()
			focus.Call(hInput)
		}
		return 0
	case wmClose:
        if wizardMode {
            destroy.Call(h)
			return 0
		}
		if !modeChat {
			mu.Lock()
			b := installing
			mu.Unlock()
			if b && dialog("L'installazione è ancora in corso. Vuoi uscire? Puoi riaprire l'installer per riprovare. Se Ollama sta installando, potrebbe continuare in una finestra separata.", 0x34) != 6 {
				return 0
			}
		} else {
			mu.Lock()
			if chatState.cancel != nil {
				chatState.cancel()
			}
			mu.Unlock()
		}
		destroy.Call(h)
		return 0
	case wmDestroy:
		postquit.Call(0)
		return 0
	}
	r, _, _ := def.Call(h, uintptr(msg), w, l)
	return r
}
func main() {
 if handleLayoutMigration(){return};if handlePortableShell(){return}
 if handleRuntimeGuardian(){return};if handlePortableModelInstall(){return}
 detectBootstrap();if e:=initPortable();e!=nil{if portableConsentCancelled(e){return};dialog(localizedError(e.Error())+"\r\n\r\n"+translateUI("Technical details")+":\r\n"+e.Error(),0x10);return}
	if handlePortableUpdate(){return};if contains(os.Args,"--portable-runtime"){runPortableBroker();return};if handleUpdateHelper(){return}
 defer stopPortableRuntime();defer stopLlama()
 if handleStandardAutomaticUpdate(){return}
 if handleAutomaticPortableRestart(){return}
 if e:=initializeBackendUnlessTrial();e!=nil{dialog(localizedError(e.Error())+"\r\n\r\n"+translateUI("Technical details")+":\r\n"+e.Error(),0x10);return}
	loadLanguage()
	if universal()&&(isPortable()||standardTrialHash()!=""||chatLaunchMode()||contains(os.Args,"--web-advisor")){webMain(chatLaunchMode());return}
	if universal(){cleanup,ok:=nativeAnalyzerInstance();if !ok{return};defer cleanup()}
	runtime.LockOSThread()
	modeChat = len(os.Args) > 1 && os.Args[1] == "--chat"
	wizardMode = universal() && !modeChat
	instance, _, _ = getModule.Call(0)
	fontSize:=-18;if languageID()!="en"{fontSize=-16}
	normalFont = makeFont(fontSize, 400)
	titleFont = makeFont(-26, 700)
	ic := struct{ Size, ICC uint32 }{8, 0x20}
	initCC.Call(uintptr(unsafe.Pointer(&ic)))
	cls, _ := syscall.UTF16PtrFromString("LocalAIWindowsClass")
	cur, _, _ := cursor.Call(0, 32512)
	logo := makeLogo()
	wc := wndclass{Icon: logo, IconSmall: logo, Size: uint32(unsafe.Sizeof(wndclass{})), Proc: syscall.NewCallback(wndProc), Instance: instance, Cursor: cur, Background: 16, Class: cls}
	a, _, _ := register.Call(uintptr(unsafe.Pointer(&wc)))
	if a == 0 {
		dialog("Impossibile inizializzare la finestra.", 0x10)
		return
	}
	title := "Local AI | Installazione guidata"
	width, height := 690, 475
	if wizardMode {
		title = "Local AI Analyzer | Standard Edition"
		width, height = 960, 760
	} else if modeChat {
		title = "Local AI | Chat privata"
		width, height = 920, 720
	}
	window, _, _ = create.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(u16(translateUI(title)))), 0x00CF0000, 0x80000000, 0x80000000, uintptr(width), uintptr(height), 0, 0, instance, 0)
	if window == 0 {
		dialog("Impossibile creare la finestra.", 0x10)
		return
	}
	if wizardMode {
		initWizard(logo)
	} else {
		hLogo = child("STATIC", "", 3, 0, 0)
		send.Call(hLogo, 0x170, logo, 0)
		hTitle = child("STATIC", "LOCAL AI", 0, 0, 0)
		send.Call(hTitle, wmSetFont, titleFont, 1)
		if modeChat {
			var cfgErr error
			chatConfig,cfgErr = readSavedConfig()
			if cfgErr==nil{modelName=chatConfig.Model}
			hSub = child("STATIC", chatConfig.Model+" • Modalità locale", 0, 0, 0)
			createPreferences(false)
			hNew = child("BUTTON", "Nuova chat", wsTab, 0, 202)
			hThink = child("BUTTON", "Ragionamento", wsTab|3, 0, 203)
			hCPU = child("BUTTON", "Solo CPU", wsTab|3, 0, 204)
			if chatConfig.Think {
				send.Call(hThink, 0xF1, 1, 0)
			}
			if chatConfig.Options.NumGPU != nil && *chatConfig.Options.NumGPU == 0 {
				send.Call(hCPU, 0xF1, 1, 0)
			}
			hLog = child("EDIT", "", wsVScroll|0x4|0x40|0x800|wsTab, 0x200, 0)
			send.Call(hLog, 0xC5, 0x7ffffffe, 0)
			hInput = child("EDIT", "", wsVScroll|0x4|0x40|0x1000|wsTab, 0x200, 0)
			send.Call(hInput, 0xC5, 100000, 0)
			hSend = child("BUTTON", "Invia", wsTab, 0, 200)
			hStop = child("BUTTON", "Interrompi", wsTab, 0, 201)
			hDetail = child("STATIC", "Connessione...", 0, 0, 0)
			active(hSend, false)
			active(hStop, false)
			if cfgErr==nil{chatReady()}else{chatState.status="No valid saved configuration. Run the model installer again."}
		} else {
			initSetupControls()
			beginSetup()
		}
	}
	layout()
	show.Call(window, 5)
	// Historical updater/language relays set STARTF_USESHOWWINDOW to hidden.
	// Their first ShowWindow overrides SW_SHOW. These explicit UI relaunches
	// need a subsequent call so upgrading the original helper stays visible.
	if contains(os.Args, "--skip-update") || contains(os.Args, "--update-restored") {
		show.Call(window, 5)
	}
	update.Call(window)
	timer.Call(window, 1, 350, 0)
	stopUpdates:=startAutomaticUpdateWorker(appDir());defer stopUpdates()
	var m winmsg
	for {
		r, _, _ := getmsg.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		translate.Call(uintptr(unsafe.Pointer(&m)))
		dispatch.Call(uintptr(unsafe.Pointer(&m)))
	}
}
func setupSubtitle() string {
	if universal() {
		return "Automatic setup for Windows 10/11 x64.\r\n" + modelName
	}
	return "Installazione automatica per Windows 10/11 a 64 bit.\r\nQwen 9B • 32 GB RAM • Connessione Internet necessaria al primo avvio."
}
func initSetupControls() {
	hSub = child("STATIC", setupSubtitle(), 0, 0, 0)
	hPhase = child("STATIC", "Preparazione", 0, 0, 0)
	send.Call(hPhase, wmSetFont, titleFont, 1)
	hDetail = child("STATIC", "", 0, 0, 0)
	hBar = child("msctls_progress32", "", 1, 0, 0)
	hTime = child("STATIC", "", 0, 0, 0)
	hBar2 = child("msctls_progress32", "", 1, 0, 0)
	hSub2 = child("STATIC", "Avanzamento delle fasi di installazione", 0, 0, 0)
	hButton = child("BUTTON", "Apri Local AI", wsTab, 0, 100)
	hClose = child("BUTTON", "Esci", wsTab, 0, 101)
	active(hButton, false)
}
