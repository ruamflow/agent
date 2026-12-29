# Builds dist\ruamflow-agent-setup-<version>.exe. Needs Go and Inno Setup 6.
param([Parameter(Mandatory)][string]$Version, [string]$PublicKey = '')
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
Set-Location (Join-Path $PSScriptRoot '..\..')
New-Item -ItemType Directory -Force dist | Out-Null
go run github.com/tc-hib/go-winres@v0.3.3 simply --icon assets/icon.ico --manifest gui --product-name 'RuamFlow Agent' --file-description 'RuamFlow Agent' --product-version $Version --file-version $Version --out cmd/ruamflow-agent/rsrc
$env:CGO_ENABLED = '0'
go build -trimpath -ldflags "-s -w -H windowsgui -X main.version=$Version -X github.com/ruamflow/agent/internal/update.PublicKey=$PublicKey" -o dist/ruamflow-agent.exe ./cmd/ruamflow-agent
go run ./tools/licences ./cmd/ruamflow-agent > dist/THIRD_PARTY_LICENCES.txt
$iscc = (Get-Command iscc -ErrorAction SilentlyContinue).Source
if (-not $iscc) { $iscc = "${env:ProgramFiles(x86)}\Inno Setup 6\ISCC.exe" }
# Inno Setup ships no Thai texts of its own, so buttons stay English until it does.
$thai = Join-Path (Split-Path $iscc) 'Languages\Thai.isl'
if (-not (Test-Path $thai)) { (Get-Content packaging/windows/setup.iss) -replace 'compiler:Languages\\Thai.isl', 'compiler:Default.isl' | Set-Content -Encoding utf8BOM dist/setup.iss }
else { Get-Content packaging/windows/setup.iss | Set-Content -Encoding utf8BOM dist/setup.iss }
(Get-Content dist/setup.iss) -replace '\.\.\\\.\.\\', '..\' | Set-Content -Encoding utf8BOM dist/setup.iss
& $iscc /Q "/DVersion=$Version" dist\setup.iss
