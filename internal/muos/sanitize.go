package muos

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

const RedactedUnknownString = "<redacted-unknown-string>"

var statusSafeStringPaths = map[string]bool{
	"clock":                  true,
	"day":                    true,
	"zone":                   true,
	"boot":                   true,
	"device.name":            true,
	"device.version":         true,
	"device.build":           true,
	"device.kernel":          true,
	"device.screen":          true,
	"running.process":        true,
	"running.module":         true,
	"running.content.system": true,
	"running.content.core":   true,
	"storage[].label":        true,
	"storage[].mount":        true,
}

var statusPIIPlaceholders = map[string]string{
	"address":              "192.0.2.50",
	"running.content.name": "Sample Active Game",
}

var detailSafeStringPaths = map[string]bool{
	"system.version":         true,
	"system.build":           true,
	"system.device":          true,
	"system.kernel":          true,
	"system.arch":            true,
	"system.display":         true,
	"processor.cpu":          true,
	"processor.gpu":          true,
	"processor.governor":     true,
	"processor.gpu_governor": true,
	"battery.status":         true,
	"battery.health":         true,
	"frontend.theme":         true,
	"frontend.language":      true,
	"frontend.zone":          true,
	"storage[].label":        true,
	"storage[].mount":        true,
}

var detailPIIPlaceholders = map[string]string{
	"system.serial":    "0000000000000000001",
	"network.hostname": "muos-demo01",
	"network.mac":      "02:00:00:00:00:01",
	"network.bssid":    "02:00:00:00:00:02",
	"network.ip":       "192.0.2.50",
	"network.ssid":     "ExampleWiFi",
	"network.gateway":  "192.0.2.1",
	"network.dns":      "192.0.2.1",
}

var trackerSafeStringPaths = map[string]bool{
	"system":               true,
	"last_core":            true,
	"last_device":          true,
	"last_mode":            true,
	"last_runtime":         true,
	"sessions[].core":      true,
	"sessions[].runtime":   true,
	"sessions[].device":    true,
	"sessions[].mode":      true,
	"sessions[].governor":  true,
	"sessions[].ended":     true,
}

// SanitizeStatus redacts PII and any unknown future string fields from raw /state/status.json bytes
// using a strict allowlist so JSON structure and types are preserved without leaking unexpected PII.
func SanitizeStatus(raw []byte) ([]byte, error) {
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("decode raw status.json: %w", err)
	}
	sanitizeMap(doc, "", statusSafeStringPaths, statusPIIPlaceholders, func(path string, val string, idx int) (string, bool) {
		if path == "activity.top[].name" {
			return fmt.Sprintf("Sample Top Game %d", idx+1), true
		}
		return "", false
	})
	return marshalPretty(doc)
}

// SanitizeDetail redacts hardware serial, MAC, hostname, SSID, LAN IPs, and any unknown future
// string fields from raw /state/detail.json bytes using a strict allowlist.
func SanitizeDetail(raw []byte) ([]byte, error) {
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("decode raw detail.json: %w", err)
	}
	sanitizeMap(doc, "", detailSafeStringPaths, detailPIIPlaceholders, func(path string, val string, _ int) (string, bool) {
		if path == "runtime.load[]" {
			if _, err := strconv.ParseFloat(strings.TrimSpace(val), 64); err == nil {
				return val, true
			}
		}
		return "", false
	})
	return marshalPretty(doc)
}

// SanitizeTracker redacts ROM names, paths, and any unknown future string fields from raw /state/tracker.json
// bytes while preserving the canonical system prefix before '/' in `key` (required by InferSystem).
func SanitizeTracker(raw []byte) ([]byte, error) {
	var list []any
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, fmt.Errorf("decode raw tracker.json: %w", err)
	}
	for i, item := range list {
		m, ok := item.(map[string]any)
		if !ok {
			if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
				list[i] = RedactedUnknownString
			}
			continue
		}
		prefix := "rom"
		if k, ok := m["key"].(string); ok && strings.TrimSpace(k) != "" {
			if idx := strings.IndexByte(k, '/'); idx > 0 {
				rawPrefix := strings.TrimSpace(k[:idx])
				if isSafeSystemPrefix(rawPrefix) {
					prefix = rawPrefix
				}
				m["key"] = fmt.Sprintf("%s/sample-game-%d.rom", prefix, i+1)
			} else {
				m["key"] = fmt.Sprintf("sample-game-%d.rom", i+1)
			}
		}
		gameIdx := i + 1
		sanitizeMap(m, "", trackerSafeStringPaths, nil, func(path string, _ string, _ int) (string, bool) {
			switch path {
			case "key":
				if k, ok := m["key"].(string); ok {
					return k, true
				}
			case "name":
				return fmt.Sprintf("Sample Game %d", gameIdx), true
			case "path":
				return fmt.Sprintf("/mnt/mmc/ROMS/%s/sample-game-%d.rom", prefix, gameIdx), true
			}
			return "", false
		})
	}
	return marshalPretty(list)
}

type customStringRule func(path string, val string, arrayIdx int) (string, bool)

func sanitizeMap(m map[string]any, prefix string, allow map[string]bool, placeholders map[string]string, custom customStringRule) {
	for k, v := range m {
		path := k
		if prefix != "" {
			path = prefix + "." + k
		}
		m[k] = sanitizeValue(v, path, 0, allow, placeholders, custom)
	}
}

func sanitizeValue(v any, path string, arrayIdx int, allow map[string]bool, placeholders map[string]string, custom customStringRule) any {
	switch tv := v.(type) {
	case map[string]any:
		sanitizeMap(tv, path, allow, placeholders, custom)
		return tv
	case []any:
		elemPath := path + "[]"
		for i, elem := range tv {
			tv[i] = sanitizeValue(elem, elemPath, i, allow, placeholders, custom)
		}
		return tv
	case string:
		if strings.TrimSpace(tv) == "" {
			return tv
		}
		if custom != nil {
			if repl, handled := custom(path, tv, arrayIdx); handled {
				return repl
			}
		}
		if repl, isPII := placeholders[path]; isPII {
			return repl
		}
		if allow[path] {
			return tv
		}
		return RedactedUnknownString
	default:
		// Numbers, booleans, and nulls preserve their structure and types.
		return v
	}
}

func isSafeSystemPrefix(s string) bool {
	if s == "" || len(s) > 32 {
		return false
	}
	for _, r := range s {
		ok := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_'
		if !ok {
			return false
		}
	}
	return true
}

func marshalPretty(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
