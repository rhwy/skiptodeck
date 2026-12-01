param(
 [switch]$Skill,
 [string]$Source,
 [string]$BaseUrl = $(if ($env:SKIPTODECK_DOWNLOAD_BASE) { $env:SKIPTODECK_DOWNLOAD_BASE } else { 'https://github.com/rhwy/skiptodeck/releases/latest/download' }),
 [string]$BinDir = "$env:LOCALAPPDATA\SkipToDeck\bin",
 [string]$Dest,
 [switch]$NoPath
)
$ErrorActionPreference = 'Stop'
$arch = [System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString().ToLowerInvariant()
if ($arch -eq 'x64') { $arch = 'amd64' }
if ($arch -notin @('amd64', 'arm64')) { throw 'Unsupported CPU' }
$name = if ($Skill) { "video-to-slides_windows_$arch.zip" } else { "skiptodeck_windows_$arch.zip" }
$tmp = Join-Path ([System.IO.Path]::GetTempPath()) ([guid]::NewGuid().ToString())
New-Item -ItemType Directory -Path $tmp | Out-Null
try {
 foreach ($file in @($name, 'SHA256SUMS')) {
  if ($Source) { Copy-Item (Join-Path $Source $file) (Join-Path $tmp $file) }
  else { Invoke-WebRequest "$BaseUrl/$file" -OutFile (Join-Path $tmp $file) }
 }
 $entry = Get-Content (Join-Path $tmp 'SHA256SUMS') | Where-Object { ($_ -split '\s+')[1] -eq $name }
 if (@($entry).Count -ne 1) { throw 'Missing or ambiguous checksum' }
 $expected = ($entry -split '\s+')[0]
 $actual = (Get-FileHash (Join-Path $tmp $name) -Algorithm SHA256).Hash
 if ($actual -ne $expected) { throw 'Checksum mismatch' }
 Expand-Archive (Join-Path $tmp $name) (Join-Path $tmp 'package')
 if ($Skill) {
  $tool = Join-Path $tmp 'package\video-to-slides\bin\skiptodeck.exe'
  if ($Dest) { & $tool install-skill --dest $Dest } else { & $tool install-skill }
 } else {
  $tool = Join-Path $tmp 'package\skiptodeck.exe'
  & $tool install --bin-dir $BinDir
 }
 if ($LASTEXITCODE -ne 0) { throw "Installer failed: $LASTEXITCODE" }
 if (-not $Skill -and -not $NoPath) {
  $BinDir = [System.IO.Path]::GetFullPath($BinDir)
  $path = [Environment]::GetEnvironmentVariable('Path', 'User')
  if ($BinDir -notin ($path -split ';')) { [Environment]::SetEnvironmentVariable('Path', "$path;$BinDir", 'User') }
  $env:Path = "$env:Path;$BinDir"
  Write-Output 'Installed. Open a new terminal to use skiptodeck everywhere.'
 }
} finally { Remove-Item -Recurse -Force $tmp }
