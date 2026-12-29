# Lists scanners, or scans every sheet to a file, through Windows Image Acquisition.
param([string]$Device, [int]$Dpi = 300, [string]$Mode = 'gray', [switch]$Duplex, [string]$Dir)
$ErrorActionPreference = 'Stop'
[Console]::OutputEncoding = New-Object System.Text.UTF8Encoding $false
$PaperJam = -2145320958
$PaperEmpty = -2145320957

function Get-Prop($item, $id) { foreach ($p in $item.Properties) { if ($p.PropertyID -eq $id) { return $p } } }
function Set-Prop($item, $id, $value) { $p = Get-Prop $item $id; if ($p) { try { $p.Value = $value } catch {} } }
function Get-Code($err) {
  $e = $err.Exception
  while ($e.InnerException) { $e = $e.InnerException }
  $e.HResult
}

$manager = New-Object -ComObject WIA.DeviceManager
if (-not $Device) {
  foreach ($info in $manager.DeviceInfos) {
    if ($info.Type -ne 1) { continue }
    $can = 0
    try { $can = (Get-Prop ($info.Connect()) 3086).Value } catch {}
    "{0}`t{1}`t{2}" -f $info.DeviceID, $can, (Get-Prop $info 7).Value
  }
  exit 0
}
$found = $null
foreach ($info in $manager.DeviceInfos) { if ($info.DeviceID -eq $Device) { $found = $info } }
if (-not $found) { exit 3 }
$scanner = $found.Connect()
$can = 0
try { $can = (Get-Prop $scanner 3086).Value } catch {}
$feeder = ($can -band 1) -ne 0
$select = 2
if ($feeder) { $select = 1; if ($Duplex -and ($can -band 4)) { $select = 5 } }
Set-Prop $scanner 3088 $select
Set-Prop $scanner 3096 1
$intent = @{ colour = 1; gray = 2; bw = 4 }[$Mode]
$n = 0
while ($true) {
  $item = $scanner.Items.Item(1)
  Set-Prop $item 6146 $intent
  Set-Prop $item 6147 $Dpi
  Set-Prop $item 6148 $Dpi
  Set-Prop $item 6151 ([int](8.27 * $Dpi))
  Set-Prop $item 6152 ([int](11.69 * $Dpi))
  try { $image = $item.Transfer('{B96B3CAF-0728-11D3-9D7B-0000F81EF32E}') }
  catch {
    $code = Get-Code $_
    if ($code -eq $PaperEmpty -and $n -gt 0) { exit 0 }
    if ($code -eq $PaperJam) { exit 4 }
    exit 5
  }
  $n++
  $file = Join-Path $Dir "$n.png"
  $image.SaveFile($file)
  $file
  if (-not $feeder) { exit 0 }
}
