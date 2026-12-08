$ErrorActionPreference = 'Stop'

if ($env:OS -ne 'Windows_NT') { throw 'Release startup smoke tests require Windows' }

Add-Type @"
using System;
using System.Runtime.InteropServices;
public class VueDrawReleaseSmoke {
  [StructLayout(LayoutKind.Sequential)]
  public struct RECT { public int Left; public int Top; public int Right; public int Bottom; }
  [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr hWnd, out RECT rect);
  [DllImport("user32.dll")] public static extern bool SetWindowPos(IntPtr hWnd, IntPtr after, int x, int y, int width, int height, uint flags);
  [DllImport("user32.dll")] public static extern int GetWindowLong(IntPtr hWnd, int index);
}
"@

function Invoke-Npm([string[]]$Arguments) {
  & npm.cmd @Arguments
  if ($LASTEXITCODE -ne 0) { throw "npm $($Arguments -join ' ') exited with code $LASTEXITCODE" }
}

function Stop-TestProcess($Process) {
  if ($null -eq $Process) { return }
  try {
    $Process.Refresh()
    if (-not $Process.HasExited) {
      $closed = $Process.CloseMainWindow()
      if (-not $closed -or -not $Process.WaitForExit(5000)) { $Process.Kill() }
      $Process.WaitForExit()
    }
  } finally {
    $Process.Dispose()
  }
}

function Invoke-StartupSmoke(
  [string]$ExecutablePath,
  [string]$ExpectedTitle,
  [int]$MinimumWidth = 0,
  [int]$MinimumHeight = 0,
  [bool]$Resizable = $true,
  [switch]$CheckResizable
) {
  $process = Start-Process -FilePath $ExecutablePath -WorkingDirectory (Split-Path -Parent $ExecutablePath) -PassThru
  try {
    $deadline = [DateTime]::UtcNow.AddSeconds(20)
    while ([DateTime]::UtcNow -lt $deadline) {
      Start-Sleep -Milliseconds 200
      $process.Refresh()
      if ($process.HasExited) { throw "$ExpectedTitle exited with code $($process.ExitCode) before opening a window" }
      $handle = $process.MainWindowHandle
      if ($handle -eq [IntPtr]::Zero -or $process.MainWindowTitle -ne $ExpectedTitle) { continue }

      $rect = New-Object VueDrawReleaseSmoke+RECT
      if (-not [VueDrawReleaseSmoke]::GetWindowRect($handle, [ref]$rect)) {
        throw "GetWindowRect failed for $ExpectedTitle"
      }
      $width = $rect.Right - $rect.Left
      $height = $rect.Bottom - $rect.Top
      if ($width -le 0 -or $height -le 0) { throw "Invalid $ExpectedTitle window size: ${width}x${height}" }
      Write-Output "PASS: $ExpectedTitle started with a ${width}x${height} window"
      if ($CheckResizable) {
        $style = [VueDrawReleaseSmoke]::GetWindowLong($handle, -16)
        $canResize = ($style -band 0x00040000) -ne 0
        if ($canResize -ne $Resizable) {
          throw "$ExpectedTitle resizable style was $canResize, expected $Resizable"
        }
        Write-Output "PASS: $ExpectedTitle resizable style was $canResize"
      }
      if ($MinimumWidth -gt 0 -and $MinimumHeight -gt 0) {
        [VueDrawReleaseSmoke]::SetWindowPos($handle, [IntPtr]::Zero, 0, 0, 200, 150, 0x0016) | Out-Null
        Start-Sleep -Milliseconds 300
        if (-not [VueDrawReleaseSmoke]::GetWindowRect($handle, [ref]$rect)) {
          throw "GetWindowRect failed after resizing $ExpectedTitle"
        }
        $width = $rect.Right - $rect.Left
        $height = $rect.Bottom - $rect.Top
        if ($width -lt $MinimumWidth -or $height -lt $MinimumHeight) {
          throw "$ExpectedTitle resized below its minimum: ${width}x${height}"
        }
        Write-Output "PASS: $ExpectedTitle enforced its ${MinimumWidth}x${MinimumHeight} minimum"
      }
      return
    }
    throw "Timed out waiting for the $ExpectedTitle window"
  } finally {
    Stop-TestProcess $process
  }
}

$repositoryRoot = Split-Path -Parent $PSScriptRoot
Push-Location $repositoryRoot
try {
  Invoke-Npm @('run', 'build', '--workspace', '@vuedraw/cli')
  Invoke-Npm @('run', 'build', '--workspace', '@vuedraw/counter')

  $outputDirectory = Join-Path $repositoryRoot 'examples/counter/dist/desktop'
  $executable = Join-Path $outputDirectory 'counter.exe'
  $bundle = Join-Path $outputDirectory 'app.js'
  if (-not (Test-Path $executable)) { throw 'Standalone build did not produce counter.exe' }
  if (Test-Path $bundle) { throw 'Standalone build unexpectedly left an external app.js' }
  Invoke-StartupSmoke $executable 'Counter' -MinimumWidth 480 -MinimumHeight 360 -CheckResizable -Resizable $true

  Invoke-Npm @('run', 'build', '--workspace', '@vuedraw/counter', '--', '--split')
  if (-not (Test-Path $bundle)) { throw 'Split build did not produce app.js' }

  $source = [System.IO.File]::ReadAllText($bundle)
  $needle = '{\"title\":\"Counter\"'
  $replacement = '{\"title\":\"Counter Split\"'
  if (-not $source.Contains($needle)) { throw 'Could not locate the injected Counter window title in app.js' }
  $source = $source.Replace($needle, $replacement)
  $resizableNeedle = '\"resizable\":true'
  if (-not $source.Contains($resizableNeedle)) { throw 'Could not locate the resizable setting in app.js' }
  $source = $source.Replace($resizableNeedle, '\"resizable\":false')
  [System.IO.File]::WriteAllText($bundle, $source, [System.Text.UTF8Encoding]::new($false))
  Invoke-StartupSmoke $executable 'Counter Split' -CheckResizable -Resizable $false

  Write-Output 'Release startup smoke checks passed.'
} finally {
  Pop-Location
}
