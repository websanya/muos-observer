package muos

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSanitizePreservesUnknownFieldsAndKeyPrefix(t *testing.T) {
	rawDetail := []byte(`{
		"system": {"serial": "REALSERIAL999", "device": "rg40xx-h", "future_field": "keep-me"},
		"network": {"hostname": "my-secret-host", "mac": "aa:bb:cc:dd:ee:ff", "ip": "10.9.8.7", "ssid": "HomeSecretSSID", "gateway": "10.9.8.1", "dns": "10.9.8.1"}
	}`)
	cleanDetail, err := SanitizeDetail(rawDetail)
	if err != nil {
		t.Fatalf("SanitizeDetail: %v", err)
	}
	s := string(cleanDetail)
	for _, secret := range []string{"REALSERIAL999", "my-secret-host", "aa:bb:cc:dd:ee:ff", "10.9.8.7", "HomeSecretSSID", "10.9.8.1"} {
		if strings.Contains(s, secret) {
			t.Errorf("secret %q leaked in sanitized detail.json", secret)
		}
	}
	if !strings.Contains(s, "future_field") || !strings.Contains(s, "keep-me") {
		t.Error("unknown future field was stripped by SanitizeDetail")
	}

	rawTracker := []byte(`[{
		"key": "fc/My Private ROM (USA).nes",
		"name": "My Private ROM",
		"path": "/mnt/mmc/ROMS/PersonalFolder/My Private ROM.nes",
		"system": "",
		"devices": {"rg40xx-h": 1}
	}]`)
	cleanTracker, err := SanitizeTracker(rawTracker)
	if err != nil {
		t.Fatalf("SanitizeTracker: %v", err)
	}
	ts := string(cleanTracker)
	for _, secret := range []string{"My Private ROM", "PersonalFolder"} {
		if strings.Contains(ts, secret) {
			t.Errorf("secret %q leaked in sanitized tracker.json", secret)
		}
	}
	if !strings.Contains(ts, `"key": "fc/sample-game-1.rom"`) {
		t.Errorf("expected preserved legacy prefix fc/ in key, got:\n%s", ts)
	}
	if !strings.Contains(ts, `"devices"`) {
		t.Errorf("expected unmodeled field devices to be preserved, got:\n%s", ts)
	}

	rawStatus := []byte(`{"address":"10.9.8.7","running":{"content":{"name":"Secret Game"}},"activity":{"top":[{"name":"Top Secret"}]}}`)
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
	if strings.Contains(string(cleanStatus), "Secret") {
		t.Fatalf("secret leaked in sanitized status: %s", cleanStatus)
	}
}
