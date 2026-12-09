// Perde - VPN / gizlilik uygulamasi
// Copyright (c) 2026 Ulas Cavusoglu. Tum haklari saklidir.
//
// Lisans: GNU GPL-3.0 (bkz. LICENSE) veya ticari lisans (COMMERCIAL-LICENSE.md).
// Kapalı kaynakli ticari kullanim, lisanssiz marka/dergi kullanimi veya bu
// kodun ucuncu taraf model egitimi icin veri seti olarak kullanilmasi
// telif hakki ihlalidir; hak sahibi yasal haklarini kullanir.

// Perde Windows — Windows 10 (1809+) CLI.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"perde-windows/internal/genconfig"
	"perde-windows/internal/i18n"
	"perde-windows/internal/license"
	"perde-windows/internal/profile"
	"perde-windows/internal/settings"
)

const version = "0.1.0-win"

const (
	btcAddress = "bc1qwldk2dzlvxc6xqyvtxqz6ade90srvlxkvxfazs"
	ibanNo     = "TR22 0003 2000 0000 0090 2780 07"
)

func configDir() string {
	p, _ := settings.Path()
	return filepath.Dir(p)
}
func stateDir() string  { return filepath.Join(configDir(), "state") }
func genDir() string    { return filepath.Join(configDir(), "generated") }
func profilesDir() string { return filepath.Join(configDir(), "profiles") }

func usage() {
	fmt.Print(`Perde Windows - privacy suite (Tor + DNSCrypt + WireGuard + I2P)

Usage:
  perde-win version
  perde-win status
  perde-win trial [--machine-id]
  perde-win coffee
  perde-win unlock <key|--file file|--master key>
  perde-win start|stop <tor|dnscrypt|i2p|all>
  perde-win wg up|down <profile>
  perde-win profiles
  perde-win routing apply [--global-tor|--global-wg|--per-app]
  perde-win gen-config <tor|dnscrypt|i2p>
`)
}

func coffeeAmounts() (string, string) {
	tlStr, btcStr := "—", "—"
	client := &http.Client{Timeout: 5 * time.Second}
	if resp, err := client.Get("https://api.frankfurter.app/latest?from=EUR&to=TRY"); err == nil {
		defer resp.Body.Close()
		var fx struct {
			Rates map[string]float64 `json:"rates"`
		}
		if json.NewDecoder(resp.Body).Decode(&fx) == nil && fx.Rates["TRY"] > 0 {
			tlStr = strings.Replace(fmt.Sprintf("%.2f", 10*fx.Rates["TRY"]), ".", ",", 1)
		}
	}
	if resp, err := client.Get("https://api.coinbase.com/v2/prices/BTC-EUR/buy"); err == nil {
		defer resp.Body.Close()
		var cb struct {
			Data struct {
				Amount string `json:"amount"`
			} `json:"data"`
		}
		if json.NewDecoder(resp.Body).Decode(&cb) == nil {
			if price, err := strconv.ParseFloat(cb.Data.Amount, 64); err == nil && price > 0 {
				btcStr = fmt.Sprintf("%.8f", 10/price)
			}
		}
	}
	return tlStr, btcStr
}

func coffeeText() string {
	tl, btc := coffeeAmounts()
	return fmt.Sprintf(i18n.T("coffee_body"), tl, btc, btcAddress, ibanNo)
}

func findExe(name string) string {
	exeName := name
	if !strings.HasSuffix(strings.ToLower(exeName), ".exe") {
		exeName += ".exe"
	}
	if exe, err := os.Executable(); err == nil {
		d := filepath.Dir(exe)
		for _, cand := range []string{
			filepath.Join(d, "third_party", "bin", exeName),
			filepath.Join(d, "..", "third_party", "bin", exeName),
			filepath.Join(d, "bin", exeName),
		} {
			if _, err := os.Stat(cand); err == nil {
				return cand
			}
		}
	}
	if p, err := exec.LookPath(exeName); err == nil {
		return p
	}
	if p, err := exec.LookPath(name); err == nil {
		return p
	}
	return ""
}

func portOpen(addr string) bool {
	c, err := net.DialTimeout("tcp", addr, 400*time.Millisecond)
	if err != nil {
		return false
	}
	_ = c.Close()
	return true
}

func pidPath(name string) string { return filepath.Join(stateDir(), "pids", name+".pid") }
func logPath(name string) string { return filepath.Join(stateDir(), "logs", name+".log") }

func prepareListsDir(binPath string) string {
	cands := []string{filepath.Join(filepath.Dir(filepath.Dir(binPath)), "lists")}
	if exe, err := os.Executable(); err == nil {
		d := filepath.Dir(exe)
		cands = append(cands, filepath.Join(d, "third_party", "lists"), filepath.Join(d, "..", "third_party", "lists"))
	}
	cands = append(cands, filepath.Join("third_party", "lists"))
	for _, c := range cands {
		if _, err := os.Stat(filepath.Join(c, "unified.txt")); err == nil {
			return c
		}
	}
	return ""
}

func startComponent(name string) int {
	s := settings.Load()
	var binPath, cfgPath string
	var args []string
	switch name {
	case "tor":
		binPath = findExe("tor")
		if binPath == "" {
			fmt.Fprintln(os.Stderr, "tor.exe not found (run scripts\\setup.ps1)")
			return 1
		}
		dataDir := filepath.Join(stateDir(), "tor")
		_ = os.MkdirAll(dataDir, 0o700)
		cfgPath = filepath.Join(genDir(), "torrc")
		_ = os.MkdirAll(genDir(), 0o700)
		if err := os.WriteFile(cfgPath, []byte(genconfig.TorrcFromSettings(s.Tor, dataDir)), 0o600); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		args = []string{"-f", cfgPath}
	case "dnscrypt":
		binPath = findExe("dnscrypt-proxy")
		if binPath == "" {
			fmt.Fprintln(os.Stderr, "dnscrypt-proxy.exe not found (run scripts\\setup.ps1)")
			return 1
		}
		_ = os.MkdirAll(genDir(), 0o700)
		cfgPath = filepath.Join(genDir(), "dnscrypt.toml")
		if err := os.WriteFile(cfgPath, []byte(genconfig.DnscryptTomlFromSettings(s.DNSCrypt)), 0o600); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if s.DNSCrypt.Blocklist != "" {
			listsDir := prepareListsDir(binPath)
			unified, err := os.ReadFile(filepath.Join(listsDir, "unified.txt"))
			if err != nil {
				fmt.Fprintln(os.Stderr, "blocklist missing:", err)
				return 1
			}
			combined := append([]byte{}, unified...)
			if s.DNSCrypt.Blocklist != "unified" {
				extra, err := os.ReadFile(filepath.Join(listsDir, s.DNSCrypt.Blocklist+"-extra.txt"))
				if err != nil {
					fmt.Fprintln(os.Stderr, "blocklist missing:", err)
					return 1
				}
				combined = append(combined, extra...)
			}
			_ = os.WriteFile(filepath.Join(genDir(), "blocked-names.txt"), combined, 0o600)
		}
		args = []string{"-config", cfgPath}
	case "i2p":
		binPath = findExe("i2pd")
		if binPath == "" {
			fmt.Fprintln(os.Stderr, "i2pd.exe not found (run scripts\\setup.ps1)")
			return 1
		}
		dataDir := filepath.Join(stateDir(), "i2pd")
		_ = os.MkdirAll(dataDir, 0o700)
		_ = os.MkdirAll(genDir(), 0o700)
		cfgPath = filepath.Join(genDir(), "i2pd.conf")
		if err := os.WriteFile(cfgPath, []byte(genconfig.I2PConfFromSettings(s.I2P)), 0o600); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		args = []string{"--conf=" + cfgPath, "--datadir=" + dataDir}
	default:
		fmt.Fprintln(os.Stderr, "unknown module:", name)
		return 2
	}
	_ = os.MkdirAll(filepath.Dir(pidPath(name)), 0o700)
	_ = os.MkdirAll(filepath.Dir(logPath(name)), 0o700)
	lf, err := os.OpenFile(logPath(name), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer lf.Close()
	cmd := exec.Command(binPath, args...)
	cmd.Dir = genDir()
	cmd.Stdout = lf
	cmd.Stderr = lf
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Start(); err != nil {
		fmt.Fprintln(os.Stderr, "start failed:", err)
		return 1
	}
	_ = os.WriteFile(pidPath(name), []byte(strconv.Itoa(cmd.Process.Pid)), 0o600)
	fmt.Printf(i18n.T("module_started")+"\n", name, cmd.Process.Pid)
	return 0
}

func stopComponent(name string) int {
	if data, err := os.ReadFile(pidPath(name)); err == nil {
		if pid, err := strconv.Atoi(strings.TrimSpace(string(data))); err == nil && pid > 0 {
			_ = exec.Command("taskkill", "/PID", strconv.Itoa(pid), "/T", "/F").Run()
			_ = os.Remove(pidPath(name))
		}
	}
	img := map[string]string{"tor": "tor.exe", "dnscrypt": "dnscrypt-proxy.exe", "i2p": "i2pd.exe"}[name]
	if img != "" {
		_ = exec.Command("taskkill", "/IM", img, "/F").Run()
	}
	fmt.Printf(i18n.T("module_stopped")+"\n", name)
	return 0
}

func expandModules(arg string) []string {
	switch strings.ToLower(arg) {
	case "all":
		return []string{"tor", "dnscrypt", "i2p"}
	case "tor", "dnscrypt", "i2p":
		return []string{strings.ToLower(arg)}
	}
	return nil
}

func resolveProfile(arg string) string {
	if strings.Contains(arg, "\\") || strings.HasSuffix(arg, ".conf") {
		return arg
	}
	return filepath.Join(profilesDir(), arg+".conf")
}

func firstWGProfile() (string, string) {
	s := settings.Load()
	sel := s.WG.SelectedProfile
	ps, _ := profile.List(profilesDir())
	if sel != "" {
		return sel, resolveProfile(sel)
	}
	for _, p := range ps {
		if p.Valid() && len(p.Peers) > 0 {
			ep := p.Peers[0].Endpoint
			if strings.Contains(ep, "127.0.0.1") || strings.Contains(ep, "localhost") {
				continue
			}
			return p.Name, resolveProfile(p.Name)
		}
	}
	if len(ps) > 0 {
		return ps[0].Name, resolveProfile(ps[0].Name)
	}
	return "", ""
}

func wgUpCmd(file string) int {
	wg := findExe("wireguard")
	if wg == "" {
		fmt.Fprintln(os.Stderr, "wireguard.exe not found (run scripts\\setup.ps1)")
		return 1
	}
	cmd := exec.Command(wg, "/installtunnelservice", file)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "WireGuard install failed (administrator rights required):", err)
		return 1
	}
	fmt.Println("WireGuard tunnel installed:", file)
	return 0
}

func wgDownCmd(iface string) int {
	wg := findExe("wireguard")
	if wg == "" {
		wg = "wireguard.exe"
	}
	cmd := exec.Command(wg, "/uninstalltunnelservice", iface)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "WireGuard remove failed (administrator rights required):", err)
		return 1
	}
	fmt.Println("WireGuard tunnel removed:", iface)
	return 0
}

type routingEntry struct {
	Tor     bool `json:"tor"`
	WG      bool `json:"wg"`
	I2P     bool `json:"i2p"`
	Blocked bool `json:"blocked"`
}

func loadRouting() map[string]routingEntry {
	data, err := os.ReadFile(filepath.Join(configDir(), "app-routing.json"))
	if err != nil {
		return map[string]routingEntry{}
	}
	var m map[string]routingEntry
	if json.Unmarshal(data, &m) != nil || m == nil {
		return map[string]routingEntry{}
	}
	return m
}

func routingMode() string {
	data, err := os.ReadFile(filepath.Join(configDir(), "routing-mode.json"))
	if err != nil {
		return "per-app"
	}
	var mf struct {
		Mode string `json:"mode"`
	}
	if json.Unmarshal(data, &mf) == nil {
		if mf.Mode == "global-wg" {
			return "global-wg"
		}
		if mf.Mode == "global" || mf.Mode == "global-tor" {
			return "global-tor"
		}
	}
	return "per-app"
}

func saveRoutingMode(mode string) {
	if mode == "global" {
		mode = "global-tor"
	}
	if mode != "global-tor" && mode != "global-wg" {
		mode = "per-app"
	}
	data, _ := json.MarshalIndent(map[string]string{"mode": mode}, "", "  ")
	_ = os.MkdirAll(configDir(), 0o700)
	_ = os.WriteFile(filepath.Join(configDir(), "routing-mode.json"), data, 0o600)
}

func resolveExePath(id string) string {
	name := id
	if !strings.HasSuffix(strings.ToLower(name), ".exe") {
		name += ".exe"
	}
	if p, err := exec.LookPath(name); err == nil {
		return p
	}
	roots := []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), os.Getenv("LOCALAPPDATA")}
	found := ""
	for _, root := range roots {
		if root == "" {
			continue
		}
		_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.EqualFold(d.Name(), name) {
				found = path
				return filepath.SkipAll
			}
			return nil
		})
		if found != "" {
			break
		}
	}
	return found
}

func netsh(args ...string) error {
	cmd := exec.Command("netsh", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func setSystemProxy(server string) {
	key := `HKCU\Software\Microsoft\Windows\CurrentVersion\Internet Settings`
	if server == "" {
		_ = exec.Command("reg", "add", key, "/v", "ProxyEnable", "/t", "REG_DWORD", "/d", "0", "/f").Run()
	} else {
		_ = exec.Command("reg", "add", key, "/v", "ProxyEnable", "/t", "REG_DWORD", "/d", "1", "/f").Run()
		_ = exec.Command("reg", "add", key, "/v", "ProxyServer", "/t", "REG_SZ", "/d", server, "/f").Run()
	}
}

func cmdRoutingApply(args []string) int {
	mode := routingMode()
	prev := mode
	if hasArg(args, "--global-tor") || hasArg(args, "--global") {
		mode = "global-tor"
	} else if hasArg(args, "--global-wg") {
		mode = "global-wg"
	} else if hasArg(args, "--per-app") {
		mode = "per-app"
	}
	if hasArg(args, "--global-tor") || hasArg(args, "--global-wg") || hasArg(args, "--global") || hasArg(args, "--per-app") {
		saveRoutingMode(mode)
	}
	// Eski Perde kurallarini temizle
	rulesFile := filepath.Join(stateDir(), "firewall-rules.txt")
	if data, err := os.ReadFile(rulesFile); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			if n := strings.TrimSpace(line); n != "" {
				_ = exec.Command("netsh", "advfirewall", "firewall", "delete", "rule", "name="+n).Run()
			}
		}
	}
	var newRules []string
	addBlock := func(id, prog, suffix string) {
		for _, rr := range []struct{ name, remote string }{
			{suffix, "0.0.0.0-126.255.255.255,128.0.0.0-255.255.255.255"},
			{suffix + "v6", "::/0"},
		} {
			_ = netsh("advfirewall", "firewall", "add", "rule", "name="+rr.name, "dir=out", "action=block", "program="+prog, "remoteip="+rr.remote, "profile=any", "enable=yes")
			newRules = append(newRules, rr.name)
		}
	}
	switch mode {
	case "global-tor":
		setSystemProxy("socks=127.0.0.1:9050")
		fmt.Println("Whole-system Tor proxy enabled (system proxy).")
	case "global-wg":
		setSystemProxy("")
		_, file := firstWGProfile()
		if file == "" {
			fmt.Fprintln(os.Stderr, i18n.T("wg_no_profile"))
			return 1
		}
		if rc := wgUpCmd(file); rc != 0 {
			return rc
		}
	case "per-app":
		setSystemProxy("")
		if prev == "global-wg" {
			if _, file := firstWGProfile(); file != "" {
				iface := strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
				_ = wgDownCmd(iface)
			}
		}
		routing := loadRouting()
		ids := make([]string, 0, len(routing))
		for id := range routing {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		for _, id := range ids {
			e := routing[id]
			if e.WG {
				fmt.Printf("note: per-app WG is not supported on Windows (%s); use whole-system WG\n", id)
			}
			if e.Blocked || e.Tor || e.I2P {
				prog := resolveExePath(id)
				if prog == "" {
					fmt.Printf("note: executable not found for %s, skipped\n", id)
					continue
				}
				addBlock(id, prog, "PerdeBlock-"+sanitizeID(id))
			}
		}
	default:
		setSystemProxy("")
	}
	_ = os.MkdirAll(stateDir(), 0o700)
	_ = os.WriteFile(rulesFile, []byte(strings.Join(newRules, "\n")), 0o600)
	fmt.Println("Routing applied (mode:", mode, ")")
	return 0
}

func sanitizeID(s string) string {
	r := strings.NewReplacer("\\", "-", "/", "-", ":", "-", " ", "_")
	return r.Replace(s)
}

func hasArg(args []string, want string) bool {
	for _, a := range args {
		if a == want {
			return true
		}
	}
	return false
}

func cmdStatus() int {
	st := license.Ensure()
	fmt.Println(i18n.T("status_components"))
	for _, n := range []string{"tor", "dnscrypt-proxy", "i2pd", "wireguard"} {
		p := findExe(n)
		if p == "" {
			fmt.Printf("%-16s YOK\n", n)
		} else {
			fmt.Printf("%-16s %s\n", n, p)
		}
	}
	fmt.Println(i18n.T("status_ports"))
	for _, pc := range []struct{ name, addr string }{{"Tor SOCKS", "127.0.0.1:9050"}, {"DNSCrypt", "127.0.0.1:5354"}, {"I2P HTTP proxy", "127.0.0.1:4444"}, {"I2PD console", "127.0.0.1:7070"}} {
		state := i18n.T("port_closed")
		if portOpen(pc.addr) {
			state = i18n.T("port_open")
		}
		fmt.Printf("%-12s %-18s %s\n", pc.name, pc.addr, state)
	}
	if wg := findExe("wireguard"); wg != "" {
		if out, err := exec.Command(wg, "/listtunnels").CombinedOutput(); err == nil {
			fmt.Println("WireGuard tunnels:")
			fmt.Print(string(out))
		}
	}
	fmt.Printf("Trial: expired=%v unlocked=%v daysLeft=%d\n", st.Expired, st.Unlocked, st.DaysLeft)
	return 0
}

func cmdTrial(args []string) int {
	st := license.Ensure()
	if len(args) > 0 && args[0] == "--machine-id" {
		fmt.Println(st.MachineID)
		return 0
	}
	fmt.Println(i18n.T("trial_title"))
	fmt.Printf(i18n.T("machine_id")+"\n", st.MachineID)
	fmt.Printf(i18n.T("first_seen")+"\n", time.Unix(st.FirstSeen, 0).Format("2006-01-02"))
	if st.Unlocked {
		fmt.Println(i18n.T("unlocked"))
	} else if st.Expired {
		fmt.Println(i18n.T("trial_expired_title"))
		fmt.Println(coffeeText())
	} else {
		fmt.Printf(i18n.T("trial_days_left")+"\n", st.DaysLeft)
	}
	return 0
}

func cmdUnlock(args []string) int {
	if len(args) >= 2 && args[0] == "--master" {
		ok, err := license.MasterUnlock(args[1])
		if err != nil || !ok {
			fmt.Fprintln(os.Stderr, i18n.T("unlock_invalid"), err)
			return 1
		}
		fmt.Println(i18n.T("unlock_ok"))
		return 0
	}
	var token string
	if len(args) >= 2 && args[0] == "--file" {
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, i18n.T("unlock_invalid"), err)
			return 1
		}
		token = strings.TrimSpace(string(data))
	} else if len(args) >= 1 {
		token = args[0]
	} else {
		fmt.Print(i18n.T("unlock_prompt"))
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil && strings.TrimSpace(line) == "" {
			fmt.Fprintln(os.Stderr, i18n.T("unlock_invalid"))
			return 2
		}
		token = strings.TrimSpace(line)
	}
	if token == "" {
		fmt.Fprintln(os.Stderr, i18n.T("unlock_invalid"))
		return 2
	}
	if _, err := license.SaveUnlock(token); err != nil {
		fmt.Fprintln(os.Stderr, i18n.T("unlock_invalid"), err)
		return 1
	}
	fmt.Println(i18n.T("unlock_ok"))
	return 0
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		usage()
		return
	}
	st := license.Ensure()
	switch args[0] {
	case "version", "-version", "--version", "-h", "--help", "help", "trial", "coffee", "unlock":
	default:
		if st.Expired && !st.Unlocked {
			fmt.Print(i18n.T("expired_gate"))
			fmt.Printf(i18n.T("machine_id")+"\n", st.MachineID)
			fmt.Println(i18n.T("coffee_title"))
			fmt.Println(coffeeText())
			os.Exit(3)
		}
	}
	switch args[0] {
	case "version", "-version", "--version":
		fmt.Printf("Perde Windows %s windows/%s go %s\n", version, "amd64", runtimeVersion())
	case "status":
		os.Exit(cmdStatus())
	case "trial":
		os.Exit(cmdTrial(args[1:]))
	case "coffee":
		fmt.Println(i18n.T("coffee_title"))
		fmt.Println(coffeeText())
	case "unlock":
		os.Exit(cmdUnlock(args[1:]))
	case "start", "stop":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: perde-win", args[0], "<tor|dnscrypt|i2p|all>")
			os.Exit(2)
		}
		names := expandModules(args[1])
		if names == nil {
			fmt.Fprintln(os.Stderr, "unknown module:", args[1])
			os.Exit(2)
		}
		rc := 0
		for _, n := range names {
			if args[0] == "start" {
				if r := startComponent(n); r != 0 {
					rc = r
				}
			} else {
				if r := stopComponent(n); r != 0 {
					rc = r
				}
			}
		}
		os.Exit(rc)
	case "wg":
		if len(args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: perde-win wg up|down <profile>")
			os.Exit(2)
		}
		file := resolveProfile(args[2])
		if args[1] == "up" {
			os.Exit(wgUpCmd(file))
		} else if args[1] == "down" {
			iface := strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
			os.Exit(wgDownCmd(iface))
		} else {
			fmt.Fprintln(os.Stderr, "unknown wg action:", args[1])
			os.Exit(2)
		}
	case "profiles":
		ps, err := profile.List(profilesDir())
		if err != nil {
			fmt.Fprintln(os.Stderr, "cannot list profiles:", err)
			os.Exit(1)
		}
		for _, p := range ps {
			state := "OK"
			if !p.Valid() {
				state = "INVALID: " + strings.Join(p.Validate(), "; ")
			}
			fmt.Printf("- %s [%s]\n", p.Summary(), state)
		}
	case "routing":
		if len(args) >= 2 && args[1] == "apply" {
			os.Exit(cmdRoutingApply(args[2:]))
		}
		fmt.Fprintln(os.Stderr, "usage: perde-win routing apply [--global-tor|--global-wg|--per-app]")
		os.Exit(2)
	case "gen-config":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: perde-win gen-config <tor|dnscrypt|i2p>")
			os.Exit(2)
		}
		s := settings.Load()
		switch strings.ToLower(args[1]) {
		case "tor":
			fmt.Print(genconfig.TorrcFromSettings(s.Tor, ""))
		case "dnscrypt":
			fmt.Print(genconfig.DnscryptTomlFromSettings(s.DNSCrypt))
		case "i2p":
			fmt.Print(genconfig.I2PConfFromSettings(s.I2P))
		default:
			fmt.Fprintln(os.Stderr, "unknown gen-config target:", args[1])
			os.Exit(2)
		}
	case "-h", "--help", "help":
		usage()
	default:
		fmt.Fprintln(os.Stderr, "unknown command:", args[0])
		usage()
		os.Exit(2)
	}
}

func runtimeVersion() string { return "go1.23+" }
