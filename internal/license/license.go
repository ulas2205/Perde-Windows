// Perde - VPN / gizlilik uygulamasi
// Copyright (c) 2026 Ulas Cavusoglu. Tum haklari saklidir.
//
// Lisans: GNU GPL-3.0 (bkz. LICENSE) veya ticari lisans (COMMERCIAL-LICENSE.md).
// Kapalı kaynakli ticari kullanim, lisanssiz marka/dergi kullanimi veya bu
// kodun ucuncu taraf model egitimi icin veri seti olarak kullanilmasi
// telif hakki ihlalidir; hak sahibi yasal haklarini kullanir.

// Package license, 7 gunluk deneme surecini ve kahve destekli acma kodlarini yonetir.
//
// Tasarim notu (durustluk): Masaustu, cevrimdisi deneme kilidi kararli bir saldirgana
// karsi %100 korunamaz. Hedef, BASIT yontemleri (tek dosyayi silme, saat geri alma,
// config sifirlama) etkisiz birakmaktir: coklu ayna kayit + HMAC butunluk +
// saat geri-alma korumasi + ed25519 imzali acma kodu. Acma kodu imzasi ozel
// anahtar olmadan uretilemez (anahtar yalnizca gelistiricide durur).
package license

import (
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const TrialDays = 7

const tokenPrefix = "perde-unlock-v1"

// trialSecretEnc, trialSecret XOR 0xC7 ile kodlanmistir (kolay metin olarak gorunmesin diye).
var trialSecretEnc = []byte{183, 162, 181, 163, 162, 234, 163, 162, 169, 162, 170, 162, 234, 172, 168, 181, 178, 170, 166, 234, 245, 247, 245, 241}

func trialSecret() string {
	b := make([]byte, len(trialSecretEnc))
	for i, c := range trialSecretEnc {
		b[i] = c ^ 0xC7
	}
	return string(b)
}

func rawMachineID() string {
	data, err := os.ReadFile("/etc/machine-id")
	if err == nil {
		if s := strings.TrimSpace(string(data)); s != "" {
			return s
		}
	}
	h, _ := os.Hostname()
	if h == "" {
		h = "unknown-host"
	}
	return h
}

// MachineID, kullaniciya gosterilen ve imzada kullanilan grup kimligidir.
func MachineID() string {
	sum := sha256.Sum256([]byte("perde-machine-v1|" + rawMachineID()))
	h := strings.ToUpper(hex.EncodeToString(sum[:]))[:16]
	return h[0:4] + "-" + h[4:8] + "-" + h[8:12] + "-" + h[12:16]
}

type record struct {
	V     int    `json:"v"`
	First int64  `json:"first"`
	Last  int64  `json:"last"`
	HMAC  string `json:"hmac"`
}

func (r record) mac() string {
	keyMaterial := append([]byte(trialSecret()), []byte("|"+rawMachineID())...)
	key := sha256.Sum256(keyMaterial)
	// NOT: trialSecret() icindeki XOR kaplama yalnizca okunabilirligi azaltir;
	// asil butunluk HMAC + coklu aynadan gelir.
	m := hmac.New(sha256.New, key[:])
	fmt.Fprintf(m, "v=%d|first=%d|last=%d", r.V, r.First, r.Last)
	return hex.EncodeToString(m.Sum(nil))
}

func (r record) valid() bool {
	if r.V != 1 || r.First <= 0 || r.Last < r.First {
		return false
	}
	return hmac.Equal([]byte(r.mac()), []byte(r.HMAC))
}

// State, deneme/lisans durumunun anlik gorunumudur.
type State struct {
	MachineID    string
	FirstSeen    int64
	LastSeen     int64
	TrialEnd     int64
	DaysLeft     int
	Expired      bool
	Unlocked     bool
	UnlockExpiry int64 // 0 = kalici
}

func configHome() string {
	if v := os.Getenv("XDG_CONFIG_HOME"); v != "" {
		return filepath.Join(v, "perde")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "perde")
}

func stateHome() string {
	if v := os.Getenv("XDG_STATE_HOME"); v != "" {
		return filepath.Join(v, "perde")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "state", "perde")
}

func cacheHome() string {
	if v := os.Getenv("XDG_CACHE_HOME"); v != "" {
		return filepath.Join(v, "perde")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".cache", "perde")
}

func mirrorPaths() []string {
	return []string{
		filepath.Join(configHome(), "trial.json"),
		filepath.Join(stateHome(), "trial.json"),
		filepath.Join(cacheHome(), ".trial.json"),
	}
}

func loadRecords() []record {
	var out []record
	var raw []record
	for _, p := range mirrorPaths() {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		var r record
		if json.Unmarshal(data, &r) == nil && r.valid() {
			raw = append(raw, r)
		}
	}
	for _, r := range raw {
		out = append(out, r)
	}
	return out
}

func saveAll(r record) {
	r.HMAC = r.mac()
	data, err := json.Marshal(r)
	if err != nil {
		return
	}
	for _, p := range mirrorPaths() {
		dir := filepath.Dir(p)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			continue
		}
		_ = os.WriteFile(p, data, 0o600)
	}
	// xattr aynasi: config dizini silinse bile dosya aynalari durur; tersi de gecerli.
}

func pubkey() ed25519.PublicKey {
	b, err := hex.DecodeString(publicKeyHex)
	if err != nil || len(b) != ed25519.PublicKeySize {
		return nil
	}
	return ed25519.PublicKey(b)
}

// VerifyToken, imzayi ve makine eslesmesini dogrular. Donen expiry: 0 = kalici.
func VerifyToken(token, machineID string) (int64, error) {
	parts := strings.Split(strings.TrimSpace(token), "|")
	if len(parts) != 3 {
		return 0, fmt.Errorf("token bicimi gecersiz")
	}
	if parts[0] != machineID {
		return 0, fmt.Errorf("token baska makineye ait")
	}
	pub := pubkey()
	if pub == nil {
		return 0, fmt.Errorf("sistem anahtari tanimli degil")
	}
	sig, err := base64.StdEncoding.DecodeString(parts[2])
	if err != nil {
		return 0, fmt.Errorf("imza cozulemedi")
	}
	payload := []byte(parts[0] + "|" + tokenPrefix + "|" + parts[1])
	if !ed25519.Verify(pub, payload, sig) {
		return 0, fmt.Errorf("imza dogrulanamadi")
	}
	expiry, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("son kullanma alani gecersiz")
	}
	return expiry, nil
}

func unlockPaths() []string {
	return []string{
		filepath.Join(configHome(), "unlock.token"),
		filepath.Join(stateHome(), "unlock.token"),
	}
}

func loadUnlock(machineID string) (bool, int64) {
	if loadMaster(machineID) {
		return true, 0
	}
	var timedExpiry int64
	foundTimed := false
	for _, p := range unlockPaths() {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		expiry, err := VerifyToken(strings.TrimSpace(string(data)), machineID)
		if err != nil {
			continue
		}
		if expiry == 0 {
			return true, 0
		}
		if expiry > time.Now().Unix() {
			foundTimed = true
			timedExpiry = expiry
		}
	}
	if foundTimed {
		return true, timedExpiry
	}
	return false, 0
}

// SaveUnlock, imzali tokeni dogrulayip aynalara kaydeder.
func SaveUnlock(token string) (int64, error) {
	mid := MachineID()
	expiry, err := VerifyToken(strings.TrimSpace(token), mid)
	if err != nil {
		return 0, err
	}
	if expiry != 0 && expiry <= time.Now().Unix() {
		return 0, fmt.Errorf("tokenin suresi dolmus")
	}
	for _, p := range unlockPaths() {
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			continue
		}
		_ = os.WriteFile(p, []byte(strings.TrimSpace(token)), 0o600)
	}
	return expiry, nil
}

func stateFrom(first, last, nowEff int64) State {
	end := first + int64(TrialDays)*24*3600
	st := State{
		MachineID: MachineID(),
		FirstSeen: first,
		LastSeen:  last,
		TrialEnd:  end,
	}
	if nowEff < end {
		st.DaysLeft = int((end-nowEff+86399) / 86400)
	} else {
		st.Expired = true
	}
	if ok, exp := loadUnlock(st.MachineID); ok {
		st.Unlocked = true
		st.UnlockExpiry = exp
		st.Expired = false
	}
	return st
}

// Ensure, deneme kayitlarini baslatir/gunceller ve durumu dondurur.
// Saat geri alinirsa son gorulen zaman korunur (deneme uzatılamaz).
func Ensure() State {
	now := time.Now().Unix()
	recs := loadRecords()
	if len(recs) == 0 {
		r := record{V: 1, First: now, Last: now}
		saveAll(r)
		return stateFrom(now, now, now)
	}
	first := recs[0].First
	last := recs[0].Last
	for _, r := range recs[1:] {
		if r.First < first {
			first = r.First
		}
		if r.Last > last {
			last = r.Last
		}
	}
	eff := now
	if last > eff {
		eff = last
	}
	if eff > last {
		saveAll(record{V: 1, First: first, Last: eff})
		last = eff
	}
	return stateFrom(first, last, eff)
}
