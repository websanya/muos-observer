package muos

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSanitizeStrictAllowlistPreservesStructureAndRedactsUnknownStrings(t *testing.T) {
	rawDetail := []byte(`{
		"system": {
			"serial": "REALSERIAL999",
			"device": "rg40xx-h",
			"version": "2606.0_ANDROMEDA",
			"future_field": "CANARY-SECRET-FUTURE-STRING",
			"future_num": 42
		},
		"runtime": {
			"temperature": 49900,
			"load": ["2.57", "1.80", "1.10"],
			"nested_future": {"future_id": "CANARY-NESTED-FIELD", "tags": ["CANARY-ARRAY-FIELD"]}
		},
		"network": {
			"hostname": "my-secret-host",
			"mac": "aa:bb:cc:dd:ee:ff",
			"bssid": "11:22:33:44:55:66",
			"ip": "10.9.8.7",
			"ssid": "HomeSecretSSID",
			"gateway": "10.9.8.1",
			"dns": "10.9.8.1",
			"extra_net_field": "CANARY-NET-FIELD"
		}
	}`)
	cleanDetail, err := SanitizeDetail(rawDetail)
	if err != nil {
		t.Fatalf("SanitizeDetail: %v", err)
	}
	s := string(cleanDetail)
	for _, secret := range []string{
		"REALSERIAL999",
		"my-secret-host",
		"aa:bb:cc:dd:ee:ff",
		"11:22:33:44:55:66",
		"10.9.8.7",
		"HomeSecretSSID",
		"10.9.8.1",
		"CANARY-SECRET-FUTURE-STRING",
		"CANARY-NESTED-FIELD",
		"CANARY-ARRAY-FIELD",
		"CANARY-NET-FIELD",
	} {
		if strings.Contains(s, secret) {
			t.Errorf("secret %q leaked in sanitized detail.json:\n%s", secret, s)
		}
	}

	var parsedDetail map[string]any
	if err := json.Unmarshal(cleanDetail, &parsedDetail); err != nil {
		t.Fatalf("unmarshal sanitized detail: %v", err)
	}
	sys := parsedDetail["system"].(map[string]any)
	if sys["device"] != "rg40xx-h" || sys["version"] != "2606.0_ANDROMEDA" {
		t.Errorf("safe telemetry fields should be preserved: %+v", sys)
	}
	if sys["future_field"] != RedactedUnknownString {
		t.Errorf("expected future_field=%q, got %v", RedactedUnknownString, sys["future_field"])
	}
	if sys["future_num"] != float64(42) {
		t.Errorf("expected numeric future_num=42 preserved, got %v", sys["future_num"])
	}
	rt := parsedDetail["runtime"].(map[string]any)
	load := rt["load"].([]any)
	if load[0] != "2.57" {
		t.Errorf("expected numeric runtime.load string preserved, got %v", load[0])
	}

	rawTracker := []byte(`[{
		"key": "fc/My Private ROM (USA).nes",
		"name": "My Private ROM",
		"path": "/mnt/mmc/ROMS/PersonalFolder/My Private ROM.nes",
		"system": "",
		"last_core": "fceumm_libretro.so",
		"future_note": "CANARY-TRACKER-SECRET",
		"devices": {"rg40xx-h": 1}
	}]`)
	cleanTracker, err := SanitizeTracker(rawTracker)
	if err != nil {
		t.Fatalf("SanitizeTracker: %v", err)
	}
	ts := string(cleanTracker)
	for _, secret := range []string{"My Private ROM", "PersonalFolder", "CANARY-TRACKER-SECRET"} {
		if strings.Contains(ts, secret) {
			t.Errorf("secret %q leaked in sanitized tracker.json:\n%s", secret, ts)
		}
	}
	if !strings.Contains(ts, `"key": "fc/sample-game-1.rom"`) {
		t.Errorf("expected preserved legacy prefix fc/ in key, got:\n%s", ts)
	}
	if !strings.Contains(ts, `"devices"`) || !strings.Contains(ts, `"future_note": "<redacted-unknown-string>"`) {
		t.Errorf("expected unmodeled structure preserved with redacted unknown string, got:\n%s", ts)
	}

	rawStatus := []byte(`{
		"address": "10.9.8.7",
		"device": {"name": "Anbernic RG40-H", "version": "2606.0_ANDROMEDA"},
		"running": {"process": "retroarch", "content": {"name": "Secret Game", "system": "Nintendo NES - Famicom", "core": "fceumm_libretro.so"}},
		"activity": {"top": [{"name": "Top Secret"}]},
		"future_user_email": "CANARY-STATUS-EMAIL@example.org"
	}`)
	cleanStatus, err := SanitizeStatus(rawStatus)
	if err != nil {
		t.Fatalf("SanitizeStatus: %v", err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(cleanStatus, &parsed); err != nil {
		t.Fatalf("unmarshal sanitized status: %v", err)
	}
	if parsed["address"] != "192.0.2.50" {
		t.Fatalf("expected redacted address, got %v", parsed["address"])
	}
	if parsed["future_user_email"] != RedactedUnknownString {
		t.Fatalf("expected unknown status field redacted, got %v", parsed["future_user_email"])
	}
	for _, secret := range []string{"Secret", "CANARY-STATUS-EMAIL", "10.9.8.7"} {
		if strings.Contains(string(cleanStatus), secret) {
			t.Fatalf("secret %q leaked in sanitized status:\n%s", secret, cleanStatus)
		}
	}
}
