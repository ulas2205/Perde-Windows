// Perde - VPN / gizlilik uygulamasi
// Copyright (c) 2026 Ulas Cavusoglu. Tum haklari saklidir.
//
// Lisans: GNU GPL-3.0 (bkz. LICENSE) veya ticari lisans (COMMERCIAL-LICENSE.md).
// Kapalı kaynakli ticari kullanim, lisanssiz marka/dergi kullanimi veya bu
// kodun ucuncu taraf model egitimi icin veri seti olarak kullanilmasi
// telif hakki ihlalidir; hak sahibi yasal haklarini kullanir.

// Package settings, Android muadilinin alt menu ayarlarinin Linux karsiligini modeller.
// Alanlarin cogu Android muadilindeki ayni isimli seceneklerden gelir.
package settings

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
)

type TorSettings struct {
	SocksPort       int
	TransPort       int
	DNSPort         int
	ExcludeCountries    []string
	ExitCountries       []string
	ExcludeExitCountries []string
	EntryCountries      []string
	StrictNodes         bool
	UseBridges          bool
	BridgeLines         []string
	OutboundProxy       string // socks5 host:port, bos = yok
	UseIPv6             bool
	FascistFirewall     bool
	FirewallPorts       string // ornegin "80,443"
	SnowflakeRendezvous string
	SnowflakeSTUN       []string
	DormantTimeout      int // saniye, 0 = kapali
}

type DNSCryptSettings struct {
	ListenPort        int
	ServerNames       []string
	IPv6Servers       bool // Android karsiligi: block_ipv6 tersten
	IgnoreSystemDNS   bool
	ForceTCP          bool
	FallbackResolvers []string
	BootstrapResolvers []string
	NetprobeAddress   string
	DNS64             bool
	DNS64Prefix       string
	BlockedQueryTypes []string
	OutboundProxy     string
	Blocklist         string // "", "unified", "fakenews", "gambling", "porn"
	HTTP3             bool   // dnscrypt-proxy'da dogrudan karsiligi yok (not olarak saklanir)
}

type I2PDSettings struct {
	UseIPv6       bool
	HTTPPort      int // web konsolu
	HTTPProxyPort int // HTTP proxy (uygulama bazli I2P baslatma icin)
	OutboundProxy string
	ReseedURLs    []string
}

type WireGuardSettings struct {
	SelectedProfile string
	DNSViaDnscrypt  bool
	AppFilterMode   string // all | included | excluded (Linux'ta faz 2: cgroup)
	IncludedApps    []string
	ExcludedApps    []string
}

type FirewallSettings struct {
	KillSwitch      bool
	KillSwitchTor   bool
	KillSwitchDNS   bool
	KillSwitchWG    bool
	KillSwitchI2P   bool
	AllowIPv4       bool
	AllowIPv6       bool
	BlockIPv6       bool
	PreventDNSLeaks bool
	BlockHTTP       bool
	BlockDoT        bool // DNS-over-TLS port 853
	BlockKnownDoH   bool // bilinen DoH cozuculerine 443 dogrudan baglantiyi blokla
	FixTTL          bool
	BypassLAN       bool
	BlockedIPs      []string
}

type GeneralSettings struct {
	AutostartModules  []string
	AutostartDelaySec int
	AllThroughTor     bool
	RunWithRoot       bool
}

type Settings struct {
	Tor      TorSettings
	DNSCrypt DNSCryptSettings
	I2P      I2PDSettings
	WG       WireGuardSettings
	Firewall FirewallSettings
	General  GeneralSettings
}

// Default, Android muadilindeki calisan duzenin karsiligi varsayilanlari dondurur.
func Default() Settings {
	return Settings{
		Tor: TorSettings{
			SocksPort: 9050,
			TransPort: 9040,
			DNSPort:   5353,
			// Onceki calisan duzende TR dislama aktifti; ornek olarak tasiniyor.
			ExcludeCountries: []string{"tr"},
			StrictNodes:      true,
			UseIPv6:          true,
		},
		DNSCrypt: DNSCryptSettings{
			ListenPort: 5354,
			// Kriter: filtresiz, log tutmayan, 5 Goz disinda (DE/CZ/AT/DK) unicast sunucular.
			// Cloudflare/Quad9 anycast oldugu icin en yakin PoP (Istanbul) gorunuyordu; bunlar sabit ulke sunucularidir.
			ServerNames: []string{"dct-de", "dct-de2", "dnsforge.de-nofilter", "nic.cz", "doh.appliedprivacy.net", "uncensoreddns-dk-ipv4"},
			IPv6Servers: true,
			IgnoreSystemDNS: true,
			ForceTCP: false,
			// Fallback bilerek bos: sifreli sunucu yoksa duz DNS'e dusup sizinti yapma (fail-closed).
			FallbackResolvers: []string{},
			// Bootstrap/netprobe yalnizca liste yenileme/baglanti testi icindir; CZ.NIC (Cekya) IP'leri kullanilir.
			BootstrapResolvers: []string{"185.43.135.1:53", "193.17.47.1:53"},
			NetprobeAddress:   "185.43.135.1:53",
			DNS64:             false,
			DNS64Prefix:       "64:ff9b::/96",
			BlockedQueryTypes: []string{"NS", "DNSKEY"},
			OutboundProxy:     "127.0.0.1:9050",
		},
		I2P: I2PDSettings{
			UseIPv6:       true,
			HTTPPort:      7070,
			HTTPProxyPort: 4444,
		},
		WG: WireGuardSettings{
			AppFilterMode: "all",
		},
		Firewall: FirewallSettings{
			KillSwitch:      true,
			KillSwitchTor:   false,
			KillSwitchDNS:   false,
			KillSwitchWG:    false,
			KillSwitchI2P:   false,
			AllowIPv4:       true,
			AllowIPv6:       false,
			BlockIPv6:       true,
			PreventDNSLeaks: true,
			BlockHTTP:       false,
			BlockDoT:        true,
			BlockKnownDoH:   true,
			FixTTL:          false,
			BypassLAN:       true,
		},
		General: GeneralSettings{
			AutostartModules: []string{"dnscrypt"},
		},
	}
}

// Path, kullanici ayar dosyasinin yolunu dondurur (~/.config/perde/settings.json).
func Path() (string, error) {
	cfgDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(cfgDir, "perde", "settings.json"), nil
}

type torCountryOverride struct {
	ExcludeCountries     []string `json:"exclude_countries"`
	ExitCountries        []string `json:"exit_countries"`
	ExcludeExitCountries []string `json:"exclude_exit_countries"`
	EntryCountries       []string `json:"entry_countries"`
	StrictNodes          *bool    `json:"strict_nodes"`
}

type firewallOverride struct {
	KillSwitchTor *bool    `json:"kill_switch_tor"`
	KillSwitchDNS *bool    `json:"kill_switch_dns"`
	KillSwitchWG  *bool    `json:"kill_switch_wg"`
	KillSwitchI2P *bool    `json:"kill_switch_i2p"`
	AllowIPv4     *bool    `json:"allow_ipv4"`
	AllowIPv6     *bool    `json:"allow_ipv6"`
	BlockedIPs    []string `json:"blocked_ips"`
}

type wgOverride struct {
	SelectedProfile *string `json:"selected_profile"`
}

type dnsOverride struct {
	Blocklist *string `json:"blocklist"`
}

type settingsOverride struct {
	Tor      torCountryOverride `json:"tor"`
	Firewall firewallOverride   `json:"firewall"`
	WG       wgOverride         `json:"wg"`
	DNSCrypt dnsOverride        `json:"dnscrypt"`
}

// Load, varsayilanlara kullanici ayar dosyasindaki dugum ulke secimini uygular.
// Dosya yoksa/bozuksa varsayilanlar aynen doner (uygulama cokmez).
func routingModeRaw() string {
	cfgDir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	data, err := os.ReadFile(filepath.Join(cfgDir, "perde", "routing-mode.json"))
	if err != nil {
		return ""
	}
	var mf struct {
		Mode string `json:"mode"`
	}
	if err := json.Unmarshal(data, &mf); err != nil {
		return ""
	}
	return mf.Mode
}

func Load() Settings {
	s := Default()
	if path, err := Path(); err == nil {
		if data, err := os.ReadFile(path); err == nil {
			var ov settingsOverride
			if err := json.Unmarshal(data, &ov); err == nil {
				if ov.Tor.ExcludeCountries != nil {
					s.Tor.ExcludeCountries = normalizeCountries(ov.Tor.ExcludeCountries)
				}
				if ov.Tor.ExitCountries != nil {
					s.Tor.ExitCountries = normalizeCountries(ov.Tor.ExitCountries)
				}
				if ov.Tor.ExcludeExitCountries != nil {
					s.Tor.ExcludeExitCountries = normalizeCountries(ov.Tor.ExcludeExitCountries)
				}
				if ov.Tor.EntryCountries != nil {
					s.Tor.EntryCountries = normalizeCountries(ov.Tor.EntryCountries)
				}
				if ov.Tor.StrictNodes != nil {
					s.Tor.StrictNodes = *ov.Tor.StrictNodes
				}
				if ov.Firewall.KillSwitchTor != nil {
					s.Firewall.KillSwitchTor = *ov.Firewall.KillSwitchTor
				}
				if ov.Firewall.KillSwitchDNS != nil {
					s.Firewall.KillSwitchDNS = *ov.Firewall.KillSwitchDNS
				}
				if ov.Firewall.KillSwitchWG != nil {
					s.Firewall.KillSwitchWG = *ov.Firewall.KillSwitchWG
				}
				if ov.Firewall.KillSwitchI2P != nil {
					s.Firewall.KillSwitchI2P = *ov.Firewall.KillSwitchI2P
				}
				if ov.Firewall.AllowIPv4 != nil {
					s.Firewall.AllowIPv4 = *ov.Firewall.AllowIPv4
				}
				if ov.Firewall.AllowIPv6 != nil {
					s.Firewall.AllowIPv6 = *ov.Firewall.AllowIPv6
				}
				if ov.Firewall.BlockedIPs != nil {
					s.Firewall.BlockedIPs = normalizeIPs(ov.Firewall.BlockedIPs)
				}
				s.Firewall.BlockIPv6 = !s.Firewall.AllowIPv6
				if ov.WG.SelectedProfile != nil {
					s.WG.SelectedProfile = *ov.WG.SelectedProfile
				}
				if ov.DNSCrypt.Blocklist != nil {
					s.DNSCrypt.Blocklist = *ov.DNSCrypt.Blocklist
				}
			}
		}
	}
	// Global WG modunda DNSCrypt cikisi Tor'a degil WG tuneline gider.
	if routingModeRaw() == "global-wg" {
		s.DNSCrypt.OutboundProxy = ""
	}
	return s
}

func normalizeIPs(xs []string) []string {
	out := make([]string, 0, len(xs))
	seen := map[string]bool{}
	for _, x := range xs {
		v := strings.TrimSpace(strings.Trim(x, "[]"))
		ip := net.ParseIP(v)
		if ip != nil && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

func normalizeCountries(xs []string) []string {
	out := make([]string, 0, len(xs))
	seen := map[string]bool{}
	for _, x := range xs {
		v := strings.ToLower(strings.TrimSpace(x))
		if len(v) == 2 && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

func joinOrNone(xs []string) string {
	if len(xs) == 0 {
		return "-"
	}
	return strings.Join(xs, ",")
}

func (s Settings) Summary() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Tor: socks=%d trans=%d dns=%d ipv6=%v strict=%v\n", s.Tor.SocksPort, s.Tor.TransPort, s.Tor.DNSPort, s.Tor.UseIPv6, s.Tor.StrictNodes)
	fmt.Fprintf(&b, "  disla=%s cikis=%s cikis-haric=%s giris=%s kopru=%d fascist=%v ipv6=%v\n",
		joinOrNone(s.Tor.ExcludeCountries), joinOrNone(s.Tor.ExitCountries), joinOrNone(s.Tor.ExcludeExitCountries), joinOrNone(s.Tor.EntryCountries), boolInt(s.Tor.UseBridges), s.Tor.FascistFirewall, s.Tor.UseIPv6)
	fmt.Fprintf(&b, "DNSCrypt: port=%d ipv6_sunucu=%v sistem_dns_yoksay=%v force_tcp=%v dns64=%v\n", s.DNSCrypt.ListenPort, s.DNSCrypt.IPv6Servers, s.DNSCrypt.IgnoreSystemDNS, s.DNSCrypt.ForceTCP, s.DNSCrypt.DNS64)
	fmt.Fprintf(&b, "  sunucular=%s engellenen_tipler=%s yedek=%s\n", joinOrNone(s.DNSCrypt.ServerNames), joinOrNone(s.DNSCrypt.BlockedQueryTypes), joinOrNone(s.DNSCrypt.FallbackResolvers))
	fmt.Fprintf(&b, "I2PD: ipv6=%v http_port=%d\n", s.I2P.UseIPv6, s.I2P.HTTPPort)
	fmt.Fprintf(&b, "WireGuard: profil=%q dns_via_dnscrypt=%v filtre=%s dahil=%s haric=%s\n", s.WG.SelectedProfile, s.WG.DNSViaDnscrypt, s.WG.AppFilterMode, joinOrNone(s.WG.IncludedApps), joinOrNone(s.WG.ExcludedApps))
	fmt.Fprintf(&b, "Firewall: killswitch=%v ipv6_blok=%v dns_sizinti_koruma=%v http_blok=%v dot_blok=%v doh_blok=%v ttl=%v lan_bypass=%v\n",
		s.Firewall.KillSwitch, s.Firewall.BlockIPv6, s.Firewall.PreventDNSLeaks, s.Firewall.BlockHTTP, s.Firewall.BlockDoT, s.Firewall.BlockKnownDoH, s.Firewall.FixTTL, s.Firewall.BypassLAN)
	fmt.Fprintf(&b, "Genel: otomatik_baslat=%s gecikme=%dsn tumu_tor=%v root=%v\n", joinOrNone(s.General.AutostartModules), s.General.AutostartDelaySec, s.General.AllThroughTor, s.General.RunWithRoot)
	return b.String()
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
