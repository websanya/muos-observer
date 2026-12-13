package mqtt

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"strings"
	"time"
)

const (
	pktConnect    byte = 1
	pktConnack    byte = 2
	pktPublish    byte = 3
	pktPuback     byte = 4
	pktSubscribe  byte = 8
	pktSuback     byte = 9
	pktPingreq    byte = 12
	pktPingresp   byte = 13
	pktDisconnect byte = 14
)

type connectOptions struct {
	ClientID    string
	Username    string
	Password    string
	KeepAliveS  uint16
	WillTopic   string
	WillPayload []byte
	WillRetain  bool
	WillQoS     byte
}

func dialBroker(ctx context.Context, brokerURL string, timeout time.Duration, insecureSkipVerify bool) (net.Conn, error) {
	u, err := url.Parse(strings.TrimSpace(brokerURL))
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("invalid mqtt broker url %q", brokerURL)
	}
	scheme := strings.ToLower(u.Scheme)
	useTLS := scheme == "tls" || scheme == "ssl" || scheme == "mqtts"
	hostPort := u.Host
	if _, _, err := net.SplitHostPort(hostPort); err != nil {
		if useTLS {
			hostPort = net.JoinHostPort(u.Hostname(), "8883")
		} else {
			hostPort = net.JoinHostPort(u.Hostname(), "1883")
		}
	}

	d := &net.Dialer{Timeout: timeout}
	rawConn, err := d.DialContext(ctx, "tcp", hostPort)
	if err != nil {
		return nil, err
	}
	if !useTLS {
		return rawConn, nil
	}

	tlsCfg := &tls.Config{
		MinVersion: tls.VersionTLS12,
		ServerName: u.Hostname(),
		// #nosec G402 -- explicit opt-in config flag tls_insecure_skip_verify for self-signed homelab brokers
		InsecureSkipVerify: insecureSkipVerify,
	}
	tlsConn := tls.Client(rawConn, tlsCfg)
	if err := tlsConn.SetDeadline(time.Now().Add(timeout)); err != nil {
		_ = rawConn.Close()
		return nil, err
	}
	if err := tlsConn.HandshakeContext(ctx); err != nil {
		_ = rawConn.Close()
		return nil, err
	}
	_ = tlsConn.SetDeadline(time.Time{})
	return tlsConn, nil
}

func encodeConnect(opts connectOptions) []byte {
	var vh bytes.Buffer
	writeUTF8(&vh, "MQTT")
	vh.WriteByte(4) // MQTT 3.1.1

	var flags byte = 0x02 // CleanSession
	if opts.WillTopic != "" {
		flags |= 0x04
		flags |= (opts.WillQoS & 0x03) << 3
		if opts.WillRetain {
			flags |= 0x20
		}
	}
	if opts.Username != "" {
		flags |= 0x80
		if opts.Password != "" {
			flags |= 0x40
		}
	}
	vh.WriteByte(flags)
	_ = binary.Write(&vh, binary.BigEndian, opts.KeepAliveS)

	var pl bytes.Buffer
	writeUTF8(&pl, opts.ClientID)
	if opts.WillTopic != "" {
		writeUTF8(&pl, opts.WillTopic)
		writeBytes(&pl, opts.WillPayload)
	}
	if opts.Username != "" {
		writeUTF8(&pl, opts.Username)
		if opts.Password != "" {
			writeUTF8(&pl, opts.Password)
		}
	}

	return wrapPacket(pktConnect<<4, vh.Bytes(), pl.Bytes())
}

func encodePublish(topic string, payload []byte, qos byte, retain bool, packetID uint16) []byte {
	header := pktPublish << 4
	if retain {
		header |= 0x01
	}
	header |= (qos & 0x03) << 1

	var vh bytes.Buffer
	writeUTF8(&vh, topic)
	if qos > 0 {
		_ = binary.Write(&vh, binary.BigEndian, packetID)
	}
	return wrapPacket(header, vh.Bytes(), payload)
}

func encodePuback(packetID uint16) []byte {
	var body [2]byte
	binary.BigEndian.PutUint16(body[:], packetID)
	return wrapPacket(pktPuback<<4, body[:], nil)
}

func encodeSubscribe(packetID uint16, topic string, qos byte) []byte {
	var vh [2]byte
	binary.BigEndian.PutUint16(vh[:], packetID)
	var pl bytes.Buffer
	writeUTF8(&pl, topic)
	pl.WriteByte(qos & 0x03)
	return wrapPacket((pktSubscribe<<4)|0x02, vh[:], pl.Bytes())
}

func encodePingreq() []byte {
	return []byte{pktPingreq << 4, 0x00}
}

func encodeDisconnect() []byte {
	return []byte{pktDisconnect << 4, 0x00}
}

func wrapPacket(firstByte byte, vh, payload []byte) []byte {
	rem := len(vh) + len(payload)
	var out bytes.Buffer
	out.Grow(1 + 4 + rem)
	out.WriteByte(firstByte)
	encodeRemainingLength(&out, rem)
	out.Write(vh)
	out.Write(payload)
	return out.Bytes()
}

func encodeRemainingLength(buf *bytes.Buffer, n int) {
	if n < 0 {
		buf.WriteByte(0)
		return
	}
	u := uint(n)
	for {
		encoded := byte(u & 0x7f)
		u >>= 7
		if u > 0 {
			encoded |= 0x80
		}
		buf.WriteByte(encoded)
		if u == 0 {
			break
		}
	}
}

func decodeRemainingLength(r io.ByteReader) (int, error) {
	mult := 1
	val := 0
	for i := 0; i < 4; i++ {
		b, err := r.ReadByte()
		if err != nil {
			return 0, err
		}
		val += int(b&0x7f) * mult
		if (b & 0x80) == 0 {
			return val, nil
		}
		mult *= 128
	}
	return 0, errors.New("malformed mqtt remaining length")
}

func writeUTF8(buf *bytes.Buffer, s string) {
	writeBytes(buf, []byte(s))
}

func writeBytes(buf *bytes.Buffer, b []byte) {
	// #nosec G115 -- MQTT 3.1.1 UTF-8 string length field is uint16; payloads here are bounded telemetry strings
	_ = binary.Write(buf, binary.BigEndian, uint16(len(b)))
	buf.Write(b)
}

func readPacket(r *bufio.Reader, maxPayload int) (pktType byte, flags byte, body []byte, err error) {
	hdr, err := r.ReadByte()
	if err != nil {
		return 0, 0, nil, err
	}
	pktType = hdr >> 4
	flags = hdr & 0x0f
	remLen, err := decodeRemainingLength(r)
	if err != nil {
		return 0, 0, nil, err
	}
	if remLen < 0 || remLen > maxPayload {
		return 0, 0, nil, fmt.Errorf("mqtt packet length %d exceeds limit %d", remLen, maxPayload)
	}
	if remLen == 0 {
		return pktType, flags, nil, nil
	}
	body = make([]byte, remLen)
	if _, err := io.ReadFull(r, body); err != nil {
		return 0, 0, nil, err
	}
	return pktType, flags, body, nil
}

func parsePublishBody(flags byte, body []byte) (topic string, packetID uint16, payload []byte, err error) {
	if len(body) < 2 {
		return "", 0, nil, errors.New("truncated mqtt publish packet")
	}
	tLen := int(binary.BigEndian.Uint16(body[0:2]))
	if len(body) < 2+tLen {
		return "", 0, nil, errors.New("truncated mqtt publish topic")
	}
	topic = string(body[2 : 2+tLen])
	pos := 2 + tLen
	qos := (flags >> 1) & 0x03
	if qos > 0 {
		if len(body) < pos+2 {
			return "", 0, nil, errors.New("truncated mqtt publish packet id")
		}
		packetID = binary.BigEndian.Uint16(body[pos : pos+2])
		pos += 2
	}
	return topic, packetID, body[pos:], nil
}
