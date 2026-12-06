package muos

import (
	"encoding/json"
	"fmt"
	"strings"
)

// SanitizeStatus redacts PII (IP address and ROM titles) from raw /state/status.json bytes
// without stripping unknown/future fields from newer muOS releases.
func SanitizeStatus(raw []byte) ([]byte, error) {
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("decode raw status.json: %w", err)
	}
	redactStringKey(doc, "address", "192.0.2.50")

	if running, ok := doc["running"].(map[string]any); ok {
		if content, ok := running["content"].(map[string]any); ok {
			redactStringKey(content, "name", "Sample Active Game")
		}
	}
	if act, ok := doc["activity"].(map[string]any); ok {
		if top, ok := act["top"].([]any); ok {
			for i, item := range top {
				if m, ok := item.(map[string]any); ok {
					redactStringKey(m, "name", fmt.Sprintf("Sample Top Game %d", i+1))
				}
			}
		}
	}
	return marshalPretty(doc)
}

// SanitizeDetail redacts hardware serial, MAC, hostname, SSID, and LAN IPs from raw /state/detail.json bytes.
func SanitizeDetail(raw []byte) ([]byte, error) {
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("decode raw detail.json: %w", err)
	}
	if sys, ok := doc["system"].(map[string]any); ok {
		redactStringKey(sys, "serial", "0000000000000000001")
	}
	if netObj, ok := doc["network"].(map[string]any); ok {
		redactStringKey(netObj, "hostname", "muos-demo01")
		redactStringKey(netObj, "mac", "02:00:00:00:00:01")
		redactStringKey(netObj, "ip", "192.0.2.50")
		redactStringKey(netObj, "ssid", "ExampleWiFi")
		redactStringKey(netObj, "gateway", "192.0.2.1")
		redactStringKey(netObj, "dns", "192.0.2.1")
	}
	return marshalPretty(doc)
}

// SanitizeTracker redacts ROM names and paths from raw /state/tracker.json bytes while
// preserving the canonical system prefix before '/' in `key` (required by InferSystem).
func SanitizeTracker(raw []byte) ([]byte, error) {
	var list []any
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, fmt.Errorf("decode raw tracker.json: %w", err)
	}
	for i, item := range list {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		prefix := "rom"
		if k, ok := m["key"].(string); ok && strings.TrimSpace(k) != "" {
			if idx := strings.IndexByte(k, '/'); idx > 0 {
				prefix = k[:idx]
				m["key"] = fmt.Sprintf("%s/sample-game-%d.rom", prefix, i+1)
			} else {
				m["key"] = fmt.Sprintf("sample-game-%d.rom", i+1)
			}
		}
		redactStringKey(m, "name", fmt.Sprintf("Sample Game %d", i+1))
		redactStringKey(m, "path", fmt.Sprintf("/mnt/mmc/ROMS/%s/sample-game-%d.rom", prefix, i+1))
	}
	return marshalPretty(list)
}

func redactStringKey(m map[string]any, key, replacement string) {
	if v, ok := m[key].(string); ok && strings.TrimSpace(v) != "" {
		m[key] = replacement
	}
}

func marshalPretty(v any) ([]byte, error) {
	out, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}
