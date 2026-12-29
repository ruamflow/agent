# Installs, uses and removes the agent on a throwaway machine such as a CI runner.
param([Parameter(Mandatory)][string]$Setup)
$ErrorActionPreference = 'Stop'
$app = "$env:LOCALAPPDATA\Programs\RuamFlow Agent\ruamflow-agent.exe"
$data = "$env:LOCALAPPDATA\RuamFlow Agent"
$run = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Run'
function Check($what, $ok) { if (-not $ok) { Get-Content "$data\log\*.log" -ErrorAction SilentlyContinue; throw "FAIL $what" }; "ok   $what" }
function Count { @(Get-Process ruamflow-agent -ErrorAction SilentlyContinue).Count }
# Start-Process -Wait also waits for the agent that the installer starts.
function Run($file, $arguments) {
  $p = Start-Process $file $arguments -PassThru
  if (-not $p.WaitForExit(90000)) { Check "$(Split-Path $file -Leaf) ends in time" $false }
}
function Healthy {
  for ($i = 0; $i -lt 60; $i++) {
    try { $port = (Get-Content "$data\running.json" | ConvertFrom-Json).port
      return (Invoke-RestMethod "http://127.0.0.1:$port/v1/health" -Headers @{ Origin = 'https://a.example' } -TimeoutSec 2) } catch { Start-Sleep -Milliseconds 250 }
  }
}
Run $Setup '/VERYSILENT /SUPPRESSMSGBOXES'
Check 'installed without admin files' (Test-Path $app)
Check 'the agent answers after installing' (Healthy)
Check 'two processes' ((Count) -eq 2)
Check 'starts at sign-in' ((Get-ItemProperty $run).'RuamFlow Agent' -like "*$app*")
Get-Process ruamflow-agent | Sort-Object StartTime | Select-Object -Last 1 | Stop-Process -Force
Start-Sleep 3
Check 'the worker comes back after a crash' ((Healthy) -and (Count) -eq 2)
Get-Process ruamflow-agent | Sort-Object StartTime | Select-Object -First 1 | Stop-Process -Force
Start-Sleep 2
Check 'the worker ends with the tray' ((Count) -eq 0)
Start-Process $app
Check 'starts again' (Healthy)
Run $Setup '/VERYSILENT /SUPPRESSMSGBOXES'
Check 'an update over a running agent' ((Healthy) -and (Count) -eq 2)
Run $app 'quit'
Check 'quit leaves no process' ((Count) -eq 0)
Start-Process $app; Healthy | Out-Null
Run "$(Split-Path $app)\unins000.exe" '/VERYSILENT /SUPPRESSMSGBOXES'
Start-Sleep 3
Check 'uninstall ends the agent' ((Count) -eq 0)
Check 'uninstall removes the program' (-not (Test-Path $app))
Check 'uninstall removes the sign-in entry' (-not (Get-ItemProperty $run).'RuamFlow Agent')
