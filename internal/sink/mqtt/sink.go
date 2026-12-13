package mqtt

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/websanya/muos-observer/internal/config"
	"github.com/websanya/muos-observer/internal/model"
)

type mqttMsg struct {
	topic   string
	payload []byte
	qos     byte
	retain  bool
}

// Sink publishes Home Assistant MQTT Discovery payloads and two-tier device state
// using a zero-dependency pure-Go MQTT 3.1.1 client with bounded queueing and backoff reconnect.
type Sink struct {
	cfg            config.MQTTConfig
	password       string
	deviceHashes   map[string]string
	logger         *slog.Logger
	initialBackoff time.Duration

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	mu                sync.Mutex
	latestSnap        *model.FleetSnapshot
	discoveredDevices map[string]bool
	queue             chan mqttMsg
	republishCh       chan struct{}
	lastDropWarn      time.Time
}

// New constructs and starts an asynchronous MQTT sink for Home Assistant auto-discovery.
func New(cfg config.MQTTConfig, devices []config.DeviceConfig, logger *slog.Logger) (*Sink, error) {
	return newWithBackoff(cfg, devices, logger, time.Second)
}

func newWithBackoff(cfg config.MQTTConfig, devices []config.DeviceConfig, logger *slog.Logger, initialBackoff time.Duration) (*Sink, error) {
	if logger == nil {
		logger = slog.Default()
	}
	pwd, err := cfg.ResolvePassword()
	if err != nil {
		return nil, err
	}
	hashes := make(map[string]string, len(devices))
	for _, d := range devices {
		hashes[d.ID] = stableDeviceHash(d)
	}
	if initialBackoff <= 0 {
		initialBackoff = time.Second
	}
	ctx, cancel := context.WithCancel(context.Background())
	s := &Sink{
		cfg:               cfg,
		password:          pwd,
		deviceHashes:      hashes,
		logger:            logger,
		initialBackoff:    initialBackoff,
		ctx:               ctx,
		cancel:            cancel,
		discoveredDevices: make(map[string]bool),
		queue:             make(chan mqttMsg, 256),
		republishCh:       make(chan struct{}, 1),
	}
	s.wg.Add(1)
	go s.runLoop()
	return s, nil
}

func (s *Sink) Name() string { return "mqtt" }

// PublishSnapshot enqueues state updates (and initial discovery configs) non-blockingly
// so a slow or unreachable MQTT broker never stalls telemetry collection.
func (s *Sink) PublishSnapshot(_ context.Context, snap model.FleetSnapshot) error {
	cp := cloneFleetSnapshot(snap)

	s.mu.Lock()
	s.latestSnap = &cp
	var newDevices []model.DeviceSnapshot
	ids := sortedDeviceIDs(cp.Devices)
	for _, id := range ids {
		if !s.discoveredDevices[id] {
			s.discoveredDevices[id] = true
			newDevices = append(newDevices, cp.Devices[id])
		}
	}
	s.mu.Unlock()

	for _, dev := range newDevices {
		for _, msg := range s.buildDiscoveryMessages(dev, cp.Observer.Version) {
			s.enqueue(msg)
		}
	}
	for _, id := range ids {
		for _, msg := range s.buildStateMessages(cp.Devices[id]) {
			s.enqueue(msg)
		}
	}
	return nil
}

func (s *Sink) PublishEvents(_ context.Context, _ []model.Event) error {
	return nil
}

func (s *Sink) Close() error {
	s.cancel()
	s.wg.Wait()
	return nil
}

func (s *Sink) enqueue(msg mqttMsg) {
	select {
	case s.queue <- msg:
	default:
		s.mu.Lock()
		shouldLog := time.Since(s.lastDropWarn) >= 30*time.Second
		if shouldLog {
			s.lastDropWarn = time.Now()
		}
		s.mu.Unlock()
		if shouldLog {
			s.logger.Warn("mqtt publish queue full; dropping message", "topic", msg.topic)
		}
	}
}

func (s *Sink) availabilityTopic() string {
	return s.cfg.TopicPrefix + "/status"
}

func (s *Sink) haBirthTopic() string {
	return s.cfg.DiscoveryPrefix + "/status"
}

func (s *Sink) deviceHash(deviceID string) string {
	if h, ok := s.deviceHashes[deviceID]; ok && h != "" {
		return h
	}
	sum := sha256.Sum256([]byte("id:" + deviceID))
	return hex.EncodeToString(sum[:8])
}

func stableDeviceHash(d config.DeviceConfig) string {
	seed := "id:" + strings.TrimSpace(d.ID)
	if serial := strings.TrimSpace(d.Identity.Serial); serial != "" {
		seed = "serial:" + strings.ToLower(serial)
	} else if mac := strings.TrimSpace(d.Identity.MAC); mac != "" {
		seed = "mac:" + strings.ToLower(mac)
	}
	sum := sha256.Sum256([]byte(seed))
	return hex.EncodeToString(sum[:8])
}

func (s *Sink) buildDiscoveryMessages(dev model.DeviceSnapshot, swVersion string) []mqttMsg {
	hash := s.deviceHash(dev.ID)
	nodeID := "muos_" + hash
	expireS := int(s.cfg.ExpireAfter.Duration.Seconds())
	if expireS < 30 {
		expireS = 300
	}
	availTopic := s.availabilityTopic()
	baseTopic := s.cfg.TopicPrefix + "/" + dev.ID

	devName := strings.TrimSpace(dev.Name)
	if devName == "" {
		devName = dev.ID
	}
	devModel := strings.TrimSpace(dev.Model)
	if devModel == "" {
		devModel = "muOS Handheld"
	}
	deviceBlock := map[string]any{
		"identifiers":  []string{"muos_observer_" + hash},
		"name":         devName,
		"model":        devModel,
		"manufacturer": "muOS",
		"sw_version":   swVersion,
	}

	makeCfg := func(component, objectID, name, stateTopic string, extra map[string]any) mqttMsg {
		payload := map[string]any{
			"name":                  name,
			"unique_id":             nodeID + "_" + objectID,
			"state_topic":           stateTopic,
			"availability_topic":    availTopic,
			"payload_available":     "online",
			"payload_not_available": "offline",
			"device":                deviceBlock,
		}
		for k, v := range extra {
			payload[k] = v
		}
		raw, _ := json.Marshal(payload)
		return mqttMsg{
			topic:   fmt.Sprintf("%s/%s/%s/%s/config", s.cfg.DiscoveryPrefix, component, nodeID, objectID),
			payload: raw,
			qos:     1,
			retain:  true,
		}
	}

	msgs := []mqttMsg{
		makeCfg("sensor", "battery", "Battery", baseTopic+"/battery", map[string]any{
			"device_class":        "battery",
			"unit_of_measurement": "%",
			"state_class":         "measurement",
			"expire_after":        expireS,
		}),
		makeCfg("binary_sensor", "charging", "Charging", baseTopic+"/charging", map[string]any{
			"device_class": "battery_charging",
			"payload_on":   "ON",
			"payload_off":  "OFF",
			"expire_after": expireS,
		}),
		makeCfg("sensor", "temperature", "SoC Temperature", baseTopic+"/temperature", map[string]any{
			"device_class":        "temperature",
			"unit_of_measurement": "°C",
			"state_class":         "measurement",
			"expire_after":        expireS,
		}),
		makeCfg("binary_sensor", "online", "Online", baseTopic+"/online", map[string]any{
			"device_class": "connectivity",
			"payload_on":   "ON",
			"payload_off":  "OFF",
		}),
		makeCfg("sensor", "last_seen", "Last Seen", baseTopic+"/last_seen", map[string]any{
			"device_class": "timestamp",
		}),
		makeCfg("sensor", "current_session_duration", "Current Session Duration", baseTopic+"/current_session_duration", map[string]any{
			"device_class":        "duration",
			"unit_of_measurement": "s",
			"state_class":         "measurement",
			"expire_after":        expireS,
		}),
		// Historical sleep drain intentionally omits expire_after so Home Assistant
		// keeps showing overnight sleep performance while the handheld sleeps.
		makeCfg("sensor", "last_overnight_sleep_drain", "Last Overnight Sleep Drain", baseTopic+"/last_overnight_sleep_drain", map[string]any{
			"unit_of_measurement": "%/h",
			"state_class":         "measurement",
		}),
	}

	nowPlayingCfgTopic := fmt.Sprintf("%s/sensor/%s/now_playing/config", s.cfg.DiscoveryPrefix, nodeID)
	if s.cfg.PublishGameTitle {
		msgs = append(msgs, makeCfg("sensor", "now_playing", "Now Playing", baseTopic+"/now_playing", map[string]any{
			"expire_after": expireS,
		}))
	} else {
		// Clear stale now_playing discovery entity if publish_game_title was previously enabled.
		msgs = append(msgs, mqttMsg{
			topic:   nowPlayingCfgTopic,
			payload: nil,
			qos:     1,
			retain:  true,
		})
	}

	return msgs
}

func (s *Sink) buildStateMessages(dev model.DeviceSnapshot) []mqttMsg {
	baseTopic := s.cfg.TopicPrefix + "/" + dev.ID
	var msgs []mqttMsg

	onlinePayload := "OFF"
	if dev.Online == 1 && dev.Valid == 1 {
		onlinePayload = "ON"
	}
	msgs = append(msgs, mqttMsg{
		topic:   baseTopic + "/online",
		payload: []byte(onlinePayload),
		qos:     0,
		retain:  true,
	})

	if dev.LastSeenAt != nil && *dev.LastSeenAt > 0 {
		ts := time.Unix(*dev.LastSeenAt, 0).UTC().Format(time.RFC3339)
		msgs = append(msgs, mqttMsg{
			topic:   baseTopic + "/last_seen",
			payload: []byte(ts),
			qos:     0,
			retain:  true,
		})
	}

	// Historical overnight sleep drain stays retained even while sleeping.
	if dev.Values.SleepDrainRatePctPerH != nil {
		msgs = append(msgs, mqttMsg{
			topic:   baseTopic + "/last_overnight_sleep_drain",
			payload: []byte(strconv.FormatFloat(*dev.Values.SleepDrainRatePctPerH, 'f', 2, 64)),
			qos:     0,
			retain:  true,
		})
	}

	// Only publish volatile live handheld sensors while online & valid (expire_after handles sleep).
	if dev.Online != 1 || dev.Valid != 1 {
		return msgs
	}

	if dev.Values.BatteryPercent != nil {
		msgs = append(msgs, mqttMsg{
			topic:   baseTopic + "/battery",
			payload: []byte(strconv.Itoa(*dev.Values.BatteryPercent)),
			qos:     0,
			retain:  false,
		})
	}
	if dev.Values.BatteryCharging != nil {
		chg := "OFF"
		if *dev.Values.BatteryCharging != 0 {
			chg = "ON"
		}
		msgs = append(msgs, mqttMsg{
			topic:   baseTopic + "/charging",
			payload: []byte(chg),
			qos:     0,
			retain:  false,
		})
	}
	if dev.Values.CPUTempC != nil {
		msgs = append(msgs, mqttMsg{
			topic:   baseTopic + "/temperature",
			payload: []byte(strconv.FormatFloat(*dev.Values.CPUTempC, 'f', 1, 64)),
			qos:     0,
			retain:  false,
		})
	}
	sessDur := int64(0)
	if dev.Values.ActiveSessionDurationS != nil && *dev.Values.ActiveSessionDurationS > 0 {
		sessDur = *dev.Values.ActiveSessionDurationS
	}
	msgs = append(msgs, mqttMsg{
		topic:   baseTopic + "/current_session_duration",
		payload: []byte(strconv.FormatInt(sessDur, 10)),
		qos:     0,
		retain:  false,
	})
	if s.cfg.PublishGameTitle {
		title := "Idle"
		if dev.Values.ActiveGame != nil && strings.TrimSpace(*dev.Values.ActiveGame) != "" {
			title = strings.TrimSpace(*dev.Values.ActiveGame)
		}
		msgs = append(msgs, mqttMsg{
			topic:   baseTopic + "/now_playing",
			payload: []byte(title),
			qos:     0,
			retain:  false,
		})
	}
	return msgs
}

func (s *Sink) runLoop() {
	defer s.wg.Done()

	backoff := s.initialBackoff
	if backoff <= 0 {
		backoff = time.Second
	}
	const maxBackoff = 60 * time.Second

	for {
		if s.ctx.Err() != nil {
			return
		}
		connected, err := s.runSession()
		if s.ctx.Err() != nil {
			return
		}
		if connected {
			backoff = s.initialBackoff
			if backoff <= 0 {
				backoff = time.Second
			}
		}
		if err != nil {
			s.logger.Warn("mqtt connection closed; reconnecting", "broker", s.cfg.Broker, "backoff", backoff, "err", err)
		}

		timer := time.NewTimer(backoff)
		select {
		case <-s.ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
		backoff *= 2
		if backoff > maxBackoff {
			backoff = maxBackoff
		}
	}
}

func (s *Sink) runSession() (bool, error) {
	conn, err := dialBroker(s.ctx, s.cfg.Broker, s.cfg.ConnectTimeout.Duration, s.cfg.TLSInsecureSkipVerify)
	if err != nil {
		return false, err
	}
	defer func() { _ = conn.Close() }()

	keepAliveS := uint16(s.cfg.Keepalive.Duration.Seconds())
	if keepAliveS < 10 {
		keepAliveS = 30
	}

	connectPkt := encodeConnect(connectOptions{
		ClientID:    s.cfg.ClientID,
		Username:    s.cfg.Username,
		Password:    s.password,
		KeepAliveS:  keepAliveS,
		WillTopic:   s.availabilityTopic(),
		WillPayload: []byte("offline"),
		WillRetain:  true,
		WillQoS:     1,
	})
	if err := writeWithDeadline(conn, connectPkt, s.cfg.ConnectTimeout.Duration); err != nil {
		return false, fmt.Errorf("write CONNECT: %w", err)
	}

	br := bufio.NewReader(conn)
	_ = conn.SetReadDeadline(time.Now().Add(s.cfg.ConnectTimeout.Duration))
	pktType, _, body, err := readPacket(br, 64<<10)
	if err != nil {
		return false, fmt.Errorf("read CONNACK: %w", err)
	}
	if pktType != pktConnack || len(body) < 2 {
		return false, fmt.Errorf("unexpected packet type %d waiting for CONNACK", pktType)
	}
	if body[1] != 0x00 {
		return false, fmt.Errorf("mqtt broker rejected CONNECT with code %d", body[1])
	}
	_ = conn.SetReadDeadline(time.Time{})

	var nextID uint16 = 1
	allocID := func() uint16 {
		id := nextID
		nextID++
		if nextID == 0 {
			nextID = 1
		}
		return id
	}

	writeTimeout := s.cfg.ConnectTimeout.Duration
	if writeTimeout <= 0 {
		writeTimeout = 5 * time.Second
	}

	sendMsg := func(msg mqttMsg) error {
		var pid uint16
		if msg.qos > 0 {
			pid = allocID()
		}
		return writeWithDeadline(conn, encodePublish(msg.topic, msg.payload, msg.qos, msg.retain, pid), writeTimeout)
	}

	// Subscribe to Home Assistant birth topic so we republish discovery on HA restarts.
	subPkt := encodeSubscribe(allocID(), s.haBirthTopic(), 1)
	if err := writeWithDeadline(conn, subPkt, writeTimeout); err != nil {
		return true, fmt.Errorf("write SUBSCRIBE: %w", err)
	}

	// Announce observer online (retained).
	if err := sendMsg(mqttMsg{
		topic:   s.availabilityTopic(),
		payload: []byte("online"),
		qos:     1,
		retain:  true,
	}); err != nil {
		return true, fmt.Errorf("publish online status: %w", err)
	}

	// Immediately publish discovery + latest state for any snapshot already captured.
	if err := s.publishFullDiscoveryAndState(sendMsg); err != nil {
		return true, err
	}

	readErrCh := make(chan error, 1)
	pubackOutCh := make(chan uint16, 16)
	go func() {
		for {
			pt, fl, b, rerr := readPacket(br, 256<<10)
			if rerr != nil {
				readErrCh <- rerr
				return
			}
			if pt == pktPublish {
				topic, pid, payload, perr := parsePublishBody(fl, b)
				if perr != nil {
					readErrCh <- perr
					return
				}
				if ((fl >> 1) & 0x03) == 1 {
					select {
					case pubackOutCh <- pid:
					default:
					}
				}
				if topic == s.haBirthTopic() && strings.EqualFold(strings.TrimSpace(string(payload)), "online") {
					select {
					case s.republishCh <- struct{}{}:
					default:
					}
				}
			}
		}
	}()

	pingInterval := time.Duration(keepAliveS) * time.Second / 2
	if pingInterval < 5*time.Second {
		pingInterval = 5 * time.Second
	}
	pingTicker := time.NewTicker(pingInterval)
	defer pingTicker.Stop()

	for {
		select {
		case <-s.ctx.Done():
			_ = sendMsg(mqttMsg{
				topic:   s.availabilityTopic(),
				payload: []byte("offline"),
				qos:     1,
				retain:  true,
			})
			_ = writeWithDeadline(conn, encodeDisconnect(), time.Second)
			return true, nil

		case rerr := <-readErrCh:
			return true, rerr

		case pid := <-pubackOutCh:
			if err := writeWithDeadline(conn, encodePuback(pid), writeTimeout); err != nil {
				return true, err
			}

		case <-s.republishCh:
			if err := s.publishFullDiscoveryAndState(sendMsg); err != nil {
				return true, err
			}

		case msg := <-s.queue:
			if err := sendMsg(msg); err != nil {
				return true, err
			}

		case <-pingTicker.C:
			if err := writeWithDeadline(conn, encodePingreq(), writeTimeout); err != nil {
				return true, err
			}
		}
	}
}

func (s *Sink) publishFullDiscoveryAndState(send func(mqttMsg) error) error {
	s.mu.Lock()
	var snap *model.FleetSnapshot
	if s.latestSnap != nil {
		cp := cloneFleetSnapshot(*s.latestSnap)
		snap = &cp
	}
	s.mu.Unlock()
	if snap == nil {
		return nil
	}
	for _, id := range sortedDeviceIDs(snap.Devices) {
		dev := snap.Devices[id]
		for _, msg := range s.buildDiscoveryMessages(dev, snap.Observer.Version) {
			if err := send(msg); err != nil {
				return err
			}
		}
		for _, msg := range s.buildStateMessages(dev) {
			if err := send(msg); err != nil {
				return err
			}
		}
	}
	return nil
}

func writeWithDeadline(conn net.Conn, data []byte, timeout time.Duration) error {
	if err := conn.SetWriteDeadline(time.Now().Add(timeout)); err != nil {
		return err
	}
	_, err := conn.Write(data)
	_ = conn.SetWriteDeadline(time.Time{})
	return err
}

func sortedDeviceIDs(devs map[string]model.DeviceSnapshot) []string {
	ids := make([]string, 0, len(devs))
	for id := range devs {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func cloneFleetSnapshot(snap model.FleetSnapshot) model.FleetSnapshot {
	cp := snap
	cp.Devices = make(map[string]model.DeviceSnapshot, len(snap.Devices))
	for k, v := range snap.Devices {
		cp.Devices[k] = v
	}
	return cp
}

var _ = errors.New
