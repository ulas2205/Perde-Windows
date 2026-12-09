// Perde - VPN / gizlilik uygulamasi
// Copyright (c) 2026 Ulas Cavusoglu. Tum haklari saklidir.
//
// Lisans: GNU GPL-3.0 (bkz. LICENSE) veya ticari lisans (COMMERCIAL-LICENSE.md).
// Kapalı kaynakli ticari kullanim, lisanssiz marka/dergi kullanimi veya bu
// kodun ucuncu taraf model egitimi icin veri seti olarak kullanilmasi
// telif hakki ihlalidir; hak sahibi yasal haklarini kullanir.

// Package profile, WireGuard profil dosyalarini (.conf) ayristirir ve dogrular.
package profile

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type Interface struct {
	PrivateKey string
	ListenPort int
	Addresses  []string
	DNS        []string
	MTU        int
}

type Peer struct {
	PublicKey           string
	PresharedKey        string
	Endpoint            string
	AllowedIPs          []string
	PersistentKeepalive int
}

type Profile struct {
	Name      string
	File      string
	Interface Interface
	Peers     []Peer
}

func splitList(v string) []string {
	var out []string
	for _, p := range strings.Split(v, ",") {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// Parse, bir profil metnini ayristirir.
func Parse(name, file string, data []byte) *Profile {
	p := &Profile{Name: name, File: file}
	section := ""
	sc := bufio.NewScanner(strings.NewReader(string(data)))
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.ToLower(strings.TrimSpace(line[1 : len(line)-1]))
			continue
		}
		idx := strings.Index(line, "=")
		if idx < 0 {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(line[:idx]))
		val := strings.TrimSpace(line[idx+1:])

		switch section {
		case "interface":
			switch key {
			case "privatekey":
				p.Interface.PrivateKey = val
			case "listenport":
				if n, err := strconv.Atoi(val); err == nil {
					p.Interface.ListenPort = n
				}
			case "address":
				p.Interface.Addresses = append(p.Interface.Addresses, splitList(val)...)
			case "dns":
				p.Interface.DNS = append(p.Interface.DNS, splitList(val)...)
			case "mtu":
				if n, err := strconv.Atoi(val); err == nil {
					p.Interface.MTU = n
				}
			}
		case "peer":
			if key == "publickey" && len(p.Peers) > 0 && p.Peers[len(p.Peers)-1].PublicKey != "" {
				p.Peers = append(p.Peers, Peer{})
			}
			if len(p.Peers) == 0 {
				p.Peers = append(p.Peers, Peer{})
			}
			peer := &p.Peers[len(p.Peers)-1]
			switch key {
			case "publickey":
				peer.PublicKey = val
			case "presharedkey":
				peer.PresharedKey = val
			case "endpoint":
				peer.Endpoint = val
			case "allowedips":
				peer.AllowedIPs = append(peer.AllowedIPs, splitList(val)...)
			case "persistentkeepalive":
				if n, err := strconv.Atoi(val); err == nil {
					peer.PersistentKeepalive = n
				}
			}
		}
	}
	return p
}

func ParseFile(path string) (*Profile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	return Parse(name, path, data), nil
}

// List, dizindeki tum .conf profillerini okur (sirasiz parse hatalari atlanir).
func List(dir string) ([]*Profile, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".conf") {
			files = append(files, filepath.Join(dir, e.Name()))
		}
	}
	sort.Strings(files)
	var out []*Profile
	for _, f := range files {
		if p, err := ParseFile(f); err == nil {
			out = append(out, p)
		}
	}
	return out, nil
}

func maskKey(k string) string {
	if k == "" {
		return "[yok]"
	}
	return "[var]"
}

// Validate, profilin temel alanlarini denetler.
func (p *Profile) Validate() []string {
	var errs []string
	if p.Interface.PrivateKey == "" {
		errs = append(errs, "Interface.PrivateKey eksik")
	}
	if len(p.Interface.Addresses) == 0 {
		errs = append(errs, "Interface.Address eksik")
	}
	if len(p.Peers) == 0 {
		errs = append(errs, "Peer bolumu yok")
	}
	for i, peer := range p.Peers {
		if peer.PublicKey == "" {
			errs = append(errs, fmt.Sprintf("Peer[%d].PublicKey eksik", i))
		}
		if peer.Endpoint == "" {
			errs = append(errs, fmt.Sprintf("Peer[%d].Endpoint eksik", i))
		}
		if len(peer.AllowedIPs) == 0 {
			errs = append(errs, fmt.Sprintf("Peer[%d].AllowedIPs eksik", i))
		}
	}
	return errs
}

func (p *Profile) Valid() bool { return len(p.Validate()) == 0 }

// Summary, anahtarlari gostermeden tek satirlik ozet uretir.
func (p *Profile) Summary() string {
	eps := make([]string, 0, len(p.Peers))
	for _, peer := range p.Peers {
		eps = append(eps, peer.Endpoint)
	}
	return fmt.Sprintf("%s: adres=%s dns=%s endpoint=%s peer=%d ozelAnahtar=%s",
		p.Name,
		strings.Join(p.Interface.Addresses, ","),
		strings.Join(p.Interface.DNS, ","),
		strings.Join(eps, ","),
		len(p.Peers),
		maskKey(p.Interface.PrivateKey),
	)
}
