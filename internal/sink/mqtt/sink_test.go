package mqtt

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/websanya/muos-observer/internal/config"
	"github.com/websanya/muos-observer/internal/model"
)

type recordedPublish struct {
	topic   string
	payload string
	retain  bool
}

type mockBroker struct {
	ln net.Listener

	mu          sync.Mutex
	connects    int
	willTopic   string
	willPayload string
	subscribes  []string
	publishes   []recordedPublish
	conns       []net.Conn
}

func newMockBroker(t *testing.T) *mockBroker {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen mock broker: %v", err)
	}
	b := &mockBroker{ln: ln}
	go b.acceptLoop()
	t.Cleanup(func() {
		_ = ln.Close()
		b.mu.Lock()
		for _, c := range b.conns {
			_ = c.Close()
		}
		b.mu.Unlock()
	})
	return b
}

func (b *mockBroker) addr() string {
	return "tcp://" + b.ln.Addr().String()
}

func (b *mockBroker) acceptLoop() {
	for {
		c, err := b.ln.Accept()
		if err != nil {
			return
		}
		b.mu.Lock()
		b.conns = append(b.conns, c)
		b.mu.Unlock()
		go b.handleConn(c)
	}
}

func (b *mockBroker) handleConn(c net.Conn) {
	defer func() { _ = c.Close() }()
	r := bufio.NewReader(c)
	for {
		pt, fl, body, err := readPacket(r, 256<<10)
		if err != nil {
			return
		}
		switch pt {
		case pktConnect:
			b.parseConnect(body)
			_, _ = c.Write([]byte{pktConnack << 4, 2, 0, 0})
		case pktSubscribe:
			if len(body) >= 4 {
				pid := binary.BigEndian.Uint16(body[0:2])
				tLen := int(binary.BigEndian.Uint16(body[2:4]))
				if len(body) >= 4+tLen {
					topic := string(body[4 : 4+tLen])
					b.mu.Lock()
					b.subscribes = append(b.subscribes, topic)
					b.mu.Unlock()
				}
				var ack [5]byte
				ack[0] = pktSuback << 4
				ack[1] = 3
				binary.BigEndian.PutUint16(ack[2:4], pid)
				ack[4] = 1
				_, _ = c.Write(ack[:])
			}
		case pktPublish:
			topic, pid, payload, perr := parsePublishBody(fl, body)
			if perr != nil {
				return
			}
			b.mu.Lock()
			b.publishes = append(b.publishes, recordedPublish{
				topic:   topic,
				payload: string(payload),
				retain:  (fl & 0x01) != 0,
			})
			b.mu.Unlock()
			if ((fl >> 1) & 0x03) == 1 {
				_, _ = c.Write(encodePuback(pid))
			}
		case pktPingreq:
			_, _ = c.Write([]byte{pktPingresp << 4, 0})
		case pktDisconnect:
			return
		}
	}
}

func (b *mockBroker) parseConnect(body []byte) {
	// Skip protocol name + level
	if len(body) < 10 {
		return
	}
	pLen := int(binary.BigEndian.Uint16(body[0:2]))
	pos := 2 + pLen + 1 // + level
	flags := body[pos]
	pos += 3 // flags + keepalive
	readStr := func() string {
		if len(body) < pos+2 {
			return ""
		}
		n := int(binary.BigEndian.Uint16(body[pos : pos+2]))
		pos += 2
		if len(body) < pos+n {
			return ""
		}
		s := string(body[pos : pos+n])
		pos += n
		return s
	}
	_ = readStr() // clientID
	var wt, wp string
	if (flags & 0x04) != 0 {
		wt = readStr()
		wp = readStr()
	}
	b.mu.Lock()
	b.connects++
	b.willTopic = wt
	b.willPayload = wp
	b.mu.Unlock()
}

func (b *mockBroker) sendBirth(topic, payload string) {
	pkt := encodePublish(topic, []byte(payload), 0, false, 0)
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, c := range b.conns {
		_, _ = c.Write(pkt)
	}
}

func (b *mockBroker) waitForPublish(t *testing.T, match func(recordedPublish) bool) recordedPublish {
	return b.waitForPublishFrom(t, 0, match)
}

func (b *mockBroker) waitForPublishFrom(t *testing.T, startIdx int, match func(recordedPublish) bool) recordedPublish {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		b.mu.Lock()
		var snapshot []recordedPublish
		if startIdx < len(b.publishes) {
			snapshot = append([]recordedPublish(nil), b.publishes[startIdx:]...)
		}
		b.mu.Unlock()
		for _, p := range snapshot {
			if match(p) {
				return p
			}
		}
		time.Sleep(15 * time.Millisecond)
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	t.Fatalf("timed out waiting for MQTT publish (from idx %d); recorded=%+v", startIdx, b.publishes)
	return recordedPublish{}
}

func TestMQTTHomeAssistantDiscoveryTwoTierAvailabilityAndBirthRepublish(t *testing.T) {
	broker := newMockBroker(t)

	cfg := config.MQTTConfig{
		Enabled:          true,
		Broker:           broker.addr(),
		ClientID:         "muos-observer-test",
		DiscoveryPrefix:  "homeassistant",
		TopicPrefix:      "muos_observer",
		Keepalive:        config.Duration{Duration: 30 * time.Second},
		ConnectTimeout:   config.Duration{Duration: 2 * time.Second},
		ExpireAfter:      config.Duration{Duration: 300 * time.Second},
		PublishGameTitle: false,
	}
	devices := []config.DeviceConfig{
		{
			ID:    "rg40xxh",
			Name:  "Anbernic RG40XX H",
			Model: "rg40xx-h",
			Identity: config.IdentityConfig{
				Serial: "SECRET-RAW-SERIAL-999",
			},
		},
	}

	sink, err := newWithBackoff(cfg, devices, nil, 50*time.Millisecond)
	if err != nil {
		t.Fatalf("mqtt.newWithBackoff: %v", err)
	}

	bat, chg := 82, 0
	temp, sleepRate := 44.5, 0.39
	seen, sessDur := int64(1800000000), int64(900)
	game, ip, ssid := "Secret Game Title", "192.168.99.50", "PrivateHomeSSID"

	snap := model.FleetSnapshot{
		SchemaVersion: 1,
		At:            seen,
		Observer:      model.ObserverInfo{OK: 1, Version: "1.3.0"},
		Devices: map[string]model.DeviceSnapshot{
			"rg40xxh": {
				ID:         "rg40xxh",
				Name:       "Anbernic RG40XX H",
				Model:      "rg40xx-h",
				Online:     1,
				Valid:      1,
				LastSeenAt: &seen,
				Values: model.DeviceValues{
					BatteryPercent:         &bat,
					BatteryCharging:        &chg,
					CPUTempC:               &temp,
					ActiveSessionDurationS: &sessDur,
					SleepDrainRatePctPerH:  &sleepRate,
					ActiveGame:             &game,
					DeviceIP:               &ip,
					WiFiSSID:               &ssid,
				},
			},
		},
	}

	if err := sink.PublishSnapshot(context.Background(), snap); err != nil {
		t.Fatalf("PublishSnapshot: %v", err)
	}

	// Verify observer LWT & online status
	broker.waitForPublish(t, func(p recordedPublish) bool {
		return p.topic == "muos_observer/status" && p.payload == "online" && p.retain
	})
	broker.mu.Lock()
	if broker.willTopic != "muos_observer/status" || broker.willPayload != "offline" {
		t.Fatalf("unexpected LWT: topic=%q payload=%q", broker.willTopic, broker.willPayload)
	}
	broker.mu.Unlock()

	// Verify discovery configs for battery (with expire_after) and last_overnight_sleep_drain (WITHOUT expire_after)
	batCfgPub := broker.waitForPublish(t, func(p recordedPublish) bool {
		return strings.HasSuffix(p.topic, "/battery/config") && p.retain && p.payload != ""
	})
	var batCfg map[string]any
	if err := json.Unmarshal([]byte(batCfgPub.payload), &batCfg); err != nil {
		t.Fatalf("unmarshal battery discovery: %v", err)
	}
	if batCfg["expire_after"] != float64(300) || batCfg["availability_topic"] != "muos_observer/status" {
		t.Fatalf("unexpected battery discovery config: %+v", batCfg)
	}

	sleepCfgPub := broker.waitForPublish(t, func(p recordedPublish) bool {
		return strings.HasSuffix(p.topic, "/last_overnight_sleep_drain/config") && p.retain && p.payload != ""
	})
	var sleepCfg map[string]any
	if err := json.Unmarshal([]byte(sleepCfgPub.payload), &sleepCfg); err != nil {
		t.Fatalf("unmarshal sleep discovery: %v", err)
	}
	if _, hasExpire := sleepCfg["expire_after"]; hasExpire {
		t.Fatalf("last_overnight_sleep_drain must NOT set expire_after: %+v", sleepCfg)
	}

	// Wait for state publish
	broker.waitForPublish(t, func(p recordedPublish) bool {
		return p.topic == "muos_observer/rg40xxh/battery" && p.payload == "82"
	})
	broker.waitForPublish(t, func(p recordedPublish) bool {
		return p.topic == "muos_observer/rg40xxh/last_overnight_sleep_drain" && p.payload == "0.39" && p.retain
	})

	// Privacy invariants: NEVER publish raw serial, IP, SSID, or game title when publish_game_title=false
	broker.mu.Lock()
	for _, p := range broker.publishes {
		for _, forbidden := range []string{"SECRET-RAW-SERIAL-999", ip, ssid, game} {
			if strings.Contains(p.topic, forbidden) || strings.Contains(p.payload, forbidden) {
				t.Errorf("forbidden secret %q leaked on MQTT topic %q payload %q", forbidden, p.topic, p.payload)
			}
		}
	}
	countBeforeBirth := len(broker.publishes)
	broker.mu.Unlock()

	// Home Assistant birth message triggers discovery republish
	broker.sendBirth("homeassistant/status", "online")
	broker.waitForPublishFrom(t, countBeforeBirth, func(p recordedPublish) bool {
		return strings.HasSuffix(p.topic, "/battery/config")
	})

	// Graceful close publishes offline status
	if err := sink.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	broker.waitForPublish(t, func(p recordedPublish) bool {
		return p.topic == "muos_observer/status" && p.payload == "offline" && p.retain
	})
}

func TestMQTTPublishGameTitleOptIn(t *testing.T) {
	broker := newMockBroker(t)
	cfg := config.MQTTConfig{
		Enabled:          true,
		Broker:           broker.addr(),
		ClientID:         "muos-observer-optin",
		DiscoveryPrefix:  "homeassistant",
		TopicPrefix:      "muos_observer",
		Keepalive:        config.Duration{Duration: 30 * time.Second},
		ConnectTimeout:   config.Duration{Duration: 2 * time.Second},
		ExpireAfter:      config.Duration{Duration: 300 * time.Second},
		PublishGameTitle: true,
	}
	sink, err := New(cfg, nil, nil)
	if err != nil {
		t.Fatalf("mqtt.New: %v", err)
	}
	defer func() { _ = sink.Close() }()

	game := "Metroid Fusion"
	_ = sink.PublishSnapshot(context.Background(), model.FleetSnapshot{
		Observer: model.ObserverInfo{OK: 1, Version: "1.3.0"},
		Devices: map[string]model.DeviceSnapshot{
			"rg40xxh": {
				ID: "rg40xxh", Name: "RG40XX H", Online: 1, Valid: 1,
				Values: model.DeviceValues{ActiveGame: &game},
			},
		},
	})

	broker.waitForPublish(t, func(p recordedPublish) bool {
		return strings.HasSuffix(p.topic, "/now_playing/config") && p.payload != ""
	})
	broker.waitForPublish(t, func(p recordedPublish) bool {
		return p.topic == "muos_observer/rg40xxh/now_playing" && p.payload == "Metroid Fusion"
	})
}

var _ = io.EOF
