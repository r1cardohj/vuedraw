param([string]$ProcessName = 'todo')

$ErrorActionPreference = 'Stop'

Add-Type -AssemblyName System.Drawing
Add-Type @"
using System;
using System.Runtime.InteropServices;
public class VueDrawTodoWin32 {
  [StructLayout(LayoutKind.Sequential)]
  public struct RECT { public int Left; public int Top; public int Right; public int Bottom; }
  [StructLayout(LayoutKind.Sequential)]
  public struct POINT { public int X; public int Y; }
  [DllImport("user32.dll")] public static extern bool GetClientRect(IntPtr hWnd, out RECT rect);
  [DllImport("user32.dll")] public static extern bool ClientToScreen(IntPtr hWnd, ref POINT point);
  [DllImport("user32.dll")] public static extern bool PrintWindow(IntPtr hWnd, IntPtr hdc, uint flags);
  [DllImport("user32.dll")] public static extern bool PostMessage(IntPtr hWnd, uint message, UIntPtr wParam, IntPtr lParam);
}
"@

function Save-ClientScreenshot([IntPtr]$handle, [string]$path) {
  $rect = New-Object VueDrawTodoWin32+RECT
  [VueDrawTodoWin32]::GetClientRect($handle, [ref]$rect) | Out-Null
  $origin = New-Object VueDrawTodoWin32+POINT
  [VueDrawTodoWin32]::ClientToScreen($handle, [ref]$origin) | Out-Null
  $width = $rect.Right - $rect.Left
  $height = $rect.Bottom - $rect.Top
  if ($width -le 0 -or $height -le 0) { throw "Invalid client size: ${width}x${height}" }
  $bitmap = [System.Drawing.Bitmap]::new($width, $height)
  $graphics = [System.Drawing.Graphics]::FromImage($bitmap)
  $deviceContext = $graphics.GetHdc()
  [VueDrawTodoWin32]::PrintWindow($handle, $deviceContext, 2) | Out-Null
  $graphics.ReleaseHdc($deviceContext)
  $bitmap.Save($path, [System.Drawing.Imaging.ImageFormat]::Png)
  $graphics.Dispose()
  $bitmap.Dispose()
}

function Send-Click([IntPtr]$handle, [int]$x, [int]$y) {
  $coordinates = [IntPtr](($y -shl 16) -bor ($x -band 0xffff))
  [VueDrawTodoWin32]::PostMessage($handle, 0x0200, [UIntPtr]::Zero, $coordinates) | Out-Null
  [VueDrawTodoWin32]::PostMessage($handle, 0x0201, [UIntPtr]::Zero, $coordinates) | Out-Null
  [VueDrawTodoWin32]::PostMessage($handle, 0x0202, [UIntPtr]::Zero, $coordinates) | Out-Null
}

function Assert-ScreenshotChanged([string]$before, [string]$after, [string]$operation) {
  if ((Get-FileHash $before).Hash -eq (Get-FileHash $after).Hash) {
    throw "Todo interface did not change after $operation"
  }
}

$process = Get-Process $ProcessName | Select-Object -First 1
$handle = $process.MainWindowHandle
if ($handle -eq 0) { throw 'VueDraw Todo window not found' }
Start-Sleep -Milliseconds 500

$beforePath = Join-Path $env:TEMP 'vuedraw-todo-before.png'
$typedPath = Join-Path $env:TEMP 'vuedraw-todo-typed.png'
$addedPath = Join-Path $env:TEMP 'vuedraw-todo-added.png'
$toggledPath = Join-Path $env:TEMP 'vuedraw-todo-toggled.png'
$deletedPath = Join-Path $env:TEMP 'vuedraw-todo-deleted.png'
Save-ClientScreenshot $handle $beforePath

Send-Click $handle 200 140
foreach ($character in [char[]]'New task') {
  [VueDrawTodoWin32]::PostMessage($handle, 0x0102, [UIntPtr]::new([uint32][int]$character), [IntPtr]::Zero) | Out-Null
}
Start-Sleep -Milliseconds 500
Save-ClientScreenshot $handle $typedPath
Assert-ScreenshotChanged $beforePath $typedPath 'typing'

[VueDrawTodoWin32]::PostMessage($handle, 0x0100, [UIntPtr]::new([uint32]13), [IntPtr]::Zero) | Out-Null
[VueDrawTodoWin32]::PostMessage($handle, 0x0102, [UIntPtr]::new([uint32]13), [IntPtr]::Zero) | Out-Null
Start-Sleep -Milliseconds 500
Save-ClientScreenshot $handle $addedPath
Assert-ScreenshotChanged $typedPath $addedPath 'adding a task'

Send-Click $handle 180 210
Start-Sleep -Milliseconds 500
Save-ClientScreenshot $handle $toggledPath
Assert-ScreenshotChanged $addedPath $toggledPath 'toggling a task'

Send-Click $handle 600 210
Start-Sleep -Milliseconds 500
Save-ClientScreenshot $handle $deletedPath
Assert-ScreenshotChanged $toggledPath $deletedPath 'deleting a task'

Write-Output "screenshots: $beforePath $typedPath $addedPath $toggledPath $deletedPath"
