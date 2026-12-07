# Perde Windows - download upstream component binaries into third_party\bin.
# Run in PowerShell (normal user is enough; WireGuard MSI install is optional).
$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot
$Bin = Join-Path $Root "third_party\bin"
$Tmp = Join-Path $Root "third_party\_download"
New-Item -ItemType Directory -Force -Path $Bin, $Tmp | Out-Null

function Get-Zip($Url, $Out) {
  $p = Join-Path $Tmp $Out
  if (!(Test-Path $p)) { Invoke-WebRequest -Uri $Url -OutFile $p }
  return $p
}

# DNSCrypt-Proxy 2.1.8 (official release zip)
$z = Get-Zip "https://github.com/DNSCrypt/dnscrypt-proxy/releases/download/2.1.8/dnscrypt-proxy-win64-2.1.8.zip" "dnscrypt.zip"
Expand-Archive -Force $z (Join-Path $Tmp "dnscrypt")
Get-ChildItem -Recurse (Join-Path $Tmp "dnscrypt") -Filter "dnscrypt-proxy.exe" | Select-Object -First 1 | Copy-Item -Destination $Bin -Force

# i2pd 2.56.0 (official release zip)
try {
  $z2 = Get-Zip "https://github.com/PurpleI2P/i2pd/releases/download/2.56.0/i2pd_2.56.0_win64.zip" "i2pd.zip"
  Expand-Archive -Force $z2 (Join-Path $Tmp "i2pd")
  Get-ChildItem -Recurse (Join-Path $Tmp "i2pd") -Filter "i2pd.exe" | Select-Object -First 1 | Copy-Item -Destination $Bin -Force
} catch { Write-Warning "i2pd download failed: $_" }

# Tor expert bundle (tar.gz)
try {
  $tar = Join-Path $Tmp "tor.tar.gz"
  if (!(Test-Path $tar)) { Invoke-WebRequest -Uri "https://dist.torproject.org/torbrowser/13.5.13/tor-expert-bundle-windows-x86_64-13.5.13.tar.gz" -OutFile $tar }
  tar -xzf $tar -C $Tmp
  Get-ChildItem -Recurse $Tmp -Filter "tor.exe" | Select-Object -First 1 | Copy-Item -Destination $Bin -Force
} catch { Write-Warning "Tor download failed (check the latest tor-expert-bundle version): $_" }

# WireGuard installer (optional; run it manually as Administrator)
try {
  $msi = Join-Path $Bin "wireguard-setup.msi"
  if (!(Test-Path $msi)) { Invoke-WebRequest -Uri "https://download.wireguard.com/windows-client/wireguard-amd64-1.1.msi" -OutFile $msi }
  Write-Host "WireGuard installer downloaded to $msi (install it as Administrator if needed)."
} catch { Write-Warning "WireGuard download failed: $_" }

Write-Host "Done. Binaries in $Bin"
Get-ChildItem $Bin | Format-Table Name, Length
