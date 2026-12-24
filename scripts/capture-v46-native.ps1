$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Drawing
Add-Type -AssemblyName UIAutomationClient
Add-Type -AssemblyName UIAutomationTypes
Add-Type -TypeDefinition @'
using System;
using System.Collections.Generic;
using System.Runtime.InteropServices;
using System.Text;
public static class NativeCapture {
  public delegate bool EnumProc(IntPtr h, IntPtr l);
  [StructLayout(LayoutKind.Sequential)] public struct RECT { public int Left, Top, Right, Bottom; }
  [DllImport("user32.dll")] public static extern bool SetProcessDPIAware();
  [DllImport("user32.dll")] public static extern bool EnumWindows(EnumProc f, IntPtr l);
  [DllImport("user32.dll")] public static extern bool EnumChildWindows(IntPtr h, EnumProc f, IntPtr l);
  [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr h, out uint pid);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] public static extern int GetClassName(IntPtr h, StringBuilder s, int max);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] public static extern IntPtr SendMessage(IntPtr h, uint msg, IntPtr w, StringBuilder s);
  [DllImport("user32.dll")] public static extern bool PostMessage(IntPtr h, uint msg, IntPtr w, IntPtr l);
  [DllImport("user32.dll")] public static extern IntPtr GetDlgItem(IntPtr h, int id);
  [DllImport("user32.dll")] public static extern bool IsWindowEnabled(IntPtr h);
  [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr h);
  [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h, out RECT r);
  [DllImport("user32.dll")] public static extern bool PrintWindow(IntPtr h, IntPtr dc, uint flags);
  [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr h);
  [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
  [DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr h, int cmd);
  public static string ClassName(IntPtr h) { var s=new StringBuilder(256); GetClassName(h,s,s.Capacity); return s.ToString(); }
  public static string Caption(IntPtr h) { var s=new StringBuilder(4096); SendMessage(h,13,(IntPtr)s.Capacity,s); return s.ToString(); }
  public static IntPtr Find(int pid, string cls) {
    IntPtr result=IntPtr.Zero;
    EnumWindows(delegate(IntPtr h,IntPtr l) { uint p; GetWindowThreadProcessId(h,out p); if(p==pid && IsWindowVisible(h) && ClassName(h)==cls) { result=h; return false; } return true; },IntPtr.Zero);
    return result;
  }
  public static string ChildText(IntPtr h) {
    var parts=new List<string>();
    EnumChildWindows(h,delegate(IntPtr c,IntPtr l) { if(IsWindowVisible(c)) parts.Add(Caption(c)); return true; },IntPtr.Zero);
    return String.Join("\n",parts.ToArray());
  }
}
'@
[void][NativeCapture]::SetProcessDPIAware()
function Wait-Until([scriptblock]$Condition, [int]$Seconds) {
    $end = (Get-Date).AddSeconds($Seconds)
    do {
        if (& $Condition) { return $true }
        Start-Sleep -Milliseconds 400
    } while ((Get-Date) -lt $end)
    return $false
}
function Read-Controls { [NativeCapture]::ChildText($script:hwnd) }
function Click-Control([IntPtr]$parent, [int]$id) {
    $c = [NativeCapture]::GetDlgItem($parent,$id)
    if ($c -eq [IntPtr]::Zero -or -not [NativeCapture]::IsWindowEnabled($c)) { throw "Control $id unavailable" }
    if (-not [NativeCapture]::PostMessage($parent,0x111,[IntPtr]$id,$c)) { throw "Cannot click control $id" }
}
function Save-Window([string]$name, [switch]$KeepPopup) {
    if (-not $KeepPopup) {
        [void][NativeCapture]::ShowWindow($script:hwnd,9)
        [void][NativeCapture]::SetForegroundWindow($script:hwnd)
    }
    Start-Sleep -Milliseconds 900
    $r = New-Object NativeCapture+RECT
    if (-not [NativeCapture]::GetWindowRect($script:hwnd,[ref]$r)) { throw 'Cannot get actual window bounds' }
    if ($KeepPopup) {
        $popup=[NativeCapture]::Find($script:app.Id,'#32768')
        if ($popup -eq [IntPtr]::Zero) { throw 'Actual update popup disappeared before capture' }
        $menuRect=New-Object NativeCapture+RECT
        if (-not [NativeCapture]::GetWindowRect($popup,[ref]$menuRect)) { throw 'Cannot get actual menu bounds' }
        $r.Left=[Math]::Min($r.Left,$menuRect.Left); $r.Top=[Math]::Min($r.Top,$menuRect.Top)
        $r.Right=[Math]::Max($r.Right,$menuRect.Right); $r.Bottom=[Math]::Max($r.Bottom,$menuRect.Bottom)
    }
    $w=$r.Right-$r.Left; $h=$r.Bottom-$r.Top
    if ($w -lt 400 -or $h -lt 300) { throw 'Window not large enough for a screenshot' }
    $bmp = [System.Drawing.Bitmap]::new($w,$h)
    $g = [System.Drawing.Graphics]::FromImage($bmp)
    try {
        $dc=$g.GetHdc()
        try { $ok=[NativeCapture]::PrintWindow($script:hwnd,$dc,2) } finally { $g.ReleaseHdc($dc) }
        # Prefer an actual screen capture if the window is foreground and fits the desktop.
        if ($KeepPopup -or [NativeCapture]::GetForegroundWindow() -eq $script:hwnd) {
            Add-Type -AssemblyName System.Windows.Forms
            $bounds=[System.Windows.Forms.SystemInformation]::VirtualScreen
            if ($r.Left -ge $bounds.Left -and $r.Top -ge $bounds.Top -and $r.Right -le $bounds.Right -and $r.Bottom -le $bounds.Bottom) {
                try { $g.CopyFromScreen($r.Left,$r.Top,0,0,$bmp.Size); $ok=$true } catch { if ($KeepPopup) { throw }; Write-Warning $_ }
            }
        }
        if (-not $ok) { throw 'Windows could not capture the actual application window' }
        # Reject empty/solid captures. Check the client area, not only title bar/borders.
        $colors = [System.Collections.Generic.HashSet[int]]::new()
        $dark=0
        for ($y=55;$y -lt ($h-30);$y+=3) {
            for ($x=15;$x -lt ($w-15);$x+=3) {
                $c=$bmp.GetPixel($x,$y); [void]$colors.Add($c.ToArgb())
                if ($c.R -lt 100 -and $c.G -lt 100 -and $c.B -lt 100) {$dark++}
            }
        }
        if ($colors.Count -lt 16 -or $dark -lt 30) { throw 'Screenshot appears blank or incomplete' }
        $file = Join-Path $script:out $name
        $bmp.Save($file,[System.Drawing.Imaging.ImageFormat]::Png)
        Write-Host "Captured actual window: $file ($w x $h)"
    } finally { $g.Dispose(); $bmp.Dispose() }
}
function Find-UpdateMenuItem([string]$name) {
    $byProcess=[System.Windows.Automation.PropertyCondition]::new([System.Windows.Automation.AutomationElement]::ProcessIdProperty,[int]$script:app.Id)
    $byName=[System.Windows.Automation.PropertyCondition]::new([System.Windows.Automation.AutomationElement]::NameProperty,$name)
    return [System.Windows.Automation.AutomationElement]::RootElement.FindFirst([System.Windows.Automation.TreeScope]::Subtree,[System.Windows.Automation.AndCondition]::new($byProcess,$byName))
}
function Invoke-UpdateMenuItem($item) {
    $invoke=$null
    if ($item.TryGetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern,[ref]$invoke)) { $invoke.Invoke(); return }
    $legacy=$item.GetCurrentPattern([System.Windows.Automation.LegacyIAccessiblePattern]::Pattern)
    $legacy.DoDefaultAction()
}
function Test-NativeUpdateSettings {
    Click-Control $script:hwnd 411
    if (-not (Wait-Until { $script:automaticItem=Find-UpdateMenuItem 'Automatically check for stable updates'; $null -ne $script:automaticItem } 10)) { throw 'Accessible update menu unavailable' }
    $legacy=$script:automaticItem.GetCurrentPattern([System.Windows.Automation.LegacyIAccessiblePattern]::Pattern)
    if (($legacy.Current.State -band 0x10) -eq 0) { throw 'Automatic updates are not enabled by default' }
    if ($null -eq (Find-UpdateMenuItem 'Check for updates')) { throw 'Manual update check command missing' }
    Save-Window 'native-windows-update-settings.png' -KeepPopup
    Invoke-UpdateMenuItem $script:automaticItem
    $policy=Join-Path $env:LOCALAPPDATA 'LocalAI-Universal/automatic-updates.json'
    if (-not (Wait-Until { if (Test-Path $policy) { return -not (Get-Content -Raw $policy | ConvertFrom-Json).Enabled }; return $false } 10)) { throw 'Native disabled setting was not saved' }
    $chat=Start-Process -FilePath $script:exe -ArgumentList '--chat','--no-browser' -PassThru
    try {
        $record=Join-Path $env:LOCALAPPDATA 'LocalAI-Universal/sessions/chat.json'
        if (-not (Wait-Until { try { $script:chatSession=Get-Content -Raw $record | ConvertFrom-Json; return [bool]$script:chatSession.URL } catch { return $false } } 20)) { throw 'Chat did not become ready for shared-setting acceptance' }
        $headers=@{'X-LocalAI-Token'=$script:chatSession.Token}
        $settings=Invoke-RestMethod -Uri ($script:chatSession.URL+'api/update/settings') -Method Post -Headers $headers -ContentType 'application/json' -Body '{}'
        if ($settings.Policy.Enabled -or -not $settings.Policy.Download) { throw 'Chat did not preserve the native Analyzer preference' }
        Invoke-RestMethod -Uri ($script:chatSession.URL+'api/quit') -Method Post -Headers $headers -ContentType 'application/json' -Body '{}' | Out-Null
        if (-not $chat.WaitForExit(15000)) { throw 'Chat retained processes after closing shared update settings' }
    } finally { if (-not $chat.HasExited) { Stop-Process -Id $chat.Id -Force -ErrorAction SilentlyContinue } }
    Add-Content -Path (Join-Path $script:out 'EVIDENCE.txt') -Value ('Actual native Windows update menu and checked defaults; saved disable setting verified from actual Chat API. Synthetic per-user root. Source '+$env:GITHUB_SHA)
    Write-Host 'Native update menu: accessible default checks, manual command and Analyzer/Chat preference sharing passed.'
}
$script:out = $args[1]
New-Item -ItemType Directory -Force $script:out | Out-Null
$env:LOCALAPPDATA = Join-Path $env:RUNNER_TEMP 'native-v46-data'
$exe = (Resolve-Path $args[0]).Path
$app = Start-Process -FilePath $exe -ArgumentList '--no-browser' -PassThru
try {
 if (-not (Wait-Until { $script:hwnd=[NativeCapture]::Find($app.Id,'LocalAIWindowsClass'); $script:hwnd -ne [IntPtr]::Zero } 25)) { throw 'Native analyzer window unavailable' }
 if ((Read-Controls) -notmatch 'Experimental') { throw 'Portable experimental label is missing' }
 Save-Window 'native-windows-portable-checkbox.png'
 Test-NativeUpdateSettings
 $second = Start-Process -FilePath $exe -PassThru
 if (-not $second.WaitForExit(15000)) { Stop-Process -Id $second.Id -Force; throw 'Duplicate native analyzer did not reconnect' }
 $webDuplicate = Start-Process -FilePath $exe -ArgumentList '--web-advisor','--no-browser' -PassThru
 if (-not $webDuplicate.WaitForExit(15000)) { Stop-Process -Id $webDuplicate.Id -Force; throw 'Browser advisor duplicated the native Analyzer role' }
 # Exercise actual native-to-web portable handoff on the shared role lock.
 $checkbox = [NativeCapture]::GetDlgItem($script:hwnd,307)
 [void][NativeCapture]::SendMessage($checkbox,0xF1,[IntPtr]1,$null)
 Click-Control $script:hwnd 307
 if (-not $app.WaitForExit(10000)) { throw 'Native analyzer did not release its role during handoff' }
 $recordPath=Join-Path $env:LOCALAPPDATA 'LocalAI-Universal/sessions/analyzer.json'
 $script:handoff=$null
 if (-not (Wait-Until { try { $script:handoff=Get-Content -Raw $recordPath | ConvertFrom-Json; return [bool]$script:handoff.URL } catch { return $false } } 25)) { throw 'Web Analyzer handoff never became ready' }
 $headers=@{'X-LocalAI-Token'=$script:handoff.Token}
 Invoke-RestMethod -Uri ($script:handoff.URL+'api/instance') -Method Post -Headers $headers -ContentType 'application/json' -Body '{}' | Out-Null
 Invoke-RestMethod -Uri ($script:handoff.URL+'api/quit') -Method Post -Headers $headers -ContentType 'application/json' -Body '{}' | Out-Null
 if (-not (Wait-Until { -not (Test-Path $recordPath) } 15)) { throw 'Web Analyzer handoff did not release its role after exit' }
 Write-Host 'Verified native/browser duplicate prevention, controlled portable handoff and web shutdown.' 
} finally { if (-not $app.HasExited) { Stop-Process -Id $app.Id -Force -ErrorAction SilentlyContinue } }
