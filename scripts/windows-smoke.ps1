param([string]$ProcessName = 'windows')

$ErrorActionPreference = 'Stop'

Add-Type -AssemblyName System.Drawing
Add-Type @"
using System;
using System.Collections.Generic;
using System.Runtime.InteropServices;
using System.Text;
public class VueDrawWindowsWin32 {
  [StructLayout(LayoutKind.Sequential)]
  public struct RECT { public int Left; public int Top; public int Right; public int Bottom; }
  public delegate bool EnumWindowsProc(IntPtr hWnd, IntPtr lParam);
  [DllImport("user32.dll")] public static extern bool EnumWindows(EnumWindowsProc callback, IntPtr lParam);
  [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr hWnd, out uint processId);
  [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr hWnd);
  [DllImport("user32.dll")] public static extern bool IsWindow(IntPtr hWnd);
  [DllImport("user32.dll", CharSet = CharSet.Unicode)] public static extern int GetWindowText(IntPtr hWnd, StringBuilder text, int count);
  [DllImport("user32.dll")] public static extern bool GetClientRect(IntPtr hWnd, out RECT rect);
  [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
  [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr hWnd);
  [DllImport("user32.dll")] public static extern bool BringWindowToTop(IntPtr hWnd);
  [DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr hWnd, int command);
  [DllImport("user32.dll")] public static extern bool AttachThreadInput(uint from, uint to, bool attach);
  [DllImport("kernel32.dll")] public static extern uint GetCurrentThreadId();
  [DllImport("user32.dll")] public static extern bool ClientToScreen(IntPtr hWnd, ref POINT point);
  [DllImport("user32.dll")] public static extern bool SetCursorPos(int x, int y);
  [DllImport("user32.dll")] public static extern void mouse_event(uint flags, uint dx, uint dy, uint data, UIntPtr extraInfo);
  [DllImport("user32.dll")] public static extern bool PrintWindow(IntPtr hWnd, IntPtr hdc, uint flags);
  [DllImport("user32.dll")] public static extern bool PostMessage(IntPtr hWnd, uint message, UIntPtr wParam, IntPtr lParam);

  public struct POINT { public int X; public int Y; }

  public static void ForceForeground(IntPtr hWnd) {
    uint owner;
    var target = GetWindowThreadProcessId(hWnd, out owner);
    var current = GetCurrentThreadId();
    AttachThreadInput(current, target, true);
    ShowWindow(hWnd, 9);
    BringWindowToTop(hWnd);
    SetForegroundWindow(hWnd);
    AttachThreadInput(current, target, false);
  }

  public static string WindowTitle(IntPtr hWnd) {
    var text = new StringBuilder(256);
    GetWindowText(hWnd, text, text.Capacity);
    return text.ToString();
  }

  public static Dictionary<string, IntPtr> FindWindows(uint processId) {
    var found = new Dictionary<string, IntPtr>();
    EnumWindows((hWnd, lParam) => {
      uint owner;
      GetWindowThreadProcessId(hWnd, out owner);
      if (owner == processId && IsWindowVisible(hWnd)) {
        var title = WindowTitle(hWnd);
        if (title.Length > 0 && !found.ContainsKey(title)) found.Add(title, hWnd);
      }
      return true;
    }, IntPtr.Zero);
    return found;
  }
}
"@

function Save-ClientScreenshot([IntPtr]$handle, [string]$path) {
  $rect = New-Object VueDrawWindowsWin32+RECT
  [VueDrawWindowsWin32]::GetClientRect($handle, [ref]$rect) | Out-Null
  $width = $rect.Right - $rect.Left
  $height = $rect.Bottom - $rect.Top
  if ($width -le 0 -or $height -le 0) { throw "Invalid client size: ${width}x${height}" }
  $bitmap = [System.Drawing.Bitmap]::new($width, $height)
  $graphics = [System.Drawing.Graphics]::FromImage($bitmap)
  $deviceContext = $graphics.GetHdc()
  [VueDrawWindowsWin32]::PrintWindow($handle, $deviceContext, 2) | Out-Null
  $graphics.ReleaseHdc($deviceContext)
  $bitmap.Save($path, [System.Drawing.Imaging.ImageFormat]::Png)
  $graphics.Dispose()
  $bitmap.Dispose()
}

function Send-Click([IntPtr]$handle, [int]$x, [int]$y) {
  $coordinates = [IntPtr](($y -shl 16) -bor ($x -band 0xffff))
  [VueDrawWindowsWin32]::PostMessage($handle, 0x0200, [UIntPtr]::Zero, $coordinates) | Out-Null
  [VueDrawWindowsWin32]::PostMessage($handle, 0x0201, [UIntPtr]::Zero, $coordinates) | Out-Null
  [VueDrawWindowsWin32]::PostMessage($handle, 0x0202, [UIntPtr]::Zero, $coordinates) | Out-Null
}

function Send-RealClick([IntPtr]$handle, [int]$x, [int]$y) {
  $point = New-Object VueDrawWindowsWin32+POINT
  $point.X = $x
  $point.Y = $y
  [VueDrawWindowsWin32]::ClientToScreen($handle, [ref]$point) | Out-Null
  [VueDrawWindowsWin32]::SetCursorPos($point.X, $point.Y) | Out-Null
  Start-Sleep -Milliseconds 200
  [VueDrawWindowsWin32]::mouse_event(0x0002, 0, 0, 0, [UIntPtr]::Zero)
  [VueDrawWindowsWin32]::mouse_event(0x0004, 0, 0, 0, [UIntPtr]::Zero)
}

function Wait-Window([uint32]$processId, [string]$title) {
  foreach ($attempt in 0..40) {
    $windows = [VueDrawWindowsWin32]::FindWindows($processId)
    if ($windows.ContainsKey($title)) { return $windows[$title] }
    Start-Sleep -Milliseconds 250
  }
  throw "Window '$title' did not appear"
}

function Wait-WindowGone([uint32]$processId, [string]$title) {
  foreach ($attempt in 0..40) {
    $windows = [VueDrawWindowsWin32]::FindWindows($processId)
    if (-not $windows.ContainsKey($title)) { return }
    Start-Sleep -Milliseconds 250
  }
  throw "Window '$title' did not close"
}

function Assert-ScreenshotChanged([string]$before, [string]$after, [string]$operation) {
  if ((Get-FileHash $before).Hash -eq (Get-FileHash $after).Hash) {
    throw "Window content did not change after $operation"
  }
}

function Assert-ClickResponsive([IntPtr]$handle, [string]$name, [int]$x, [int]$y) {
  $beforePath = Join-Path $env:TEMP "vuedraw-windows-$name-before.png"
  $afterPath = Join-Path $env:TEMP "vuedraw-windows-$name-after.png"
  Save-ClientScreenshot $handle $beforePath
  Send-Click $handle $x $y
  Start-Sleep -Milliseconds 500
  Save-ClientScreenshot $handle $afterPath
  Assert-ScreenshotChanged $beforePath $afterPath "$name click"
  Write-Output "ok: $name click changed the window"
}

$process = Get-Process $ProcessName | Select-Object -First 1
if (-not $process) { throw "Process '$ProcessName' not found" }
$processId = [uint32]$process.Id
$primary = $process.MainWindowHandle
if ($primary -eq 0) { throw 'VueDraw Windows primary window not found' }
Start-Sleep -Milliseconds 500

# Fixed layout from examples/windows/src/App.vue: primary +1 at (292,136),
# Open Window at (114,192), first row Close at (300,290); secondary
# Focus Primary at (114,192), Close Window at (114,248).
Assert-ClickResponsive $primary 'primary-initial' 292 136

Send-Click $primary 114 192
$secondary = Wait-Window $processId 'Secondary 1'
Write-Output 'ok: Secondary 1 opened'
Start-Sleep -Milliseconds 500
Assert-ClickResponsive $secondary 'secondary-bump' 292 136

# Real input required: the secondary must be unoccluded and foreground before
# Windows allows its process to hand foreground activation to the primary.
[VueDrawWindowsWin32]::ForceForeground($secondary)
Start-Sleep -Milliseconds 500
if ([VueDrawWindowsWin32]::GetForegroundWindow() -ne $secondary) { throw 'Could not activate the secondary window' }
Send-RealClick $secondary 114 192
$focused = $false
foreach ($attempt in 0..20) {
  if ([VueDrawWindowsWin32]::GetForegroundWindow() -eq $primary) { $focused = $true; break }
  Start-Sleep -Milliseconds 250
}
if (-not $focused) { throw 'Focus Primary did not activate the primary window' }
Write-Output 'ok: Focus Primary activated the primary window'

Send-Click $secondary 114 248
Wait-WindowGone $processId 'Secondary 1'
Write-Output 'ok: secondary closed itself'
Assert-ClickResponsive $primary 'primary-after-self-close' 292 136

Send-Click $primary 114 192
Wait-Window $processId 'Secondary 2' | Out-Null
Send-Click $primary 114 192
Wait-Window $processId 'Secondary 3' | Out-Null
Write-Output 'ok: two secondaries opened'
Start-Sleep -Milliseconds 500

Send-Click $primary 300 290
Wait-WindowGone $processId 'Secondary 2'
Write-Output 'ok: primary row Close closed Secondary 2'
Assert-ClickResponsive $primary 'primary-after-row-close' 292 136

Send-Click $primary 300 290
Wait-WindowGone $processId 'Secondary 3'
Write-Output 'ok: primary row Close closed Secondary 3'
Assert-ClickResponsive $primary 'primary-final' 292 136

Write-Output "screenshots: $env:TEMP\vuedraw-windows-*.png"
