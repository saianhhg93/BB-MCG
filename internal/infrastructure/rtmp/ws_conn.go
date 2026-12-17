// Minimal RFC 6455 binary WebSocket connection helper for H5 AMF0 transport.
package rtmp

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	wsGUID              = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"
	wsOpcodeCont   byte = 0x0
	wsOpcodeText   byte = 0x1
	wsOpcodeBinary byte = 0x2
	wsOpcodeClose  byte = 0x8
	wsOpcodePing   byte = 0x9
	wsOpcodePong   byte = 0xA
	wsMaxFrameSize      = 4 * 1024 * 1024
)

type wsConn struct {
	nc      net.Conn
	br      *bufio.Reader
	bw      *bufio.Writer
	writeMu sync.Mutex
	closeMu sync.Once
}

func upgradeWebSocket(w http.ResponseWriter, r *http.Request, requiredSubprotocol string, allowedOrigins []string) (*wsConn, error) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return nil, fmt.Errorf("method %s not allowed", r.Method)
	}
	if !isWebSocketOriginAllowed(r, allowedOrigins) {
		http.Error(w, "forbidden origin", http.StatusForbidden)
		return nil, errors.New("websocket origin not allowed")
	}
	if !headerContainsToken(r.Header, "Connection", "upgrade") || !strings.EqualFold(strings.TrimSpace(r.Header.Get("Upgrade")), "websocket") {
		http.Error(w, "upgrade required", http.StatusUpgradeRequired)
		return nil, errors.New("missing websocket upgrade headers")
	}
	key := strings.TrimSpace(r.Header.Get("Sec-WebSocket-Key"))
	if key == "" || strings.TrimSpace(r.Header.Get("Sec-WebSocket-Version")) != "13" {
		http.Error(w, "bad websocket handshake", http.StatusBadRequest)
		return nil, errors.New("invalid websocket key or version")
	}
	hj, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "websocket hijack unsupported", http.StatusInternalServerError)
		return nil, errors.New("http response writer does not support hijack")
	}
	nc, rw, err := hj.Hijack()
	if err != nil {
		return nil, fmt.Errorf("hijack connection: %w", err)
	}
	_ = nc.SetDeadline(time.Time{})

	accept := computeWebSocketAccept(key)
	var resp strings.Builder
	resp.WriteString("HTTP/1.1 101 Switching Protocols\r\n")
	resp.WriteString("Upgrade: websocket\r\n")
	resp.WriteString("Connection: Upgrade\r\n")
	resp.WriteString("Sec-WebSocket-Accept: " + accept + "\r\n")
	if requiredSubprotocol != "" && headerContainsToken(r.Header, "Sec-WebSocket-Protocol", requiredSubprotocol) {
		resp.WriteString("Sec-WebSocket-Protocol: " + requiredSubprotocol + "\r\n")
	}
	resp.WriteString("\r\n")

	if _, err := rw.WriteString(resp.String()); err != nil {
		_ = nc.Close()
		return nil, fmt.Errorf("write handshake: %w", err)
	}
	if err := rw.Flush(); err != nil {
		_ = nc.Close()
		return nil, fmt.Errorf("flush handshake: %w", err)
	}

	return &wsConn{nc: nc, br: rw.Reader, bw: rw.Writer}, nil
}

func computeWebSocketAccept(key string) string {
	sum := sha1.Sum([]byte(key + wsGUID))
	return base64.StdEncoding.EncodeToString(sum[:])
}

func headerContainsToken(h http.Header, name, token string) bool {
	for _, val := range h.Values(name) {
		for _, part := range strings.Split(val, ",") {
			if strings.EqualFold(strings.TrimSpace(part), token) {
				return true
			}
		}
	}
	return false
}

func isWebSocketOriginAllowed(r *http.Request, allowedOrigins []string) bool {
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin == "" {
		return true
	}
	parsedOrigin, err := url.Parse(origin)
	if err != nil || parsedOrigin.Host == "" {
		return false
	}
	originScheme := strings.ToLower(parsedOrigin.Scheme)
	originHost := strings.ToLower(parsedOrigin.Host)
	originHostname := strings.ToLower(parsedOrigin.Hostname())

	if len(allowedOrigins) == 0 {
		reqHostname := strings.ToLower(requestHostname(r.Host))
		return reqHostname != "" && originHostname == reqHostname
	}

	for _, allowed := range allowedOrigins {
		trimmed := strings.TrimSpace(allowed)
		if trimmed == "" {
			continue
		}
		if trimmed == "*" {
			return true
		}
		if strings.Contains(trimmed, "://") {
			parsedAllowed, parseErr := url.Parse(trimmed)
			if parseErr != nil || parsedAllowed.Host == "" {
				continue
			}
			if strings.ToLower(parsedAllowed.Scheme) == originScheme && strings.ToLower(parsedAllowed.Host) == originHost {
				return true
			}
			continue
		}
		if originHost == strings.ToLower(trimmed) || originHostname == strings.ToLower(requestHostname(trimmed)) {
			return true
		}
	}
	return false
}

func requestHostname(host string) string {
	host = strings.TrimSpace(host)
	if host == "" {
		return ""
	}
	if h, _, err := net.SplitHostPort(host); err == nil {
		return h
	}
	return strings.Trim(host, "[]")
}

func (c *wsConn) RemoteAddr() net.Addr {
	if c == nil || c.nc == nil {
		return nil
	}
	return c.nc.RemoteAddr()
}

func (c *wsConn) Close() error {
	var err error
	c.closeMu.Do(func() {
		if c.nc != nil {
			err = c.nc.Close()
		}
	})
	return err
}

func (c *wsConn) ReadMessage() (byte, []byte, error) {
	var msgOpcode byte
	var assembled []byte
	for {
		fin, opcode, payload, err := c.readFrame()
		if err != nil {
			return 0, nil, err
		}
		switch opcode {
		case wsOpcodePing:
			_ = c.writeFrame(wsOpcodePong, payload)
			continue
		case wsOpcodePong:
			continue
		case wsOpcodeClose:
			_ = c.writeFrame(wsOpcodeClose, nil)
			return wsOpcodeClose, payload, io.EOF
		case wsOpcodeBinary, wsOpcodeText:
			if fin && len(assembled) == 0 {
				return opcode, payload, nil
			}
			msgOpcode = opcode
			assembled = append(assembled, payload...)
		case wsOpcodeCont:
			if msgOpcode == 0 {
				return 0, nil, errors.New("unexpected continuation frame")
			}
			assembled = append(assembled, payload...)
		default:
			return 0, nil, fmt.Errorf("unsupported websocket opcode: %d", opcode)
		}
		if len(assembled) > wsMaxFrameSize {
			return 0, nil, errors.New("websocket message too large")
		}
		if fin {
			return msgOpcode, assembled, nil
		}
	}
}

func (c *wsConn) readFrame() (bool, byte, []byte, error) {
	var hdr [2]byte
	if _, err := io.ReadFull(c.br, hdr[:]); err != nil {
		return false, 0, nil, err
	}
	fin := (hdr[0] & 0x80) != 0
	opcode := hdr[0] & 0x0F
	masked := (hdr[1] & 0x80) != 0
	length := uint64(hdr[1] & 0x7F)

	switch length {
	case 126:
		var ext [2]byte
		if _, err := io.ReadFull(c.br, ext[:]); err != nil {
			return false, 0, nil, err
		}
		length = uint64(binary.BigEndian.Uint16(ext[:]))
	case 127:
		var ext [8]byte
		if _, err := io.ReadFull(c.br, ext[:]); err != nil {
			return false, 0, nil, err
		}
		length = binary.BigEndian.Uint64(ext[:])
	}
	if length > wsMaxFrameSize {
		return false, 0, nil, fmt.Errorf("websocket frame too large: %d", length)
	}

	var maskKey [4]byte
	if masked {
		if _, err := io.ReadFull(c.br, maskKey[:]); err != nil {
			return false, 0, nil, err
		}
	}

	payload := make([]byte, length)
	if length > 0 {
		if _, err := io.ReadFull(c.br, payload); err != nil {
			return false, 0, nil, err
		}
		if masked {
			for i := range payload {
				payload[i] ^= maskKey[i%4]
			}
		}
	}
	return fin, opcode, payload, nil
}

func (c *wsConn) WriteBinary(payload []byte) error {
	return c.writeFrame(wsOpcodeBinary, payload)
}

func (c *wsConn) WriteClose(code uint16, reason string) error {
	payload := make([]byte, 2+len(reason))
	binary.BigEndian.PutUint16(payload[:2], code)
	copy(payload[2:], reason)
	return c.writeFrame(wsOpcodeClose, payload)
}

func (c *wsConn) writeFrame(opcode byte, payload []byte) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if c.nc == nil {
		return errors.New("websocket closed")
	}

	n := len(payload)
	var hdr [10]byte
	hdr[0] = 0x80 | (opcode & 0x0F)
	hdrLen := 2
	switch {
	case n < 126:
		hdr[1] = byte(n)
	case n <= 0xFFFF:
		hdr[1] = 126
		binary.BigEndian.PutUint16(hdr[2:4], uint16(n))
		hdrLen = 4
	default:
		hdr[1] = 127
		binary.BigEndian.PutUint64(hdr[2:10], uint64(n))
		hdrLen = 10
	}

	if _, err := c.bw.Write(hdr[:hdrLen]); err != nil {
		return err
	}
	if n > 0 {
		if _, err := c.bw.Write(payload); err != nil {
			return err
		}
	}
	return c.bw.Flush()
}
