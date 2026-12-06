package dashboards_test

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/websanya/muos-observer/internal/model"
	"github.com/websanya/muos-observer/internal/sink/httpserver"
)

type zabbixExport struct {
	ZabbixExport struct {
		Version        string `yaml:"version"`
		TemplateGroups []struct {
			UUID string `yaml:"uuid"`
			Name string `yaml:"name"`
		} `yaml:"template_groups"`
		Templates []struct {
			UUID      string `yaml:"uuid"`
			Template  string `yaml:"template"`
			Valuemaps []struct {
				UUID string `yaml:"uuid"`
				Name string `yaml:"name"`
			} `yaml:"valuemaps"`
			Items          []zabbixItem `yaml:"items"`
			DiscoveryRules []struct {
				UUID              string         `yaml:"uuid"`
				Key               string         `yaml:"key"`
				Preprocessing     []zabbixPre    `yaml:"preprocessing"`
				ItemPrototypes    []zabbixItem   `yaml:"item_prototypes"`
				TriggerPrototypes []zabbixTrig   `yaml:"trigger_prototypes"`
			} `yaml:"discovery_rules"`
		} `yaml:"templates"`
	} `yaml:"zabbix_export"`
}

type zabbixItem struct {
	UUID          string       `yaml:"uuid"`
	Name          string       `yaml:"name"`
	Key           string       `yaml:"key"`
	ValueType     string       `yaml:"value_type"`
	Preprocessing []zabbixPre  `yaml:"preprocessing"`
	Triggers      []zabbixTrig `yaml:"triggers"`
}

type zabbixPre struct {
	Type         string   `yaml:"type"`
	Parameters   []string `yaml:"parameters"`
	ErrorHandler string   `yaml:"error_handler"`
}

type zabbixTrig struct {
	UUID       string `yaml:"uuid"`
	Name       string `yaml:"name"`
	Expression string `yaml:"expression"`
}

var hexUUIDRe = regexp.MustCompile(`^[0-9a-f]{32}$`)

func sampleFleetJSONMap(t *testing.T) map[string]any {
	t.Helper()
	i0, i1, i85, i4085 := 0, 1, 85, 4085
	i64 := int64(1200)
	f1, f49 := 1.5, 49.9
	str := "sample"

	snap := model.FleetSnapshot{
		SchemaVersion: 1,
		At:            1796376080,
		Observer:      model.ObserverInfo{OK: 1, Version: "0.1.0"},
		LLDDevices:    []model.LLDDevice{{ID: "rg40xxh", Name: "Anbernic RG40XX H", Model: "rg40xx-h"}},
		Devices: map[string]model.DeviceSnapshot{
			"rg40xxh": {
				ID:               "rg40xxh",
				Name:             "Anbernic RG40XX H",
				Model:            "rg40xx-h",
				Online:           1,
				Valid:            1,
				SourceClockValid: 1,
				ClockSkewS:       &i64,
				FreshnessLimitS:  180,
				SourceAt:         &i64,
				LastSeenAt:       &i64,
				Site:             "home",
				LastSite:         "home",
				Error:            &str,
				Values: model.DeviceValues{
					OSVersion:             &str,
					BatteryPercent:        &i85,
					BatteryVoltageMV:      &i4085,
					BatteryCharging:       &i0,
					PowerOffDeltaPct:      &i1,
					PowerOffDurationS:     &i64,
					SleepDrainRatePctPerH: &f1,
					PlayDrainRatePctPerH:  &f1,
					UptimeS:               &i64,
					CPUTempC:              &f49,
					CPUFreqKHz:            &i64,
					MemUsedPercent:        &f49,
					Load1:                 &f1,
					WiFiSignalDBM:         &i85,
					WiFiFreqMHz:           &i4085,
					Playing:               &i1,
					ActiveGame:            &str,
					ActiveSystem:          &str,
					ActiveCore:            &str,
				},
				Integrity: &model.IntegritySnapshot{PassedCount: 7, TotalCount: 11},
				Activity:  &model.ActivitySummary{Titles: 81, Launches: 280, TotalTimeS: 325144},
			},
		},
	}

	raw, err := json.Marshal(snap)
	if err != nil {
		t.Fatalf("marshal sample snapshot: %v", err)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal sample snapshot: %v", err)
	}
	return out
}

func resolveSimpleJSONPath(root map[string]any, path string) bool {
	p := strings.TrimPrefix(path, "$.")
	p = strings.ReplaceAll(p, "['{#DEVICE_ID}']", ".rg40xxh")
	parts := strings.Split(p, ".")
	var cur any = root
	for _, part := range parts {
		m, ok := cur.(map[string]any)
		if !ok {
			return false
		}
		next, exists := m[part]
		if !exists {
			return false
		}
		cur = next
	}
	return true
}

func TestZabbixTemplateAndGrafanaDashboardContract(t *testing.T) {
	// 1. Validate Zabbix Template YAML
	zRaw, err := os.ReadFile("zabbix-template-muos-observer.yaml")
	if err != nil {
		t.Fatalf("read zabbix template: %v", err)
	}
	var ze zabbixExport
	if err := yaml.Unmarshal(zRaw, &ze); err != nil {
		t.Fatalf("unmarshal zabbix template: %v", err)
	}
	if ze.ZabbixExport.Version != "7.0" {
		t.Fatalf("expected Zabbix export version 7.0, got %q", ze.ZabbixExport.Version)
	}
	if len(ze.ZabbixExport.Templates) != 1 {
		t.Fatalf("expected 1 template, got %d", len(ze.ZabbixExport.Templates))
	}

	seenUUIDs := make(map[string]string)
	checkUUID := func(label, u string) {
		if !hexUUIDRe.MatchString(u) {
			t.Errorf("invalid uuid %q for %s", u, label)
		}
		if prev, dup := seenUUIDs[u]; dup {
			t.Errorf("duplicate uuid %q between %s and %s", u, prev, label)
		}
		seenUUIDs[u] = label
	}

	sample := sampleFleetJSONMap(t)
	protoNames := make(map[string]bool)

	for _, g := range ze.ZabbixExport.TemplateGroups {
		checkUUID("group:"+g.Name, g.UUID)
	}
	tpl := ze.ZabbixExport.Templates[0]
	checkUUID("template:"+tpl.Template, tpl.UUID)
	for _, vm := range tpl.Valuemaps {
		checkUUID("valuemap:"+vm.Name, vm.UUID)
	}
	for _, it := range tpl.Items {
		checkUUID("item:"+it.Key, it.UUID)
		for _, tr := range it.Triggers {
			checkUUID("trigger:"+tr.Name, tr.UUID)
		}
		for _, pre := range it.Preprocessing {
			if pre.Type == "JSONPATH" && len(pre.Parameters) > 0 {
				if !resolveSimpleJSONPath(sample, pre.Parameters[0]) {
					t.Errorf("item %q JSONPath %q does not match model.FleetSnapshot", it.Key, pre.Parameters[0])
				}
			}
		}
	}
	for _, dr := range tpl.DiscoveryRules {
		checkUUID("lld:"+dr.Key, dr.UUID)
		for _, pre := range dr.Preprocessing {
			if pre.Type == "JSONPATH" && len(pre.Parameters) > 0 {
				if !resolveSimpleJSONPath(sample, pre.Parameters[0]) {
					t.Errorf("lld %q JSONPath %q does not match model.FleetSnapshot", dr.Key, pre.Parameters[0])
				}
			}
		}
		for _, it := range dr.ItemPrototypes {
			checkUUID("proto:"+it.Key, it.UUID)
			protoNames[it.Name] = true
			for _, pre := range it.Preprocessing {
				if pre.Type == "JSONPATH" && len(pre.Parameters) > 0 {
					if !resolveSimpleJSONPath(sample, pre.Parameters[0]) {
						t.Errorf("prototype %q JSONPath %q does not match model.FleetSnapshot", it.Key, pre.Parameters[0])
					}
					if pre.ErrorHandler != "DISCARD_VALUE" {
						t.Errorf("prototype %q JSONPATH must set error_handler: DISCARD_VALUE", it.Key)
					}
				}
				if pre.Type == "MATCHES_REGEX" && len(pre.Parameters) > 0 {
					if _, err := regexp.Compile(pre.Parameters[0]); err != nil {
						t.Errorf("prototype %q invalid regex %q: %v", it.Key, pre.Parameters[0], err)
					}
					if pre.ErrorHandler != "DISCARD_VALUE" {
						t.Errorf("prototype %q MATCHES_REGEX must set error_handler: DISCARD_VALUE", it.Key)
					}
				}
			}
		}
		for _, tr := range dr.TriggerPrototypes {
			checkUUID("trigproto:"+tr.Name, tr.UUID)
		}
	}

	// 2. Validate Grafana Dashboard JSON and cross-check Zabbix item references
	gRaw, err := os.ReadFile("grafana-muos-observer.json")
	if err != nil {
		t.Fatalf("read grafana dashboard: %v", err)
	}
	var dash struct {
		UID    string `json:"uid"`
		Title  string `json:"title"`
		Panels []struct {
			ID      int    `json:"id"`
			Type    string `json:"type"`
			Title   string `json:"title"`
			GridPos struct {
				X int `json:"x"`
				Y int `json:"y"`
				W int `json:"w"`
				H int `json:"h"`
			} `json:"gridPos"`
			Targets []struct {
				Item *struct {
					Filter string `json:"filter"`
				} `json:"item"`
			} `json:"targets"`
		} `json:"panels"`
	}
	if err := json.Unmarshal(gRaw, &dash); err != nil {
		t.Fatalf("unmarshal grafana dashboard: %v", err)
	}
	if dash.UID == "" || dash.Title == "" || len(dash.Panels) == 0 {
		t.Fatalf("grafana dashboard missing uid/title/panels")
	}

	seenPanelIDs := make(map[int]bool)
	for _, p := range dash.Panels {
		if seenPanelIDs[p.ID] {
			t.Errorf("duplicate grafana panel id %d", p.ID)
		}
		seenPanelIDs[p.ID] = true
		if p.GridPos.X < 0 || p.GridPos.W <= 0 || p.GridPos.X+p.GridPos.W > 24 || p.GridPos.H <= 0 {
			t.Errorf("panel %d (%q) invalid gridPos: %+v", p.ID, p.Title, p.GridPos)
		}
		for _, tgt := range p.Targets {
			if tgt.Item != nil && strings.HasPrefix(tgt.Item.Filter, "$device_name: ") {
				wantProto := strings.Replace(tgt.Item.Filter, "$device_name", "{#DEVICE_NAME}", 1)
				if !protoNames[wantProto] {
					t.Errorf("grafana panel %q references Zabbix item %q, not found in template prototypes", p.Title, wantProto)
				}
			}
		}
	}
}

func TestPrometheusGrafanaDashboardContract(t *testing.T) {
	raw, err := os.ReadFile("grafana-prometheus-only.json")
	if err != nil {
		t.Fatalf("read prometheus grafana dashboard: %v", err)
	}
	var dash struct {
		UID    string `json:"uid"`
		Title  string `json:"title"`
		Panels []struct {
			ID      int    `json:"id"`
			Title   string `json:"title"`
			GridPos struct {
				X int `json:"x"`
				Y int `json:"y"`
				W int `json:"w"`
				H int `json:"h"`
			} `json:"gridPos"`
			Targets []struct {
				Expr string `json:"expr"`
			} `json:"targets"`
		} `json:"panels"`
	}
	if err := json.Unmarshal(raw, &dash); err != nil {
		t.Fatalf("unmarshal prometheus dashboard: %v", err)
	}
	if dash.UID == "" || dash.Title == "" || len(dash.Panels) == 0 {
		t.Fatal("prometheus dashboard missing uid/title/panels")
	}

	// Render metrics from a fully populated snapshot and collect every exported metric name.
	bat, chg, playing, wifi := 80, 0, 1, -45
	temp, memPct, sleepRate := 48.0, 25.0, 0.4
	up, skew, seen := int64(600), int64(0), int64(1796376080)
	exported := httpserver.RenderPrometheusMetrics(model.FleetSnapshot{
		SchemaVersion: 1, At: seen, Observer: model.ObserverInfo{OK: 1, Version: "1.1.0"},
		Devices: map[string]model.DeviceSnapshot{
			"rg40xxh": {
				ID: "rg40xxh", Name: "RG40XX H", Model: "rg40xx-h",
				Online: 1, Valid: 1, SourceClockValid: 1, ClockSkewS: &skew, LastSeenAt: &seen, Site: "home",
				Values: model.DeviceValues{
					BatteryPercent: &bat, BatteryCharging: &chg, Playing: &playing,
					CPUTempC: &temp, MemUsedPercent: &memPct, UptimeS: &up,
					WiFiSignalDBM: &wifi, SleepDrainRatePctPerH: &sleepRate,
				},
				Activity: &model.ActivitySummary{
					Titles: 5, Launches: 10, TotalTimeS: 3600,
					PlaytimeBySys: map[string]int64{"Nintendo Game Boy Advance": 3600},
				},
			},
		},
	})

	metricRe := regexp.MustCompile(`muos_[a-z0-9_]+`)
	seenIDs := make(map[int]bool)
	for _, p := range dash.Panels {
		if seenIDs[p.ID] {
			t.Errorf("duplicate panel id %d", p.ID)
		}
		seenIDs[p.ID] = true
		if p.GridPos.X < 0 || p.GridPos.W <= 0 || p.GridPos.X+p.GridPos.W > 24 || p.GridPos.H <= 0 {
			t.Errorf("panel %d (%q) invalid gridPos: %+v", p.ID, p.Title, p.GridPos)
		}
		for _, tgt := range p.Targets {
			for _, metric := range metricRe.FindAllString(tgt.Expr, -1) {
				if !strings.Contains(exported, "# TYPE "+metric+" ") {
					t.Errorf("panel %q references PromQL metric %q not exported by RenderPrometheusMetrics", p.Title, metric)
				}
			}
		}
	}
}
