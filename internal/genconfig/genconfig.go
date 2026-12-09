// Perde - VPN / gizlilik uygulamasi
// Copyright (c) 2026 Ulas Cavusoglu. Tum haklari saklidir.
//
// Lisans: GNU GPL-3.0 (bkz. LICENSE) veya ticari lisans (COMMERCIAL-LICENSE.md).
// Kapalı kaynakli ticari kullanim, lisanssiz marka/dergi kullanimi veya bu
// kodun ucuncu taraf model egitimi icin veri seti olarak kullanilmasi
// telif hakki ihlalidir; hak sahibi yasal haklarini kullanir.

// Package genconfig, bilesenler icin ayarlara dayali yapilandirmalar uretir.
package genconfig

import (
	"fmt"
	"strings"

	"perde-windows/internal/settings"
)

func countryList(xs []string) string {
	var out []string
	for _, x := range xs {
		out = append(out, strings.ToUpper(strings.TrimSpace(x)))
	}
	return "{" + strings.Join(out, ",") + "}"
}

func quotedList(xs []string) string {
	parts := make([]string, 0, len(xs))
	for _, x := range xs {
		parts = append(parts, "'"+x+"'")
	}
	return strings.Join(parts, ", ")
}

// TorrcFromSettings, Tor ayarlarindan torrc metni uretir.
func TorrcFromSettings(s settings.TorSettings, dataDir string) string {
	if dataDir == "" {
		dataDir = "~/.local/state/perde/tor"
	}
	var b strings.Builder
	b.WriteString("# Perde - uretilen torrc\n")
	fmt.Fprintf(&b, "SocksPort 127.0.0.1:%d\n", s.SocksPort)
	fmt.Fprintf(&b, "TransPort 127.0.0.1:%d\n", s.TransPort)
	fmt.Fprintf(&b, "DNSPort 127.0.0.1:%d\n", s.DNSPort)
	b.WriteString("ControlPort 127.0.0.1:9051\n")
	fmt.Fprintf(&b, "DataDirectory %s\n", dataDir)
	b.WriteString("ClientUseIPv4 1\n")
	fmt.Fprintf(&b, "ClientUseIPv6 %d\n", boolInt(s.UseIPv6))
	if len(s.ExcludeCountries) > 0 {
		fmt.Fprintf(&b, "ExcludeNodes %s\n", countryList(s.ExcludeCountries))
	}
	if len(s.ExitCountries) > 0 {
		fmt.Fprintf(&b, "ExitNodes %s\n", countryList(s.ExitCountries))
	}
	if len(s.ExcludeExitCountries) > 0 {
		fmt.Fprintf(&b, "ExcludeExitNodes %s\n", countryList(s.ExcludeExitCountries))
	}
	if len(s.EntryCountries) > 0 {
		fmt.Fprintf(&b, "EntryNodes %s\n", countryList(s.EntryCountries))
	}
	if s.StrictNodes && (len(s.ExcludeCountries) > 0 || len(s.ExitCountries) > 0 || len(s.ExcludeExitCountries) > 0 || len(s.EntryCountries) > 0) {
		b.WriteString("StrictNodes 1\n")
	}
	if s.FascistFirewall {
		b.WriteString("FascistFirewall 1\n")
		if s.FirewallPorts != "" {
			fmt.Fprintf(&b, "FirewallPorts %s\n", s.FirewallPorts)
		}
	}
	if s.OutboundProxy != "" {
		fmt.Fprintf(&b, "Socks5Proxy %s\n", s.OutboundProxy)
	}
	if len(s.BridgeLines) > 0 || s.UseBridges {
		b.WriteString("UseBridges 1\n")
		for _, line := range s.BridgeLines {
			fmt.Fprintf(&b, "Bridge %s\n", line)
		}
	}
	if s.SnowflakeRendezvous != "" {
		b.WriteString("# snowflake (binary: third_party/bin/snowflake-client, faz 2)\n")
		fmt.Fprintf(&b, "ClientTransportPlugin snowflake exec snowflake-client -U %s", s.SnowflakeRendezvous)
		if len(s.SnowflakeSTUN) > 0 {
			fmt.Fprintf(&b, " -stun %s", strings.Join(s.SnowflakeSTUN, ","))
		}
		b.WriteString("\n")
		if s.DormantTimeout > 0 {
			fmt.Fprintf(&b, "DormantClientTimeout %d\n", s.DormantTimeout)
		}
	}
	b.WriteString("Log notice stderr\n")
	return b.String()
}

// DnscryptTomlFromSettings, DNSCrypt ayarlarindan dnscrypt-proxy.toml metni uretir.
func DnscryptTomlFromSettings(s settings.DNSCryptSettings) string {
	var b strings.Builder
	b.WriteString("# Perde - uretilen dnscrypt-proxy yapilandirmasi\n")
	fmt.Fprintf(&b, "listen_addresses = ['127.0.0.1:%d']\n", s.ListenPort)
	if len(s.ServerNames) > 0 {
		fmt.Fprintf(&b, "server_names = [%s]\n", quotedList(s.ServerNames))
	}
	b.WriteString("ipv4_servers = true\n")
	fmt.Fprintf(&b, "ipv6_servers = %v\n", s.IPv6Servers)
	fmt.Fprintf(&b, "ignore_system_dns = %v\n", s.IgnoreSystemDNS)
	b.WriteString("require_dnssec = true\n")
	b.WriteString("require_nolog = true\n")
	fmt.Fprintf(&b, "force_tcp = %v\n", s.ForceTCP)
	if len(s.FallbackResolvers) > 0 {
		fmt.Fprintf(&b, "fallback_resolvers = [%s]\n", quotedList(s.FallbackResolvers))
	}
	if len(s.BootstrapResolvers) > 0 {
		fmt.Fprintf(&b, "bootstrap_resolvers = [%s]\n", quotedList(s.BootstrapResolvers))
	}
	if s.NetprobeAddress != "" {
		fmt.Fprintf(&b, "netprobe_address = '%s'\n", s.NetprobeAddress)
	}
	if s.DNS64 {
		b.WriteString("dns64 = true\n")
		if s.DNS64Prefix != "" {
			fmt.Fprintf(&b, "dns64_prefix = '%s'\n", s.DNS64Prefix)
		}
	}
	if len(s.BlockedQueryTypes) > 0 {
		// dnscrypt-proxy 2.1.8 bu anahtari desteklemiyor (FATAL veriyor); not olarak birak.
		fmt.Fprintf(&b, "# blocked_query_types (ayar: %s) - bu surumde desteklenmiyor\n", strings.Join(s.BlockedQueryTypes, ","))
	}
	if s.OutboundProxy != "" {
		proxy := strings.TrimSpace(s.OutboundProxy)
		proxy = strings.TrimPrefix(proxy, "socks5://")
		proxy = strings.TrimPrefix(proxy, "socks5h://")
		fmt.Fprintf(&b, "proxy = 'socks5://%s'\n", proxy)
	}
	if s.Blocklist != "" {
		b.WriteString("[blocked_names]\nblocked_names_file = 'blocked-names.txt'\n")
	}
	if s.HTTP3 {
		b.WriteString("# not: http3 ayari dnscrypt-proxy'da dogrudan karsiliksiz; yalnizca not olarak saklanir\n")
	}
	b.WriteString(`
[sources]
  [sources.public-resolvers]
  urls = ['https://download.dnscrypt.info/resolvers-list/v3/public-resolvers.md', 'https://raw.githubusercontent.com/DNSCrypt/dnscrypt-resolvers/master/v3/public-resolvers.md']
  cache_file = 'public-resolvers.md'
  minisign_key = 'RWQf6LRCGA9i53mlYecO4IzT51TGPpvWucNSCh1CBM0QTaLn73Y7GFO3'
  refresh_delay = 72
  prefix = ''
  [sources.relays]
  urls = ['https://raw.githubusercontent.com/DNSCrypt/dnscrypt-resolvers/master/v3/relays.md', 'https://download.dnscrypt.info/resolvers-list/v3/relays.md']
  cache_file = 'relays.md'
  minisign_key = 'RWQf6LRCGA9i53mlYecO4IzT51TGPpvWucNSCh1CBM0QTaLn73Y7GFO3'
  refresh_delay = 72
  prefix = ''
`)
	return b.String()
}

// I2PConfFromSettings, i2pd ayarlarindan baslangic yapilandirmasi uretir.
func I2PConfFromSettings(s settings.I2PDSettings) string {
	var b strings.Builder
	b.WriteString("# Perde - uretilen i2pd yapilandirmasi\n")
	fmt.Fprintf(&b, "ipv6 = %v\n", s.UseIPv6)
	b.WriteString("[http]\nenabled = true\naddress = 127.0.0.1\n")
	fmt.Fprintf(&b, "port = %d\n", s.HTTPPort)
	b.WriteString("[httpproxy]\nenabled = true\naddress = 127.0.0.1\n")
	proxyPort := s.HTTPProxyPort
	if proxyPort == 0 {
		proxyPort = 4444
	}
	fmt.Fprintf(&b, "port = %d\n", proxyPort)
	b.WriteString("outproxy = http://proxy.i2p\n")
	b.WriteString("[ntcp2]\nenabled = true\n[ssu2]\nenabled = true\n[upnp]\nenabled = false\n")
	if s.OutboundProxy != "" {
		fmt.Fprintf(&b, "# ntcp proxy (faz2): %s\n", s.OutboundProxy)
	}
	for _, u := range s.ReseedURLs {
		fmt.Fprintf(&b, "# reseed: %s\n", u)
	}
	return b.String()
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
