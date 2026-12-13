package muos

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/websanya/muos-observer/internal/config"
)

// FlexFloat decodes JSON numbers or numeric strings (e.g. runtime.load: ["2.57", ...]).
type FlexFloat float64

func (f *FlexFloat) UnmarshalJSON(b []byte) error {
	s := strings.TrimSpace(string(b))
	if s == "" || s == "null" {
		return nil
	}
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		unq, err := strconv.Unquote(s)
		if err != nil {
			return err
		}
		v, err := strconv.ParseFloat(strings.TrimSpace(unq), 64)
		if err != nil {
			return err
		}
		*f = FlexFloat(v)
		return nil
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return err
	}
	*f = FlexFloat(v)
	return nil
}

// StatusPayload mirrors GET /state/status.json on muOS Andromeda (2606.0+).
type StatusPayload struct {
	Clock    string          `json:"clock"`
	Day      string          `json:"day"`
	Zone     string          `json:"zone"`
	Epoch    int64           `json:"epoch"`
	Uptime   *int64          `json:"uptime"`
	Boot     string          `json:"boot"`
	Address  string          `json:"address"`
	Device   *StatusDevice   `json:"device"`
	Battery  *StatusBattery  `json:"battery"`
	Running  *StatusRunning  `json:"running"`
	Storage  []StorageEntry  `json:"storage"`
	Activity *StatusActivity `json:"activity"`
}

type StatusDevice struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Build   string `json:"build"`
	Kernel  string `json:"kernel"`
	Screen  string `json:"screen"`
}

type StatusBattery struct {
	Capacity *int `json:"capacity"`
	Voltage  *int `json:"voltage"`
	Charging *int `json:"charging"`
}

type StatusRunning struct {
	Process string          `json:"process"`
	Module  string          `json:"module"`
	Elapsed *int64          `json:"elapsed"`
	Content *RunningContent `json:"content"`
}

type RunningContent struct {
	Name   string `json:"name"`
	System string `json:"system"`
	Core   string `json:"core"`
}

type StorageEntry struct {
	Label string `json:"label"`
	Mount string `json:"mount"`
	Total int64  `json:"total"`
	Used  int64  `json:"used"`
}

type StatusActivity struct {
	Titles    int               `json:"titles"`
	Launches  int               `json:"launches"`
	TotalTime int64             `json:"total_time"`
	Top       []ActivityTopItem `json:"top"`
}

type ActivityTopItem struct {
	Name     string `json:"name"`
	Time     int64  `json:"time"`
	Launches int    `json:"launches"`
}

// DetailPayload mirrors GET /state/detail.json on muOS Andromeda (2606.0+).
type DetailPayload struct {
	System    *DetailSystem    `json:"system"`
	Processor *DetailProcessor `json:"processor"`
	Battery   *DetailBattery   `json:"battery"`
	Network   *DetailNetwork   `json:"network"`
	Integrity *DetailIntegrity `json:"integrity"`
	Frontend  *DetailFrontend  `json:"frontend"`
	Epoch     int64            `json:"epoch"`
	Runtime   *DetailRuntime   `json:"runtime"`
	Power     *DetailPower     `json:"power"`
	Traffic   *DetailTraffic   `json:"traffic"`
	Storage   []StorageEntry   `json:"storage"`
}

type DetailSystem struct {
	Version string `json:"version"`
	Build   string `json:"build"`
	Device  string `json:"device"`
	Serial  string `json:"serial"`
	Kernel  string `json:"kernel"`
	Arch    string `json:"arch"`
	Display string `json:"display"`
}

type DetailProcessor struct {
	CPU         string `json:"cpu"`
	Cores       int    `json:"cores"`
	CPUMin      int64  `json:"cpu_min"`
	CPUMax      int64  `json:"cpu_max"`
	GPU         string `json:"gpu"`
	GPUMin      int64  `json:"gpu_min"`
	GPUMax      int64  `json:"gpu_max"`
	Speed       *int64 `json:"speed"`
	Governor    string `json:"governor"`
	GPUSpeed    *int64 `json:"gpu_speed"`
	GPUGovernor string `json:"gpu_governor"`
}

type DetailBattery struct {
	Design   *int   `json:"design"`
	Capacity *int   `json:"capacity"`
	Voltage  *int   `json:"voltage"`
	Charging *int   `json:"charging"`
	Status   string `json:"status"`
	Health   string `json:"health"`
}

type DetailNetwork struct {
	Hostname  string `json:"hostname"`
	MAC       string `json:"mac"`
	Connected bool   `json:"connected"`
	IP        string `json:"ip"`
	SSID      string `json:"ssid"`
	Signal    *int   `json:"signal"`
	Frequency *int   `json:"frequency"`
	Gateway   string `json:"gateway"`
	DNS       string `json:"dns"`
}

type DetailIntegrity struct {
	Signature     bool `json:"signature"`
	Provenance    bool `json:"provenance"`
	Scripts       bool `json:"scripts"`
	Frontend      bool `json:"frontend"`
	Device        bool `json:"device"`
	Kernel        bool `json:"kernel"`
	Modules       bool `json:"modules"`
	DTB           bool `json:"dtb"`
	Ramdisk       bool `json:"ramdisk"`
	Bootloader    bool `json:"bootloader"`
	BootResources bool `json:"boot_resources"`
}

type DetailFrontend struct {
	Theme    string `json:"theme"`
	Language string `json:"language"`
	Zone     string `json:"zone"`
}

type DetailRuntime struct {
	Uptime      *int64        `json:"uptime"`
	Load        []FlexFloat   `json:"load"`
	Tasks       *int          `json:"tasks"`
	Memory      *DetailMemory `json:"memory"`
	Swap        *DetailSwap   `json:"swap"`
	Temperature *int64        `json:"temperature"` // millidegrees C
}

type DetailMemory struct {
	Total     int64 `json:"total"`     // KiB
	Available int64 `json:"available"` // KiB
}

type DetailSwap struct {
	Total int64 `json:"total"` // KiB
	Free  int64 `json:"free"`  // KiB
}

type DetailPower struct {
	LastCharged   *int64 `json:"last_charged"`
	TimeOnBattery *int64 `json:"time_on_battery"`
	Unplug        *int   `json:"unplug"`
	Shutdown      *int   `json:"shutdown"`
	Boot          *int   `json:"boot"`
	OffDuration   *int64 `json:"off_duration"`
	OffDelta      *int   `json:"off_delta"`
}

type DetailTraffic struct {
	RX *int64 `json:"rx"`
	TX *int64 `json:"tx"`
}

// TrackerEntry mirrors an element of GET /state/tracker.json on muOS Andromeda.
type TrackerEntry struct {
	Version        int                      `json:"version"`
	Key            string                   `json:"key"`
	Path           string                   `json:"path"`
	Name           string                   `json:"name"`
	System         string                   `json:"system"`
	Launches       int                      `json:"launches"`
	TotalTime      int64                    `json:"total_time"`
	FirstPlayed    int64                    `json:"first_played"`
	LastPlayed     int64                    `json:"last_played"`
	LastSession    int64                    `json:"last_session"`
	LongestSession int64                    `json:"longest_session"`
	LastCore       string                   `json:"last_core"`
	LastDevice     string                   `json:"last_device"`
	LastMode       string                   `json:"last_mode"`
	LastRuntime    string                   `json:"last_runtime"`
	Sessions       []TrackerSession         `json:"sessions"`
	Runtimes       map[string]TrackerMetric `json:"runtimes"`
	Cores          map[string]TrackerMetric `json:"cores"`
}

type TrackerMetric struct {
	Launches int   `json:"launches"`
	Time     int64 `json:"time"`
}

type TrackerSession struct {
	Start       int64    `json:"start"`
	Length      int64    `json:"length"`
	Core        string   `json:"core"`
	Runtime     string   `json:"runtime"`
	Device      string   `json:"device"`
	Mode        string   `json:"mode"`
	Battery     *int     `json:"battery"`
	Temperature *float64 `json:"temperature"`
	Governor    string   `json:"governor"`
	Suspends    int      `json:"suspends"`
	Ended       string   `json:"ended"`
	Exit        *int     `json:"exit"`
}

// ParseStatus decodes and validates /state/status.json.
func ParseStatus(raw []byte) (*StatusPayload, error) {
	var p StatusPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, fmt.Errorf("decode status.json: %w", err)
	}
	if p.Device == nil || strings.TrimSpace(p.Device.Name) == "" || p.Battery == nil || p.Running == nil {
		return nil, errors.New("status.json missing required muOS fields (device/battery/running)")
	}
	return &p, nil
}

// ParseDetail decodes and validates /state/detail.json.
func ParseDetail(raw []byte) (*DetailPayload, error) {
	var p DetailPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, fmt.Errorf("decode detail.json: %w", err)
	}
	if p.System == nil || strings.TrimSpace(p.System.Device) == "" || p.Network == nil {
		return nil, errors.New("detail.json missing required muOS fields (system/network)")
	}
	return &p, nil
}

// ParseTracker decodes and validates /state/tracker.json.
func ParseTracker(raw []byte) ([]TrackerEntry, error) {
	var entries []TrackerEntry
	if err := json.Unmarshal(raw, &entries); err != nil {
		return nil, fmt.Errorf("decode tracker.json: %w", err)
	}
	return entries, nil
}

// MatchesIdentity verifies all non-empty configured identity constraints against detail.json.
func (d *DetailPayload) MatchesIdentity(id config.IdentityConfig) bool {
	if !id.HasConstraint() {
		return true
	}
	if d == nil || d.System == nil || d.Network == nil {
		return false
	}
	if id.Serial != "" && !strings.EqualFold(strings.TrimSpace(d.System.Serial), strings.TrimSpace(id.Serial)) {
		return false
	}
	if id.MAC != "" && !strings.EqualFold(strings.TrimSpace(d.Network.MAC), strings.TrimSpace(id.MAC)) {
		return false
	}
	if id.Hostname != "" && !strings.EqualFold(strings.TrimSpace(d.Network.Hostname), strings.TrimSpace(id.Hostname)) {
		return false
	}
	if id.Device != "" && !strings.EqualFold(strings.TrimSpace(d.System.Device), strings.TrimSpace(id.Device)) {
		return false
	}
	return true
}

const (
	TempUnitMillidegreesC = "millidegrees_c"
	TempUnitUnknown       = "unknown"
	TempMinValidC         = -20.0
	TempMaxValidC         = 130.0
)

// TempReading is the typed contract for runtime.temperature parsing.
// It records the raw integer value, normalized Celsius (only when valid), unit, and validity.
type TempReading struct {
	RawTemp   *int64   `json:"raw_temp"`
	TempC     *float64 `json:"temp_c"`
	TempUnit  string   `json:"temp_unit"`
	TempValid bool     `json:"temp_valid"`
	Warning   string   `json:"warning,omitempty"`
}

// ParseTemperature validates runtime.temperature against the muOS millidegrees C contract
// and plausible physical SoC bounds [-20 C, 130 C]. It never blindly auto-divides unknown scales.
func (d *DetailPayload) ParseTemperature() TempReading {
	if d == nil || d.Runtime == nil || d.Runtime.Temperature == nil {
		return TempReading{
			TempUnit:  TempUnitUnknown,
			TempValid: false,
		}
	}
	raw := *d.Runtime.Temperature
	rawCopy := raw
	res := TempReading{
		RawTemp:   &rawCopy,
		TempUnit:  TempUnitUnknown,
		TempValid: false,
	}

	if raw == 0 {
		res.Warning = "raw runtime.temperature is 0 (sensor unavailable or uninitialized)"
		return res
	}
	if raw > -1000 && raw < 1000 {
		res.Warning = fmt.Sprintf("raw runtime.temperature=%d is below millidegree scale (likely unscaled degrees or decidegrees); refusing to guess unit", raw)
		return res
	}

	c := float64(raw) / 1000.0
	if c < TempMinValidC || c > TempMaxValidC {
		res.Warning = fmt.Sprintf("raw runtime.temperature=%d yields %.3f C, outside plausible SoC range [%.0f C, %.0f C]", raw, c, TempMinValidC, TempMaxValidC)
		return res
	}

	res.TempC = &c
	res.TempUnit = TempUnitMillidegreesC
	res.TempValid = true
	return res
}

// TempCelsius converts runtime.temperature from millidegrees C to degrees C when valid,
// or returns nil if missing, unscaled, or outside plausible physical SoC bounds.
func (d *DetailPayload) TempCelsius() *float64 {
	return d.ParseTemperature().TempC
}

// IntegrityCounts returns (passed, total) across the 11 boolean integrity checks.
func (i *DetailIntegrity) IntegrityCounts() (int, int) {
	if i == nil {
		return 0, 0
	}
	flags := []bool{
		i.Signature, i.Provenance, i.Scripts, i.Frontend, i.Device,
		i.Kernel, i.Modules, i.DTB, i.Ramdisk, i.Bootloader, i.BootResources,
	}
	passed := 0
	for _, f := range flags {
		if f {
			passed++
		}
	}
	return passed, len(flags)
}

// DefaultLegacySystemAliases maps common muOS ROM folder prefixes (used by legacy
// pre-Andromeda tracker entries with empty `system`) to canonical Andromeda display names.
var DefaultLegacySystemAliases = map[string]string{
	"FC":      "Nintendo NES - Famicom",
	"NES":     "Nintendo NES - Famicom",
	"SFC":     "Nintendo SNES - SFC",
	"SNES":    "Nintendo SNES - SFC",
	"GB":      "Nintendo Game Boy",
	"GBC":     "Nintendo Game Boy Color",
	"GBA":     "Nintendo Game Boy Advance",
	"N64":     "Nintendo 64",
	"NDS":     "Nintendo DS",
	"MD":      "Sega Mega Drive - Genesis",
	"GENESIS": "Sega Mega Drive - Genesis",
	"MDCD":    "Sega Mega-CD - Sega CD",
	"SEGA32X": "Sega 32X",
	"SMS":     "Sega Master System",
	"GG":      "Sega Game Gear",
	"DC":      "Sega Dreamcast",
	"PS":      "Sony PlayStation",
	"PSX":     "Sony PlayStation",
	"PSP":     "Sony PlayStation Portable",
	"PCE":     "NEC PC Engine",
	"PCECD":   "NEC PC Engine CD",
	"NGP":     "SNK Neo Geo Pocket",
	"NGPC":    "SNK Neo Geo Pocket Color",
	"NEOGEO":  "SNK Neo Geo",
	"ARCADE":  "Arcade",
	"FBNEO":   "Arcade",
	"MAME":    "Arcade",
	"VARCADE": "Arcade",
	"DOS":     "DOS",
	"DOOM":    "Doom",
	"PORTS":   "Ports",
	"SCUMMVM": "ScummVM",
	"PICO8":   "PICO-8",
	"PICO-8":  "PICO-8",
}

// InferSystem returns the explicit Andromeda system label when populated,
// falling back to the canonical prefix in tracker entry key (e.g. "fc/..." -> "FC").
func InferSystem(entry TrackerEntry) string {
	if s := strings.TrimSpace(entry.System); s != "" {
		return s
	}
	if idx := strings.IndexByte(entry.Key, '/'); idx > 0 {
		return strings.ToUpper(strings.TrimSpace(entry.Key[:idx]))
	}
	return "UNKNOWN"
}

// ResolveSystem resolves a tracker entry's display system name using optional built-in
// legacy prefix normalization and user-defined case-insensitive system_aliases.
func ResolveSystem(entry TrackerEntry, normalizeLegacy bool, userAliases map[string]string) string {
	return NormalizeSystemName(InferSystem(entry), normalizeLegacy, userAliases)
}

// NormalizeSystemName applies user aliases (highest priority, case-insensitive) and,
// if enabled, built-in DefaultLegacySystemAliases.
func NormalizeSystemName(raw string, normalizeLegacy bool, userAliases map[string]string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "UNKNOWN"
	}
	for k, v := range userAliases {
		if strings.EqualFold(strings.TrimSpace(k), trimmed) {
			if mapped := strings.TrimSpace(v); mapped != "" {
				return mapped
			}
		}
	}
	if normalizeLegacy {
		if mapped, ok := DefaultLegacySystemAliases[strings.ToUpper(trimmed)]; ok {
			return mapped
		}
	}
	return trimmed
}

// NormalizeLiveGameKey builds a stable key for matching live running.content values.
func NormalizeLiveGameKey(system, name string) string {
	s := strings.ToLower(strings.TrimSpace(system))
	n := strings.ToLower(strings.TrimSpace(name))
	if s == "" {
		return n
	}
	return s + "/" + n
}
