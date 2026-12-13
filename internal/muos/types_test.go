package muos

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/websanya/muos-observer/internal/config"
)

func TestParseStatusIdleAndPlaying(t *testing.T) {
	idleRaw, err := os.ReadFile(filepath.Join("..", "..", "testdata", "andromeda", "status_idle.json"))
	if err != nil {
		t.Fatalf("read status_idle.json: %v", err)
	}
	idle, err := ParseStatus(idleRaw)
	if err != nil {
		t.Fatalf("parse status_idle.json: %v", err)
	}
	if idle.Device.Name != "Anbernic RG40-H" || idle.Running.Content != nil {
		t.Fatalf("unexpected idle status: %+v", idle)
	}

	playRaw, err := os.ReadFile(filepath.Join("..", "..", "testdata", "andromeda", "status_playing.json"))
	if err != nil {
		t.Fatalf("read status_playing.json: %v", err)
	}
	play, err := ParseStatus(playRaw)
	if err != nil {
		t.Fatalf("parse status_playing.json: %v", err)
	}
	if play.Running.Process != "retroarch" || play.Running.Content == nil {
		t.Fatalf("expected active running content, got %+v", play.Running)
	}
	if play.Running.Content.Name != "Sample Andromeda (USA)" || play.Running.Content.Core != "fceumm_libretro.so" {
		t.Fatalf("unexpected running content: %+v", play.Running.Content)
	}
}

func TestParseRejectsForeignJSON(t *testing.T) {
	if _, err := ParseStatus([]byte(`{"status":"ok","service":"router"}`)); err == nil {
		t.Fatal("expected ParseStatus to reject foreign JSON")
	}
	if _, err := ParseDetail([]byte(`{"hello":"world"}`)); err == nil {
		t.Fatal("expected ParseDetail to reject foreign JSON")
	}
}

func TestParseDetailAndIdentity(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "testdata", "andromeda", "detail.json"))
	if err != nil {
		t.Fatalf("read detail.json: %v", err)
	}
	detail, err := ParseDetail(raw)
	if err != nil {
		t.Fatalf("parse detail.json: %v", err)
	}
	if len(detail.Runtime.Load) != 3 || float64(detail.Runtime.Load[0]) != 2.57 {
		t.Fatalf("unexpected loadavg: %+v", detail.Runtime.Load)
	}
	temp := detail.TempCelsius()
	if temp == nil || *temp < 49.9 || *temp > 50.0 {
		t.Fatalf("unexpected temperature: %v", temp)
	}
	passed, total := detail.Integrity.IntegrityCounts()
	if passed != 7 || total != 11 {
		t.Fatalf("expected integrity 7/11, got %d/%d", passed, total)
	}
	if !detail.MatchesIdentity(config.IdentityConfig{
		Serial: "0000000000000000001",
		MAC:    "02:00:00:00:00:01",
	}) {
		t.Fatal("expected identity match")
	}
	if detail.MatchesIdentity(config.IdentityConfig{Serial: "wrong"}) {
		t.Fatal("expected identity mismatch for wrong serial")
	}
}

func TestParseTracker(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "testdata", "andromeda", "tracker.json"))
	if err != nil {
		t.Fatalf("read tracker.json: %v", err)
	}
	entries, err := ParseTracker(raw)
	if err != nil {
		t.Fatalf("parse tracker.json: %v", err)
	}
	if len(entries) != 3 {
		t.Fatalf("expected 3 tracker entries, got %d", len(entries))
	}
	if got := InferSystem(entries[0]); got != "FC" {
		t.Fatalf("expected inferred system FC, got %q", got)
	}
	if got := ResolveSystem(entries[0], true, nil); got != "Nintendo NES - Famicom" {
		t.Fatalf("expected normalized legacy system 'Nintendo NES - Famicom', got %q", got)
	}
	if got := ResolveSystem(entries[0], false, nil); got != "FC" {
		t.Fatalf("expected raw inferred system FC when normalization disabled, got %q", got)
	}
	if got := ResolveSystem(entries[0], true, map[string]string{"fc": "NES"}); got != "NES" {
		t.Fatalf("expected user alias override 'NES', got %q", got)
	}
	if got := ResolveSystem(entries[1], true, map[string]string{"Nintendo NES - Famicom": "NES"}); got != "NES" {
		t.Fatalf("expected user alias override on explicit Andromeda system, got %q", got)
	}
	if got := InferSystem(entries[1]); got != "Nintendo NES - Famicom" {
		t.Fatalf("expected explicit system, got %q", got)
	}
	if len(entries[1].Sessions) != 2 || entries[1].Sessions[0].Runtime != "pickles" {
		t.Fatalf("unexpected sessions: %+v", entries[1].Sessions)
	}
}

func TestParseTemperatureContract(t *testing.T) {
	int64Ptr := func(v int64) *int64 { return &v }
	makeDetail := func(raw *int64) *DetailPayload {
		return &DetailPayload{Runtime: &DetailRuntime{Temperature: raw}}
	}

	// Valid H700 millidegrees: 42500 -> 42.5 C
	r := makeDetail(int64Ptr(42500)).ParseTemperature()
	if !r.TempValid || r.TempC == nil || *r.TempC != 42.5 || r.TempUnit != TempUnitMillidegreesC || r.RawTemp == nil || *r.RawTemp != 42500 || r.Warning != "" {
		t.Fatalf("expected valid 42.5 C, got %+v", r)
	}

	// Raw degrees (45 -> would be 0.045 C if blindly divided) -> invalid + nil + warning
	r = makeDetail(int64Ptr(45)).ParseTemperature()
	if r.TempValid || r.TempC != nil || r.TempUnit != TempUnitUnknown || r.Warning == "" || r.RawTemp == nil || *r.RawTemp != 45 {
		t.Fatalf("expected invalid/nil for raw degrees 45, got %+v", r)
	}

	// Microdegrees (45000000 -> 45000 C) -> invalid + nil + warning
	r = makeDetail(int64Ptr(45000000)).ParseTemperature()
	if r.TempValid || r.TempC != nil || r.TempUnit != TempUnitUnknown || r.Warning == "" {
		t.Fatalf("expected invalid/nil for microdegrees 45000000, got %+v", r)
	}

	// Zero edge case -> invalid + nil + warning
	r = makeDetail(int64Ptr(0)).ParseTemperature()
	if r.TempValid || r.TempC != nil || r.TempUnit != TempUnitUnknown || r.Warning == "" {
		t.Fatalf("expected invalid/nil for raw 0, got %+v", r)
	}

	// Negative sub-zero within physical range (-5000 -> -5.0 C) -> valid
	r = makeDetail(int64Ptr(-5000)).ParseTemperature()
	if !r.TempValid || r.TempC == nil || *r.TempC != -5.0 || r.TempUnit != TempUnitMillidegreesC {
		t.Fatalf("expected valid -5.0 C, got %+v", r)
	}

	// Negative unscaled degrees (-10) -> invalid + nil
	r = makeDetail(int64Ptr(-10)).ParseTemperature()
	if r.TempValid || r.TempC != nil || r.TempUnit != TempUnitUnknown || r.Warning == "" {
		t.Fatalf("expected invalid/nil for raw -10, got %+v", r)
	}

	// Below minimum physical bound (-25000 -> -25 C) -> invalid + nil
	r = makeDetail(int64Ptr(-25000)).ParseTemperature()
	if r.TempValid || r.TempC != nil || r.TempUnit != TempUnitUnknown || r.Warning == "" {
		t.Fatalf("expected invalid/nil for -25000, got %+v", r)
	}

	// Above maximum physical bound (135000 -> 135 C) -> invalid + nil
	r = makeDetail(int64Ptr(135000)).ParseTemperature()
	if r.TempValid || r.TempC != nil || r.TempUnit != TempUnitUnknown || r.Warning == "" {
		t.Fatalf("expected invalid/nil for 135000, got %+v", r)
	}

	// Missing temperature -> nil, invalid, no warning
	r = makeDetail(nil).ParseTemperature()
	if r.TempValid || r.TempC != nil || r.RawTemp != nil || r.TempUnit != TempUnitUnknown {
		t.Fatalf("expected missing reading, got %+v", r)
	}
}
