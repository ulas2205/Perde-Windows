// Perde - VPN / gizlilik uygulamasi
// Copyright (c) 2026 Ulas Cavusoglu. Tum haklari saklidir.
//
// Lisans: GNU GPL-3.0 (bkz. LICENSE) veya ticari lisans (COMMERCIAL-LICENSE.md).
// Kapalı kaynakli ticari kullanim, lisanssiz marka/dergi kullanimi veya bu
// kodun ucuncu taraf model egitimi icin veri seti olarak kullanilmasi
// telif hakki ihlalidir; hak sahibi yasal haklarini kullanir.

// Package i18n, sistem diline gore arayuz metinlerini secer.
// Kaynak dil: ortam degiskenleri (LC_ALL > LC_MESSAGES > LANG > LANGUAGE).
package i18n

import (
	"os"
	"strings"
)

type Lang string

const (
	LangEN Lang = "en"
	LangTR Lang = "tr"
	LangDE Lang = "de"
)

// Current, ortam diline gore etkin dili dondurur. Bilinmeyen dillerde Ingilizceye dususur.
// PERDE_LANG (test/override) en onde gelir; sonra LC_ALL > LC_MESSAGES > LANG > LANGUAGE.
func Current() Lang {
	for _, key := range []string{"PERDE_LANG", "LC_ALL", "LC_MESSAGES", "LANG", "LANGUAGE"} {
		v := strings.TrimSpace(os.Getenv(key))
		if v == "" {
			continue
		}
		if key == "LANGUAGE" {
			// LANGUAGE, oncelikli liste olabilir (orneğin "tr:en")
			v = strings.Split(v, ":")[0]
		}
		v = strings.ToLower(v)
		if strings.HasPrefix(v, "tr") {
			return LangTR
		}
		if strings.HasPrefix(v, "de") {
			return LangDE
		}
		if strings.HasPrefix(v, "en") {
			return LangEN
		}
		return LangEN
	}
	return LangEN
}

var catalogs = map[Lang]map[string]string{
	LangEN: {
		"status_components":   "== Components ==",
		"status_ports":        "== Ports ==",
		"port_open":           "LISTENING",
		"port_closed":         "closed",
		"trial_title":         "Trial",
		"trial_days_left":     "Trial active: %d day(s) left",
		"trial_expired_title": "Trial ended",
		"first_seen":          "First run: %s",
		"machine_id":          "Machine ID: %s",
		"unlocked":            "Licensed (unlocked with coffee support)",
		"locked":              "Not licensed",
		"unlock_ok":           "Unlocked. Thank you for the coffee!",
		"unlock_prompt":       "Enter full-usage key: ",
		"unlock_invalid":      "Invalid unlock code.",
		"coffee_title":        "Perde needs a coffee",
		"coffee_body":         "Perde is free during the 7-day trial. To keep using it, support development with a coffee:\nAmount: 10 EUR ≈ ₺%s ≈ %s BTC\nBitcoin (BTC): %s\nIBAN (payments must be made in TL): %s\nThen run: perde unlock <code>\n(Your Machine ID: perde trial)",
		"expired_gate":        "Trial expired. Perde is locked.\n\n",
		"module_started":      "%s started (pid %d)",
		"module_stopped":      "%s stopped",
		"already_running":     "%s: already running (pid %d)",
		"tor_for_dnscrypt":    "tor: started for dnscrypt (pid %d)",
		"mode_global":         "Mode: whole-system Tor",
		"mode_per_app":        "Mode: selected apps via Tor",
		"mode_global_wg":      "Mode: whole-system WireGuard",
		"routing_wg_ok":       "Whole-system WireGuard applied and verified (permanent).",
		"wg_no_profile":       "No WireGuard profile found.",
		"notify_tor_down":     "%s: Tor connection lost",
		"notify_wg_down":      "%s: WireGuard connection lost",
		"notify_i2p_down":     "%s: I2P connection lost",
		"notify_global_tor":   "Whole-system Tor connection lost",
		"notify_global_wg":    "Whole-system WireGuard connection lost",
		"scope_ready":         "%s: scope ready (%s), migrated processes: %d",
		"firewall_backup":     "Firewall backup:",
		"routing_global_ok":   "Global routing applied and verified (permanent).",
		"routing_perapp_ok":   "Routing applied and verified (permanent).",
		"health_failed":       "health check failed, rolling back...",
		"health_line":         "health: tor=%v dns=%v rule=%v",
		"firewall_applied":    "Firewall applied.",
		"firewall_flushed":    "Firewall tables deleted.",
		"watch_started":       "Perde watch started (Ctrl-C to stop)",
		"watch_stopped":       "Perde watch stopped",
		"no_tor_apps":         "No Tor apps; removing firewall...",
	},
	LangTR: {
		"status_components":   "== Bileşenler ==",
		"status_ports":        "== Portlar ==",
		"port_open":           "DİNLİYOR",
		"port_closed":         "kapalı",
		"trial_title":         "Deneme süresi",
		"trial_days_left":     "Deneme süresi aktif: %d gün kaldı",
		"trial_expired_title": "Deneme süresi doldu",
		"first_seen":          "İlk çalışma: %s",
		"machine_id":          "Makine kimliği: %s",
		"unlocked":            "Lisanslı (kahve desteği ile açıldı)",
		"locked":              "Lisanssız",
		"unlock_ok":           "Açıldı. Kahve için teşekkürler!",
		"unlock_prompt":       "Tam kullanım anahtarını girin: ",
		"unlock_invalid":      "Geçersiz açma kodu.",
		"coffee_title":        "Perde bir kahveyi hak etti",
		"coffee_body":         "Perde 7 günlük deneme süresince ücretsizdir. Kullanmaya devam etmek için gelişime bir kahveyle destek ol:\nTutar: 10 EUR ≈ ₺%s ≈ %s BTC\nBitcoin (BTC): %s\nIBAN (ödeme TL olarak şarttır): %s\nSonra: perde unlock <kod>\n(Makine kimliği için: perde trial)",
		"expired_gate":        "Deneme süresi doldu. Perde kilitli.\n\n",
		"module_started":      "%s başlatıldı (pid %d)",
		"module_stopped":      "%s durduruldu",
		"already_running":     "%s: zaten çalışıyor (pid %d)",
		"tor_for_dnscrypt":    "tor: dnscrypt için başlatıldı (pid %d)",
		"mode_global":         "Mod: tüm sistem Tor",
		"mode_per_app":        "Mod: seçili uygulamalar Tor",
		"mode_global_wg":      "Mod: tüm sistem WireGuard",
		"routing_wg_ok":       "Tüm sistem WireGuard uygulandı ve doğrulandı (kalıcı).",
		"wg_no_profile":       "WireGuard profili bulunamadı.",
		"notify_tor_down":     "%s: Tor bağlantısı koptu",
		"notify_wg_down":      "%s: WireGuard bağlantısı koptu",
		"notify_i2p_down":     "%s: I2P bağlantısı koptu",
		"notify_global_tor":   "Tüm sistem Tor bağlantısı koptu",
		"notify_global_wg":    "Tüm sistem WireGuard bağlantısı koptu",
		"scope_ready":         "%s: scope hazır (%s), taşınan süreç: %d",
		"firewall_backup":     "Firewall yedeği:",
		"routing_global_ok":   "Global routing uygulandı ve doğrulandı (kalıcı).",
		"routing_perapp_ok":   "Routing uygulandı ve doğrulandı (kalıcı).",
		"health_failed":       "sağlık kontrolü başarısız, geri alınıyor...",
		"health_line":         "sağlık: tor=%v dns=%v kural=%v",
		"firewall_applied":    "Firewall uygulandı.",
		"firewall_flushed":    "Firewall tabloları silindi.",
		"watch_started":       "Perde watch başladı (kapatmak için Ctrl-C)",
		"watch_stopped":       "Perde watch durdu",
		"no_tor_apps":         "Tor uygulaması yok; firewall kaldırılıyor...",
	},
	LangDE: {
		"status_components":   "== Komponenten ==",
		"status_ports":        "== Ports ==",
		"port_open":           "LAUSCHT",
		"port_closed":         "geschlossen",
		"trial_title":         "Testzeitraum",
		"trial_days_left":     "Test aktiv: noch %d Tag(e)",
		"trial_expired_title": "Testzeitraum beendet",
		"first_seen":          "Erster Start: %s",
		"machine_id":          "Maschinen-ID: %s",
		"unlocked":            "Lizenziert (mit Kaffee-Unterstützung freigeschaltet)",
		"locked":              "Nicht lizenziert",
		"unlock_ok":           "Freigeschaltet. Danke für den Kaffee!",
		"unlock_prompt":       "Schlüssel für die Vollnutzung eingeben: ",
		"unlock_invalid":      "Ungültiger Entsperrcode.",
		"coffee_title":        "Perde hat einen Kaffee verdient",
		"coffee_body":         "Perde ist während der 7-tägigen Testphase kostenlos. Unterstütze die Entwicklung mit einem Kaffee:\nBetrag: 10 EUR ≈ ₺%s ≈ %s BTC\nBitcoin (BTC): %s\nIBAN (Zahlung muss in TL erfolgen): %s\nDanach ausführen: perde unlock <code>\n(Maschinen-ID: perde trial)",
		"expired_gate":        "Testzeitraum beendet. Perde ist gesperrt.\n\n",
		"module_started":      "%s gestartet (pid %d)",
		"module_stopped":      "%s gestoppt",
		"already_running":     "%s: läuft bereits (pid %d)",
		"tor_for_dnscrypt":    "tor: für dnscrypt gestartet (pid %d)",
		"mode_global":         "Modus: Gesamtsystem-Tor",
		"mode_per_app":        "Modus: ausgewählte Apps über Tor",
		"mode_global_wg":      "Modus: Gesamtsystem WireGuard",
		"routing_wg_ok":       "Gesamtsystem-WireGuard angewendet und geprüft (dauerhaft).",
		"wg_no_profile":       "Kein WireGuard-Profil gefunden.",
		"notify_tor_down":     "%s: Tor-Verbindung verloren",
		"notify_wg_down":      "%s: WireGuard-Verbindung verloren",
		"notify_i2p_down":     "%s: I2P-Verbindung verloren",
		"notify_global_tor":   "Gesamtsystem-Tor-Verbindung verloren",
		"notify_global_wg":    "Gesamtsystem-WireGuard-Verbindung verloren",
		"scope_ready":         "%s: Scope bereit (%s), verschobene Prozesse: %d",
		"firewall_backup":     "Firewall-Sicherung:",
		"routing_global_ok":   "Globales Routing angewendet und geprüft (dauerhaft).",
		"routing_perapp_ok":   "Routing angewendet und geprüft (dauerhaft).",
		"health_failed":       "Zustandsprüfung fehlgeschlagen, wird zurückgesetzt...",
		"health_line":         "Zustand: tor=%v dns=%v Regel=%v",
		"firewall_applied":    "Firewall angewendet.",
		"firewall_flushed":    "Firewall-Tabellen gelöscht.",
		"watch_started":       "Perde-Watch gestartet (Strg+C zum Stoppen)",
		"watch_stopped":       "Perde-Watch gestoppt",
		"no_tor_apps":         "Keine Tor-Apps; Firewall wird entfernt...",
	},
}

// T, anahtarin etkin dildeki metnini dondurur (yoksa Ingilizceye, o da yoksa anahtara duser).
func T(key string) string {
	lang := Current()
	if v, ok := catalogs[lang][key]; ok {
		return v
	}
	if v, ok := catalogs[LangEN][key]; ok {
		return v
	}
	return key
}
