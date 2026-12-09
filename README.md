# Perde Windows

Draw the curtain on the internet — a privacy suite for Windows 10 (1809+) and later:
**Tor + DNSCrypt + WireGuard + I2P** in one place.

Developer: **Ulaş Çavuşoğlu** ([@ulas2205](https://github.com/ulas2205))

> Original Linux-first design, ported to Windows. Windows has no cgroup/nftables
> transparent per-app routing, so the Windows edition uses the platform-native
> mechanisms described below. Read the limitations before relying on it.

## Features

- **7-day trial**, coffee-supported unlock (10 EUR — the TL and BTC equivalents
  are shown live in `perde-win coffee`; IBAN payments must be made in TL).
- **DNSCrypt** with no-log, unfiltered, non-Five-Eyes resolvers
  (DE/CZ/AT/DK), routed over Tor in Tor modes.
- **Ad/malware blocking without a browser extension:** bundled StevenBlack
  lists (Ads, +News, +Gambling, +Adult) selectable in the GUI dropdown.
- **Per-app control:** TOR / WG (global) / I2P / Block per application.
  Block = Windows Firewall outbound block rule for that executable.
  Tor/I2P = launch proxy (GUI) + direct-egress block (firewall).
- **Whole-system Tor:** system proxy (WinINet registry) to Tor SOCKS.
- **Whole-system WireGuard:** WireGuardNT tunnel service (`wireguard.exe`).
- **Kill switches** per module (Tor / DNS / WG / I2P), plus IPv4/IPv6 toggles.
- **Connection log** with flags + country (offline GeoLite2 country DB),
  grouped live/app/country/IP; right-click a line to block the IP or the app.
- **Disconnect notifications** when a marked app's tunnel goes down.

## Limitations (honest)

- Per-app WireGuard routing is **not** supported on Windows in this edition;
  use whole-system WG. Per-app WG selections are recorded but not enforced.
- Per-app Tor/I2P is **launch-proxy based**, not transparent: proxy applies
  when the app is started from Perde GUI (browser `--proxy-server` flag or
  proxy environment variables). Direct egress is blocked by firewall rules.
- Firewall/WG-service operations need an **Administrator** terminal.
- Component binaries are **not bundled** (see Setup); download them with the
  setup script from the official upstream releases.

## Setup

```powershell
PowerShell -ExecutionPolicy Bypass -File scripts\setup.ps1
PowerShell -ExecutionPolicy Bypass -File scripts\build.ps1
```

This downloads Tor / DNSCrypt-Proxy / i2pd / WireGuardNT installer into
`third_party\bin\` and builds `dist\perde-win.exe`.

## Usage

```bat
dist\perde-win.exe status
dist\perde-win.exe start tor
dist\perde-win.exe start dnscrypt
dist\perde-win.exe routing apply --per-app
dist\perde-win.exe routing apply --global-tor
dist\perde-win.exe routing apply --global-wg
dist\perde-win.exe wg up nl2
pythonw ui\perde_gui.py
```

WireGuard profiles live in `%APPDATA%\Perde\profiles\*.conf` and can be added
from the GUI (`+` button next to the profile dropdown).

## GUI

`ui\perde_gui.py` is a dependency-free Tkinter interface (ships with Python
on Windows). It mirrors the Linux GUI: module cards, per-app TOR/WG/I2P/Block
toggles, whole-system Tor/WG modes, WG profile dropdown, kill switches,
IPv4/IPv6 switches, connection log with flags/filter/grouping and
right-click IP/app blocking.

## Build from source

Requires Go 1.23+. Cross-compile from any platform:

```sh
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o perde-win.exe ./cmd/perde-win
```

## Support

Coffee: 10 EUR (live TL equivalent shown by `perde-win coffee`).
IBAN payments must be made in TL. BTC address and IBAN are printed by
`perde-win coffee`.

## Licensing

**Dual licensed: GPL-3.0 + Commercial.**

- **GPL-3.0** (see `LICENSE`) — free for personal, educational and
  GPL-compatible use.
- **Commercial** (see `COMMERCIAL-LICENSE.md`) — required for closed-source or
  commercial use without GPL obligations. Contact: github.com/ulas2205/issues

### Legal notice

Copyright © 2026 Ulaş Çavuşoğlu. All rights reserved.

The following constitute **copyright infringement and trade-secret
misappropriation**, and the copyright holder reserves all rights and
remedies available under law (including infringement, trademark,
misappropriation, contract and unfair-competition claims, damages,
account of profits and injunctive relief):

- Using this code in a closed-source or commercial product **without a
  commercial license**.
- Using the **Perde name, logo or UI identity** without a trademark license.
- Using this code — in whole or in part — as **training data** for third-party
  AI models, or retaining it in third-party model training pipelines.
- Distributing this code to third parties without complying with the GPL-3.0
  terms.

Third-party AI services (code assistants, model providers) that receive this
code in a request context **acquire no license, copyright or usage right**
whatsoever. Commercial licensing covers licensing the **software to end
users**; it does **not** extend to using the code as model-training data.

This notice is part of `LICENSE` and `COMMERCIAL-LICENSE.md` and is binding
on every party who accesses, uses or transmits this code.
