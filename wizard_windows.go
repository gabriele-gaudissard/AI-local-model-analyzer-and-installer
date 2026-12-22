package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"
	"unsafe"
)

var labels, fields []uintptr
var wType,wOpenChat,wSearch,wPortable,wPortableHint,wPortableRisks uintptr
var wLogo, wTitle, wIntro, wDetect, wAnalyze, wInstall, wResult, wStatus, wUse, wPriority, wIntegrated, wChoice, wInstallSelected uintptr
var wizardControls []uintptr
var candidates []Candidate
var work struct {
	busy     bool
	status   string
	hardware *Hardware
	results  []Candidate
	checked  int
	complete bool
	epoch    int
	started  time.Time
}
var workEpoch int
var lastWorkEpoch int
var currentPriority, currentUse string
var currentHardware Hardware

func add(cls, caption string, style, ex, id uintptr) uintptr {
	h := child(cls, caption, style, ex, id)
	wizardControls = append(wizardControls, h)
	return h
}
func combo(items []string, id uintptr) uintptr {
	h := add("COMBOBOX", "", wsTab|wsVScroll|3, 0, id)
	for _, v := range items {
		send.Call(h, 0x143, 0, uintptr(unsafe.Pointer(u16(translateUI(v)))))
	}
	send.Call(h, 0x14e, 0, 0)
	return h
}
func initWizard(logo uintptr) {
	wLogo = add("STATIC", "", 3, 0, 0)
	send.Call(wLogo, 0x170, logo, 0)
	wTitle = add("STATIC", "LOCAL AI ANALYZER", 0, 0, 0)
	send.Call(wTitle, wmSetFont, titleFont, 1)
	createPreferences(true)
	wIntro = add("STATIC", "Choose your hardware and priorities. Analyze first, then optionally install a local model. No account required.", 0, 0, 0)
	for i, v := range []string{"Processor (CPU)", "Graphics card (GPU)", "System RAM (GiB)", "Dedicated VRAM (GiB)", "Logical CPU cores", "Free model disk (GiB)"} {
		labels = append(labels, add("STATIC", v, 0, 0, 0))
		initial := ""
		if i == 3 {
			initial = "0"
		}
		if i == 4 {
			initial = "8"
		}
		fields = append(fields, add("EDIT", initial, wsTab|0x80, 0x200, uintptr(310+i)))
	}
	notice:=portableNoticeFor(languageID());wPortable = add("BUTTON", translateUI("Portable Mode (USB flash drive / External SSD)")+" · "+notice.Label, wsTab|3, 0, 307)
 wPortableHint=add("STATIC",notice.Hint,0,0,0);wPortableRisks=add("BUTTON",notice.Risks,wsTab,0,308)
	wIntegrated = add("BUTTON", "Integrated GPU / CPU only (no dedicated VRAM)", wsTab|3, 0, 321)
	send.Call(wIntegrated, 0xf1, 1, 0)
	labels = append(labels, add("STATIC", "Primary use", 0, 0, 0), add("STATIC", "Priority", 0, 0, 0))
	wUse = combo([]string{"Daily use", "Coding", "Research / reasoning", "Creative writing"}, 322)
	wPriority = combo([]string{"Balanced", "Speed", "Capability"}, 323)
	labels = append(labels, add("STATIC", "Model type", 0, 0, 0))
	wType = combo([]string{"Standard", "Uncensored"}, 324)
	wDetect = add("BUTTON", "Auto-detect hardware", wsTab, 0, 300)
	wAnalyze = add("BUTTON", "Analyze only", wsTab, 0, 301)
	wInstall = add("BUTTON", "Analyze & install", wsTab, 0, 302)
	wOpenChat = add("BUTTON", "Open Local AI Chat", wsTab, 0, 305)
	wSearch = add("BUTTON", "Search catalog", wsTab, 0, 306)
	wInstallSelected = add("BUTTON", "Install selected", wsTab, 0, 304)
	active(wInstallSelected, false)
	wChoice = add("COMBOBOX", "", wsTab|wsVScroll|3, 0, 303)
	active(wChoice, false)
	wResult = add("EDIT", "No analysis yet. Hardware is processed locally. Analysis checks public model file metadata on Hugging Face; it does not install or download model weights.", wsVScroll|0x4|0x40|0x800, 0x200, 0)
	wStatus = add("STATIC", "Ready. Enter details or select Auto-detect hardware.", 0, 0, 0)
}
func wizardLayout() {
	if wTitle == 0 {
		return
	}
	var r rect
	clientRect.Call(window, uintptr(unsafe.Pointer(&r)))
	w, h := int(r.R), int(r.B)
	pos(wLogo, 20, 16, 32, 32)
	pos(wTitle, 62, 15, w-390, 34)
	pos(hLang,w-310,15,115,230)
	pos(hUpdate,w-185,15,165,34)
	pos(wIntro, 20, 56, w-40, 43)
	half := (w - 60) / 2
	for i := 0; i < 6; i++ {
		x := 20 + (i%2)*(half+20)
		y := 103 + (i/2)*58
		pos(labels[i], x, y, half, 23)
		pos(fields[i], x, y+24, half, 28)
	}
	pos(wIntegrated,20,279,w-40,24)
 pos(wPortable,20,306,w-40,24)
 pos(wPortableHint,20,333,w-235,44)
 pos(wPortableRisks,w-205,336,185,36)
	third := (w-80)/3
	for i, ctl := range []uintptr{wUse, wPriority, wType} {
		x := 20+i*(third+20)
		pos(labels[6+i], x, 384, third, 23)
		pos(ctl, x, 408, third, 180)
	}
	pos(wDetect, 20, 451, 225, 36)
	pos(wAnalyze, 255, 451, 165, 36)
	pos(wInstall, 430, 451, 205, 36)
	pos(wOpenChat, 645, 451, w-665, 36)
	pos(wChoice, 20, 499, w-220, 240)
	pos(wInstallSelected, w-190, 498, 170, 30)
	pos(wResult, 20, 539, w-40, h-593)
	pos(wStatus, 20, h-44, w-230, 42)
	pos(wSearch,w-200,h-44,180,34)
}
func inputNum(i int) (float64, error) {
	s := strings.TrimSpace(read(fields[i]))
	if s == "" {
		return 0, fmt.Errorf("Please enter %s.", []string{"CPU", "GPU", "RAM", "VRAM", "cores", "free disk"}[i])
	}
	v, e := strconv.ParseFloat(strings.ReplaceAll(s, ",", "."), 64)
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("Invalid number")
	}
	return v, e
}
func readHardware() (Hardware, error) {
	ram, e := inputNum(2)
	if e != nil || ram < 2 || ram > 4096 {
		return Hardware{}, fmt.Errorf("Enter RAM in GiB (2–4096).")
	}
	v, e := inputNum(3)
	if e != nil || v < 0 || v > 1024 {
		return Hardware{}, fmt.Errorf("Enter dedicated VRAM in GiB (0–1024).")
	}
	cores, e := inputNum(4)
	if e != nil || cores < 1 || cores > 1024 {
		return Hardware{}, fmt.Errorf("Enter a valid logical core count.")
	}
	disk, e := inputNum(5)
	if e != nil || disk <= 0 || disk > 100000 {
		return Hardware{}, fmt.Errorf("Enter free model disk space in GiB.")
	}
	if checked(wIntegrated) && v > 0 {
		return Hardware{}, fmt.Errorf("Dedicated VRAM is nonzero. Uncheck integrated GPU / CPU only, or set VRAM to zero.")
	}
	return Hardware{CPU: read(fields[0]), GPU: read(fields[1]), RAM: ram, VRAM: v, Disk: disk, Cores: int(cores), Integrated: checked(wIntegrated)}, nil
}
func choiceText(h uintptr) string {
	n, _, _ := send.Call(h, 0x147, 0, 0)
	if int32(n) < 0 {return ""}
	var values []string
	switch h{case wUse:values=[]string{"Daily use","Coding","Research / reasoning","Creative writing"};case wPriority:values=[]string{"Balanced","Speed","Capability"};case wType:values=[]string{"Standard","Uncensored"}}
	if values!=nil{if n<uintptr(len(values)){return values[n]};return ""}
	l, _, _ := send.Call(h, 0x149, n, 0)
	if int32(l) < 0 {
		return ""
	}
	b := make([]uint16, l+1)
	send.Call(h, 0x148, n, uintptr(unsafe.Pointer(&b[0])))
	return strings.TrimRight(string(runesFrom16(b)), "\x00")
}
func runesFrom16(b []uint16) []rune {
	var r []rune
	for _, x := range b {
		if x == 0 {
			break
		}
		r = append(r, rune(x))
	}
	return r
}
func detectHardware() (Hardware, error) {
	// WMI CPU and memory, NVIDIA CLI for true VRAM; DXDiag DedicatedMemory for other GPUs. Avoid WMI's 32-bit AdapterRAM limit.
	script := `$ErrorActionPreference='Stop'; $c=Get-CimInstance Win32_Processor; $o=Get-CimInstance Win32_OperatingSystem; $cs=Get-CimInstance Win32_ComputerSystem; $g=@(Get-CimInstance Win32_VideoController); $names=($g.Name -join ' / '); $v=0; $gpu=''; $n=Get-Command nvidia-smi.exe -ErrorAction SilentlyContinue; if($n){$lines=& $n.Source --query-gpu=name,memory.total --format=csv,noheader,nounits 2>$null; foreach($line in $lines){if($line -match '^(.+),\s*(\d+)\s*$'){ $m=[double]$Matches[2]/1024; if($m -gt $v){$v=$m;$gpu=$Matches[1]}}}}; if($v -eq 0){$p=Join-Path $env:TEMP ('localai-dx-'+[guid]::NewGuid()+'.xml'); try{$proc=Start-Process -FilePath (Join-Path $env:SystemRoot 'System32\dxdiag.exe') -ArgumentList @('/whql:off','/x',('"'+$p+'"')) -PassThru -WindowStyle Hidden; if($proc.WaitForExit(35000) -and (Test-Path $p)){[xml]$x=Get-Content -LiteralPath $p -Raw;foreach($d in @($x.DxDiag.DisplayDevices.DisplayDevice)){ $name=[string]$d.CardName; if($name -match 'Intel.*(UHD|Iris|Graphics)' -and $name -notmatch 'Arc.*(A[0-9]|B[0-9])'){continue}; if($name -match 'Radeon.*(Graphics|[6789][0-9]0M)' -and $name -notmatch '\bRX\b'){continue}; if(([string]$d.DedicatedMemory) -match '(\d+)\s*MB'){ $m=[double]$Matches[1]/1024;if($m -gt $v -and $m -ge 1){$v=$m;$gpu=$name}}}}else{if(-not $proc.HasExited){$proc.Kill()}}}catch{}finally{Remove-Item -LiteralPath $p -Force -ErrorAction SilentlyContinue}};if(-not $gpu){$gpu=$names};$root=[IO.Path]::GetPathRoot($env:LOCALAPPDATA);if($env:OLLAMA_MODELS){$root=[IO.Path]::GetPathRoot($env:OLLAMA_MODELS)};$disk=0;try{$disk=(New-Object IO.DriveInfo($root)).AvailableFreeSpace/1GB}catch{};[pscustomobject]@{CPU=($c.Name -join ' / ');GPU=$gpu;RAM=[math]::Round($cs.TotalPhysicalMemory/1GB,2);VRAM=[math]::Round($v,2);Disk=[math]::Round($disk,2);Cores=($c|Measure-Object -Property NumberOfLogicalProcessors -Sum).Sum;Integrated=($v -eq 0);Available=[math]::Round($o.FreePhysicalMemory/1MB,2)}|ConvertTo-Json -Compress`
	out, e := ps(script)
	if e != nil {
		return Hardware{}, fmt.Errorf("Hardware detection failed: %s", out)
	}
	var h Hardware
	if e = json.Unmarshal([]byte(out), &h); e != nil {
		return h, e
	}
	return h, nil
}

var detectedAvailable float64
var detectedRAM float64
var autoInstall bool

func startWizardWork(detect, install bool) {
 if install&&backendName()=="llama.cpp"{exe,e:=os.Executable();if e==nil{c:=hidden(exe,"--web-advisor");e=c.Start();if e==nil{_ = c.Process.Release()}};if e!=nil{dialog(localizedError(e.Error())+"\r\n\r\n"+translateUI("Technical details")+":\r\n"+e.Error(),0x30)};return}
	mu.Lock()
	if work.busy {
		mu.Unlock()
		return
	}
	mu.Unlock()
	var h Hardware
	var e error
	use, priority, kind := "", "", "Standard"
	if !detect {
		h, e = readHardware()
		if e != nil {
			dialog(localizedError(e.Error())+"\r\n\r\n"+translateUI("Technical details")+":\r\n"+e.Error(), 0x30)
			return
		}
		if h.RAM == detectedRAM {
			h.Available = detectedAvailable
		}
		use = choiceText(wUse)
		priority = choiceText(wPriority)
		kind = choiceText(wType)
		currentPriority, currentUse, currentHardware = priority, use, h
		autoInstall = install
	}
	workEpoch++
	ep := workEpoch
	mu.Lock()
	work.busy = true
	work.complete = false
	work.hardware = nil
	work.results = nil
	work.epoch = ep
	work.status = "Working..."
	work.started = time.Now()
	mu.Unlock()
	go func() {
		if detect {
			v, e := detectHardware()
			mu.Lock()
			if e != nil {
				work.status = e.Error()
			} else {
				work.hardware = &v
				work.status = "Detected. Review dedicated VRAM and disk values, then analyze."
			}
			work.busy = false
			work.complete = true
			mu.Unlock()
			return
		}
		v, n, total := verifiedRankType(h, use, priority, kind, func(i, n int) {
			mu.Lock()
			if n==0{work.status="Discovering additional public GGUF models..."}else{work.status = fmt.Sprintf("Checking Hugging Face catalog: %d / %d repositories", i, n)}
			mu.Unlock()
		})
		status := fmt.Sprintf("Verified %d/%d repositories; %d fitting file variants. Estimates, not benchmarks.", n, total, len(v))
		if len(v) == 0 {
			v = rankType(h, use, priority, kind)
			status = "No compatible live-verified files found. Offline estimates only; automatic installation disabled."
		}
		mu.Lock()
		work.results = v
		work.checked = n
		work.status = status
		work.busy = false
		work.complete = true
		mu.Unlock()
	}()
}
func displayCandidate(i int) {
	if i < 0 || i >= len(candidates) {
		return
	}
	c := candidates[i]
	status := "Estimated only (not verified online)"
	if c.Verified {
		status = "File size checked against Hugging Face metadata"
	}
	active(wInstallSelected, c.Verified)
	text(wResult, resultText(c)+"\r\n"+profileText(personalizedConfig(c,currentUse,currentPriority,currentHardware))+"\r\n"+status+"\r\nRanking is a heuristic; actual performance and model behavior vary.\r\nModel source: https://huggingface.co/"+c.Model.Repo)
}
func wizardTick() {
	mu.Lock()
	v := work
	mu.Unlock()
	if v.status != "" {
		st := v.status
		if v.busy {
			st += " • Elapsed: " + elapsed(time.Since(v.started))
		}
		changedText(wStatus, st)
	}
	active(wDetect, !v.busy)
	active(wAnalyze, !v.busy)
	active(wInstall, !v.busy)
	if v.busy {
		active(wChoice, false)
		active(wInstallSelected, false)
		for _, h := range fields {
			active(h, false)
		}
		active(wUse, false)
		active(wPriority, false)
		active(wType, false)
		active(wIntegrated, false)
		return
	}
	for _, h := range fields {
		active(h, true)
	}
	active(wUse, true)
	active(wPriority, true)
	active(wType, true)
	active(wIntegrated, true)
	if !v.complete || v.epoch == lastWorkEpoch {
		return
	}
	lastWorkEpoch = v.epoch
	if v.hardware != nil {
		h := *v.hardware
		for i, s := range []string{h.CPU, h.GPU, fmt.Sprintf("%.2f", h.RAM), fmt.Sprintf("%.2f", h.VRAM), strconv.Itoa(h.Cores), fmt.Sprintf("%.2f", h.Disk)} {
			text(fields[i], s)
		}
		detectedAvailable = h.Available
		detectedRAM = h.RAM
		val := uintptr(0)
		if h.Integrated {
			val = 1
		}
		send.Call(wIntegrated, 0xf1, val, 0)
		candidates = nil
		send.Call(wChoice, 0x14b, 0, 0)
		text(wResult, "Review hardware. If dedicated VRAM was not detected, enter it manually. Integrated graphics use system RAM.")
		return
	}
	candidates = v.results
	send.Call(wChoice, 0x14b, 0, 0)
	if len(candidates) == 0 {
		text(wResult, "No model fits the selected hardware and disk budget.")
		return
	}
	for i, c := range candidates {
		s := fmt.Sprintf("%d. %s — %s (%.1f GB)", i+1, c.Model.Name, c.Quant.Name, c.Size)
		send.Call(wChoice, 0x143, 0, uintptr(unsafe.Pointer(u16(s))))
	}
	send.Call(wChoice, 0x14e, 0, 0)
	active(wChoice, true)
	displayCandidate(0)
	if autoInstall && candidates[0].Verified {
		if dialog("Recommended model:\r\n"+resultText(candidates[0])+"\r\n\r\nInstall Ollama if missing and download this model?", 0x24) == 6 {
			installCandidate(0)
		}
	}
}
var selectedCandidate Candidate
func installCandidate(i int) {
 if backendName()=="llama.cpp"{startWizardWork(false,true);return}
	if i < 0 || i >= len(candidates) || !candidates[i].Verified {
		return
	}
	c := candidates[i]
	selectedCandidate = c
	modelName = c.Tag()
	selectedConfig = personalizedConfig(c, currentUse, currentPriority, currentHardware)
	for _, h := range wizardControls {
		destroy.Call(h)
	}
	wizardMode = false
	hLang,hUpdate=0,0
	hLogo = child("STATIC", "", 3, 0, 0)
	send.Call(hLogo, 0x170, makeLogo(), 0)
	hTitle = child("STATIC", "LOCAL AI UNIVERSAL", 0, 0, 0)
	send.Call(hTitle, wmSetFont, titleFont, 1)
	initSetupControls()
	layout()
	beginSetup()
}
func wizardCommand(w uintptr) {
	id := w & 0xffff
	switch id {
	case 310, 311, 312, 313, 314, 315, 321, 322, 323, 324:
		if (id >= 310 && id <= 315 && w>>16 == 0x300) || (id == 321 && w>>16 == 0) || ((id == 322 || id == 323 || id == 324) && w>>16 == 1) {
			candidates = nil
			if wChoice != 0 {
				send.Call(wChoice, 0x14b, 0, 0)
				active(wChoice, false)
				active(wInstallSelected, false)
			}
		}
	case 308:
  if w>>16==0{exe,e:=os.Executable();if e==nil{c:=hidden(exe,"--web-advisor","--portable-info");e=c.Start();if e==nil{_ = c.Process.Release()}};if e!=nil{dialog(localizedError(e.Error())+"\r\n\r\n"+translateUI("Technical details")+":\r\n"+e.Error(),0x30)}}
 case 307:
  if w>>16==0&&checked(wPortable){mu.Lock();busy:=work.busy;mu.Unlock();if busy{send.Call(wPortable,0xf1,0,0);return};exe,e:=os.Executable();if e==nil{c:=hidden(exe,"--web-advisor","--portable-setup");e=c.Start();if e==nil{_ = c.Process.Release()}};send.Call(wPortable,0xf1,0,0);if e!=nil{dialog(localizedError(e.Error())+"\r\n\r\n"+translateUI("Technical details")+":\r\n"+e.Error(),0x30)}}
 case 306:
		if w>>16==0{exe,e:=os.Executable();if e==nil{c:=hidden(exe,"--web-advisor");e=c.Start();if e==nil{_ = c.Process.Release()}};if e!=nil{dialog(localizedError(e.Error())+"\r\n\r\n"+translateUI("Technical details")+":\r\n"+e.Error(),0x30)}}
	case 305:
		if w>>16==0{mu.Lock();busy:=work.busy;mu.Unlock();if busy{return};if _,e:=readSavedConfig();e!=nil{dialog("Install a model first.",0x30);return};if _,e:=installChatShortcut();e!=nil{dialog(localizedError(e.Error())+"\r\n\r\n"+translateUI("Technical details")+":\r\n"+e.Error(),0x30);return};if e:=startInstalledChat();e!=nil{dialog(localizedError(e.Error())+"\r\n\r\n"+translateUI("Technical details")+":\r\n"+e.Error(),0x30)}}
	case 300:
		if w>>16 == 0 {
			startWizardWork(true, false)
		}
	case 301:
		if w>>16 == 0 {
			startWizardWork(false, false)
		}
	case 302:
		if w>>16 == 0 {
			startWizardWork(false, true)
		}
	case 304:
		if w>>16 == 0 {
			n, _, _ := send.Call(wChoice, 0x147, 0, 0)
			i := int(n)
			if i >= 0 && i < len(candidates) && candidates[i].Verified {
				if dialog("Install selected model?\r\n"+resultText(candidates[i]), 0x24) == 6 {
					installCandidate(i)
				}
			}
		}
	case 303:
		if w>>16 == 1 {
			n, _, _ := send.Call(wChoice, 0x147, 0, 0)
			displayCandidate(int(n))
		}
	}
}
