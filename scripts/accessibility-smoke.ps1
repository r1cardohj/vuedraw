param([string]$ProcessName = 'todo')

$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName UIAutomationClient,UIAutomationTypes

$process = Get-Process $ProcessName | Select-Object -First 1
if ($null -eq $process -or $process.MainWindowHandle -eq 0) { throw 'VueDraw window not found' }
$root = [System.Windows.Automation.AutomationElement]::FromHandle($process.MainWindowHandle)
$task = 'UIA smoke task'

function Find-ByName([string]$name) {
  return $root.FindFirst(
    [System.Windows.Automation.TreeScope]::Descendants,
    [System.Windows.Automation.PropertyCondition]::new([System.Windows.Automation.AutomationElement]::NameProperty, $name)
  )
}

function Invoke-Button([string]$name) {
  $button = Find-ByName $name
  if ($null -eq $button) { throw "Button not found: $name" }
  $button.GetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern).Invoke()
}

while ($null -ne (Find-ByName "Delete $task")) {
  Invoke-Button "Delete $task"
  Start-Sleep -Milliseconds 200
}

$input = Find-ByName 'New task'
if ($null -eq $input) { throw 'New task input not found' }
$input.SetFocus()
Start-Sleep -Milliseconds 300
if (-not $input.Current.HasKeyboardFocus) { throw 'Input did not receive native focus' }

$value = $input.GetCurrentPattern([System.Windows.Automation.ValuePattern]::Pattern)
$value.SetValue($task)
Invoke-Button 'Add'
Start-Sleep -Milliseconds 500

$checkbox = Find-ByName "Mark $task as completed"
if ($null -eq $checkbox) { throw 'Task was not added through UI Automation' }
$toggle = $checkbox.GetCurrentPattern([System.Windows.Automation.TogglePattern]::Pattern)
$toggle.Toggle()
Start-Sleep -Milliseconds 300
$state = $checkbox.GetCurrentPropertyValue([System.Windows.Automation.TogglePattern]::ToggleStateProperty)
if ($state -ne [System.Windows.Automation.ToggleState]::On) { throw 'Checkbox did not turn on' }

Invoke-Button "Delete $task"
Start-Sleep -Milliseconds 500
if ($null -ne (Find-ByName "Mark $task as completed")) { throw 'Task was not deleted through UI Automation' }

Write-Output 'UIA Todo workflow passed: focus, set value, add, toggle, and delete.'
