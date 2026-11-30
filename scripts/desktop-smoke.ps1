param([string]$ProcessName = 'desktop')

$ErrorActionPreference = 'Stop'

Add-Type -AssemblyName System.Drawing
Add-Type @"
using System;
using System.Runtime.InteropServices;
public class VueDrawWin32 {
  [StructLayout(LayoutKind.Sequential)]
  public struct RECT { public int Left; public int Top; public int Right; public int Bottom; }
  [StructLayout(LayoutKind.Sequential)]
  public struct POINT { public int X; public int Y; }
  [DllImport("user32.dll")] public static extern bool GetClientRect(IntPtr hWnd, out RECT rect);
  [DllImport("user32.dll")] public static extern bool ClientToScreen(IntPtr hWnd, ref POINT point);
  [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr hWnd);
  [DllImport("user32.dll")] public static extern bool PrintWindow(IntPtr hWnd, IntPtr hdc, uint flags);
  [DllImport("user32.dll")] public static extern bool SetWindowPos(IntPtr hWnd, IntPtr after, int x, int y, int width, int height, uint flags);
  [DllImport("user32.dll")] public static extern bool PostMessage(IntPtr hWnd, uint message, UIntPtr wParam, IntPtr lParam);

}
"@

function Save-ClientScreenshot([IntPtr]$handle, [string]$path) {
  $rect = New-Object VueDrawWin32+RECT
  [VueDrawWin32]::GetClientRect($handle, [ref]$rect) | Out-Null
  $origin = New-Object VueDrawWin32+POINT
  [VueDrawWin32]::ClientToScreen($handle, [ref]$origin) | Out-Null
  $width = $rect.Right - $rect.Left
  $height = $rect.Bottom - $rect.Top
  if ($width -le 0 -or $height -le 0) { throw "Invalid client size: ${width}x${height}" }
  $bitmap = [System.Drawing.Bitmap]::new($width, $height)
  $graphics = [System.Drawing.Graphics]::FromImage($bitmap)
  $deviceContext = $graphics.GetHdc()
  [VueDrawWin32]::PrintWindow($handle, $deviceContext, 2) | Out-Null
  $graphics.ReleaseHdc($deviceContext)
  $bitmap.Save($path, [System.Drawing.Imaging.ImageFormat]::Png)
  $graphics.Dispose()
  $bitmap.Dispose()
  return @{ Rect = $rect; Origin = $origin }
}

$process = Get-Process $ProcessName | Select-Object -First 1
$handle = $process.MainWindowHandle
if ($handle -eq 0) { throw 'VueDraw desktop window not found' }
Start-Sleep -Milliseconds 500

$beforePath = Join-Path $env:TEMP 'vuedraw-desktop-before.png'
$afterPath = Join-Path $env:TEMP 'vuedraw-desktop-after.png'
$client = Save-ClientScreenshot $handle $beforePath

$x = [int](($client.Rect.Right - $client.Rect.Left) * 0.5)
$y = [int](($client.Rect.Bottom - $client.Rect.Top) * 0.625)
$coordinates = [IntPtr](($y -shl 16) -bor ($x -band 0xffff))
[VueDrawWin32]::PostMessage($handle, 0x0200, [UIntPtr]::Zero, $coordinates) | Out-Null
[VueDrawWin32]::PostMessage($handle, 0x0201, [UIntPtr]::Zero, $coordinates) | Out-Null
[VueDrawWin32]::PostMessage($handle, 0x0202, [UIntPtr]::Zero, $coordinates) | Out-Null
Start-Sleep -Milliseconds 500
Save-ClientScreenshot $handle $afterPath | Out-Null
if ((Get-FileHash $beforePath).Hash -eq (Get-FileHash $afterPath).Hash) {
  throw 'Desktop counter did not change after clicking'
}

$resizedPath = Join-Path $env:TEMP 'vuedraw-desktop-resized.png'
[VueDrawWin32]::SetWindowPos($handle, [IntPtr]::Zero, 0, 0, 900, 650, 0x0016) | Out-Null
Start-Sleep -Milliseconds 500
Save-ClientScreenshot $handle $resizedPath | Out-Null
Write-Output "screenshots: $beforePath $afterPath $resizedPath"
