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
  [DllImport("user32.dll")] public static extern bool SetCursorPos(int x, int y);
  [DllImport("user32.dll")] public static extern void mouse_event(uint flags, uint dx, uint dy, uint data, UIntPtr extraInfo);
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

function Send-Wheel([IntPtr]$handle, [int]$x, [int]$y, [int]$delta) {
  $point = New-Object VueDrawTodoWin32+POINT
  $point.X = $x
  $point.Y = $y
  [VueDrawTodoWin32]::ClientToScreen($handle, [ref]$point) | Out-Null
  $coordinates = [IntPtr](($point.Y -shl 16) -bor ($point.X -band 0xffff))
  $wheelData = [UIntPtr]::new([uint32](([int64]($delta -band 0xffff) -shl 16)))
  [VueDrawTodoWin32]::PostMessage($handle, 0x020A, $wheelData, $coordinates) | Out-Null
}

function Wait-ScreenshotSettled([IntPtr]$handle, [string]$path) {
  $previous = ''
  foreach ($attempt in 0..40) {
    Save-ClientScreenshot $handle $path
    $current = (Get-FileHash $path).Hash
    if ($current -eq $previous) { return }
    $previous = $current
    Start-Sleep -Milliseconds 250
  }
  throw 'Todo interface did not settle'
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
$caretBlinkPath = Join-Path $env:TEMP 'vuedraw-todo-caret-blink.png'
Start-Sleep -Milliseconds 300
Save-ClientScreenshot $handle $caretBlinkPath
Assert-ScreenshotChanged $typedPath $caretBlinkPath 'caret blinking'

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

Send-Click $handle 200 140
foreach ($index in 1..70) {
  foreach ($character in [char[]]"Task $index") {
    [VueDrawTodoWin32]::PostMessage($handle, 0x0102, [UIntPtr]::new([uint32][int]$character), [IntPtr]::Zero) | Out-Null
  }
  [VueDrawTodoWin32]::PostMessage($handle, 0x0100, [UIntPtr]::new([uint32]13), [IntPtr]::Zero) | Out-Null
  Start-Sleep -Milliseconds 50
}
$scrollBeforePath = Join-Path $env:TEMP 'vuedraw-todo-scroll-before.png'
$scrollAfterPath = Join-Path $env:TEMP 'vuedraw-todo-scroll-after.png'
Wait-ScreenshotSettled $handle $scrollBeforePath
Send-Wheel $handle 400 400 -120
Wait-ScreenshotSettled $handle $scrollAfterPath
Assert-ScreenshotChanged $scrollBeforePath $scrollAfterPath 'scrolling'

$dragAfterPath = Join-Path $env:TEMP 'vuedraw-todo-drag-after.png'
$dragPoint = New-Object VueDrawTodoWin32+POINT
$dragPoint.X = 638
$dragPoint.Y = 240
[VueDrawTodoWin32]::ClientToScreen($handle, [ref]$dragPoint) | Out-Null
[VueDrawTodoWin32]::SetCursorPos($dragPoint.X, $dragPoint.Y) | Out-Null
Start-Sleep -Milliseconds 100
[VueDrawTodoWin32]::mouse_event(0x0002, 0, 0, 0, [UIntPtr]::Zero)
foreach ($y in 240..350) {
  [VueDrawTodoWin32]::SetCursorPos($dragPoint.X, $dragPoint.Y + $y - 240) | Out-Null
  Start-Sleep -Milliseconds 8
}
$dragActivePath = Join-Path $env:TEMP 'vuedraw-todo-drag-active.png'
Wait-ScreenshotSettled $handle $dragActivePath
[VueDrawTodoWin32]::mouse_event(0x0004, 0, 0, 0, [UIntPtr]::Zero)
Wait-ScreenshotSettled $handle $dragAfterPath
Assert-ScreenshotChanged $scrollAfterPath $dragAfterPath 'dragging the scrollbar'

Write-Output "screenshots: $beforePath $typedPath $caretBlinkPath $addedPath $toggledPath $deletedPath $scrollBeforePath $scrollAfterPath $dragActivePath $dragAfterPath"
