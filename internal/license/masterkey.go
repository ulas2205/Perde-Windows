// Perde - VPN / gizlilik uygulamasi
// Copyright (c) 2026 Ulas Cavusoglu. Tum haklari saklidir.
//
// Lisans: GNU GPL-3.0 (bkz. LICENSE) veya ticari lisans (COMMERCIAL-LICENSE.md).
// Kapalı kaynakli ticari kullanim, lisanssiz marka/dergi kullanimi veya bu
// kodun ucuncu taraf model egitimi icin veri seti olarak kullanilmasi
// telif hakki ihlalidir; hak sahibi yasal haklarini kullanir.

package license

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// masterKeyHashHex, gelistiricinin belirleyecegi master anahtarin SHA-256 (hex) karsiligidir.
// Bos ise master acma devre disi. Anahtarin kendisi kodda/repoda ASLA yer almaz;
// yalnizca hash'i gomulur (bkz. tools/genunlock -hashmaster).
const masterKeyHashHex = "c9141bd43855356af29c46b2442afcf60159676185eba1f87a4c291b45ecda4d" // gelistiricinin belirledigi master anahtarin SHA-256 karsiligi

func masterMAC(machineID string) string {
	keyMaterial := append([]byte(trialSecret()), []byte("|"+rawMachineID())...)
	key := sha256.Sum256(keyMaterial)
	m := hmac.New(sha256.New, key[:])
	fmt.Fprintf(m, "perde-master-v1|%s|%s", machineID, strings.ToLower(strings.TrimSpace(masterKeyHashHex)))
	return hex.EncodeToString(m.Sum(nil))
}

type masterRecord struct {
	Kind string `json:"kind"`
	MAC  string `json:"mac"`
}

func saveMasterRecord() error {
	rec := masterRecord{Kind: "master", MAC: masterMAC(MachineID())}
	data, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	var lastErr error
	for _, p := range unlockPaths() {
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			lastErr = err
			continue
		}
		if err := os.WriteFile(p, data, 0o600); err != nil {
			lastErr = err
		}
	}
	return lastErr
}

func loadMaster(machineID string) bool {
	if len(strings.TrimSpace(masterKeyHashHex)) != 64 {
		return false
	}
	want := masterMAC(machineID)
	for _, p := range unlockPaths() {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		var rec masterRecord
		if json.Unmarshal(data, &rec) == nil && rec.Kind == "master" && hmac.Equal([]byte(rec.MAC), []byte(want)) {
			return true
		}
	}
	return false
}

// MasterUnlock, gelistirici master anahtari dogrular ve bu makinede kalici acmayi kaydeder.
func MasterUnlock(candidate string) (bool, error) {
	want := strings.ToLower(strings.TrimSpace(masterKeyHashHex))
	if len(want) != 64 {
		return false, fmt.Errorf("master anahtar tanimlanmamis")
	}
	sum := sha256.Sum256([]byte(strings.TrimSpace(candidate)))
	got := hex.EncodeToString(sum[:])
	if !hmac.Equal([]byte(got), []byte(want)) {
		return false, fmt.Errorf("master anahtar eslesmiyor")
	}
	if err := saveMasterRecord(); err != nil {
		return false, err
	}
	return true, nil
}
