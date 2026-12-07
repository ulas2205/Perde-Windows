# Build Perde Windows CLI (Windows 10+, amd64).
$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot
$Dist = Join-Path $Root "dist"
New-Item -ItemType Directory -Force -Path $Dist | Out-Null
$env:GOOS = "windows"
$env:GOARCH = "amd64"
$env:CGO_ENABLED = "0"
Push-Location $Root
try {
  go build -trimpath -o (Join-Path $Dist "perde-win.exe") ./cmd/perde-win
  Copy-Item -Recurse -Force (Join-Path $Root "ui") (Join-Path $Dist "ui")
  if (Test-Path (Join-Path $Root "third_party\lists")) {
    New-Item -ItemType Directory -Force -Path (Join-Path $Dist "third_party") | Out-Null
    Copy-Item -Recurse -Force (Join-Path $Root "third_party\lists") (Join-Path $Dist "third_party\lists")
  }
  Write-Host "Built: $Dist\perde-win.exe"
} finally { Pop-Location }
