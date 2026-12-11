$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Drawing
Add-Type -ReferencedAssemblies System.Drawing -TypeDefinition @'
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
function Save-Window([string]$name) {
    [void][NativeCapture]::ShowWindow($script:hwnd,9)
    [void][NativeCapture]::SetForegroundWindow($script:hwnd)
    Start-Sleep -Milliseconds 900
    $r = New-Object NativeCapture+RECT
    if (-not [NativeCapture]::GetWindowRect($script:hwnd,[ref]$r)) { throw 'Cannot get actual window bounds' }
    $w=$r.Right-$r.Left; $h=$r.Bottom-$r.Top
    if ($w -lt 400 -or $h -lt 300) { throw 'Window not large enough for a screenshot' }
    $bmp = [System.Drawing.Bitmap]::new($w,$h)
    $g = [System.Drawing.Graphics]::FromImage($bmp)
    try {
        $dc=$g.GetHdc()
        try { $ok=[NativeCapture]::PrintWindow($script:hwnd,$dc,2) } finally { $g.ReleaseHdc($dc) }
        # Prefer an actual screen capture if the window is foreground and fits the desktop.
        if ([NativeCapture]::GetForegroundWindow() -eq $script:hwnd) {
            Add-Type -AssemblyName System.Windows.Forms
            $bounds=[System.Windows.Forms.SystemInformation]::VirtualScreen
            if ($r.Left -ge $bounds.Left -and $r.Top -ge $bounds.Top -and $r.Right -le $bounds.Right -and $r.Bottom -le $bounds.Bottom) {
                try { $g.CopyFromScreen($r.Left,$r.Top,0,0,$bmp.Size); $ok=$true } catch { Write-Warning $_ }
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
$script:out = Join-Path (Get-Location) 'docs/screenshots'
New-Item -ItemType Directory -Force $script:out | Out-Null
$exe = Join-Path (Get-Location) 'downloads/LocalAI_Universal_Setup.exe'
$expected = ((Get-Content downloads/SHA256SUMS.txt -Raw).Trim() -split '\s+')[0]
$actual = (Get-FileHash $exe -Algorithm SHA256).Hash.ToLowerInvariant()
if ($actual -ne $expected.ToLowerInvariant()) { throw 'Published executable checksum mismatch' }
$app=Start-Process -FilePath $exe -PassThru
try {
    if (-not (Wait-Until { $script:hwnd=[NativeCapture]::Find($app.Id,'LocalAIWindowsClass'); $script:hwnd -ne [IntPtr]::Zero } 25)) { throw 'Published installer did not open a visible native window' }
    Save-Window 'hardware-advisor.png'
    Click-Control $script:hwnd 300
    if (Wait-Until { (Read-Controls) -match 'Detected\. Review dedicated VRAM' } 90) {
        Start-Sleep -Seconds 1
        Save-Window 'hardware-advisor.png'
        Click-Control $script:hwnd 301
        if (Wait-Until { (Read-Controls) -match 'Verified \d+/\d+ repositories|No compatible live-verified files found' } 115) {
            Start-Sleep -Seconds 1
            if ((Read-Controls) -match 'Verified \d+/\d+ repositories') {
                Save-Window 'model-results.png'
                $button=[NativeCapture]::GetDlgItem($script:hwnd,304)
                if ($button -ne [IntPtr]::Zero -and [NativeCapture]::IsWindowEnabled($button)) {
                    Click-Control $script:hwnd 304
                    if (Wait-Until { $script:confirm=[NativeCapture]::Find($app.Id,'#32770'); $script:confirm -ne [IntPtr]::Zero } 10) {
                        Click-Control $script:confirm 6
                        if (Wait-Until { (Read-Controls) -match 'Downloading (Ollama|AI model)' } 90) {
                            if (Wait-Until { (Read-Controls) -match '(\d+(\.\d+)? (GB|MB|KB) / \d+(\.\d+)? (GB|MB|KB))' -and (Read-Controls) -match 'Downloading (Ollama|AI model)' } 30) {
                                Save-Window 'download-progress.png'
                            } else { Write-Warning 'No real numeric download progress observed; not publishing a fabricated screenshot.' }
                        }
                    }
                }
            } else { Write-Warning 'Catalog could not be verified; no recommendation or download screenshot published.' }
        }
    } else { Write-Warning 'Hardware auto-detection did not finish successfully; keeping actual initial window.' }
} finally {
    if (-not $app.HasExited) { Stop-Process -Id $app.Id -Force -ErrorAction SilentlyContinue }
}
