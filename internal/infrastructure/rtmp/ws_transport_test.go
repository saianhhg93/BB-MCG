// Unit tests for RFC 6455 WebSocket upgrade and mcgame.amf0 AMF0 RPC transport.
package rtmp

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	pkgerrors "mcgame-server/pkg/errors"

	"github.com/stretchr/testify/require"
)

func dialTestWS(t *testing.T, server *Server, appName string) (*httptest.Server, *bufio.Reader, *bufio.Writer, io.Closer) {
	t.Helper()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		server.ServeWebSocket(w, r, appName)
	}))

	addr := strings.TrimPrefix(ts.URL, "http://")
	nc, err := net.Dial("tcp", addr)
	require.NoError(t, err)

	reqStr := fmt.Sprintf(
		"GET /%s HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Protocol: %s\r\n\r\n",
		appName, addr, WSSubprotocolAMF0,
	)
	_, err = io.WriteString(nc, reqStr)
	require.NoError(t, err)

	br := bufio.NewReader(nc)
	bw := bufio.NewWriter(nc)

	statusLine, err := br.ReadString('\n')
	require.NoError(t, err)
	require.Contains(t, statusLine, "101 Switching Protocols")

	headers := make(map[string]string)
	for {
		line, readErr := br.ReadString('\n')
		require.NoError(t, readErr)
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			break
		}
		if k, v, ok := strings.Cut(line, ":"); ok {
			headers[strings.ToLower(strings.TrimSpace(k))] = strings.TrimSpace(v)
		}
	}
	require.Equal(t, "s3pPLMBiTxaQ9kYGzzhZRbK+xOo=", headers["sec-websocket-accept"])
	require.Equal(t, WSSubprotocolAMF0, headers["sec-websocket-protocol"])

	return ts, br, bw, nc
}

func writeMaskedClientWSFrame(w *bufio.Writer, opcode byte, payload []byte) error {
	return writeMaskedClientWSChunk(w, true, opcode, payload)
}

func writeMaskedClientWSChunk(w *bufio.Writer, fin bool, opcode byte, payload []byte) error {
	var hdr [14]byte
	hdr[0] = opcode & 0x0F
	if fin {
		hdr[0] |= 0x80
	}
	n := len(payload)
	hdrLen := 2
	switch {
	case n < 126:
		hdr[1] = 0x80 | byte(n)
	case n <= 0xFFFF:
		hdr[1] = 0x80 | 126
		binary.BigEndian.PutUint16(hdr[2:4], uint16(n))
		hdrLen = 4
	default:
		hdr[1] = 0x80 | 127
		binary.BigEndian.PutUint64(hdr[2:10], uint64(n))
		hdrLen = 10
	}
	mask := [4]byte{0x12, 0x34, 0x56, 0x78}
	copy(hdr[hdrLen:hdrLen+4], mask[:])
	hdrLen += 4
	if _, err := w.Write(hdr[:hdrLen]); err != nil {
		return err
	}
	if n > 0 {
		masked := make([]byte, n)
		for i, b := range payload {
			masked[i] = b ^ mask[i%4]
		}
		if _, err := w.Write(masked); err != nil {
			return err
		}
	}
	return w.Flush()
}

func readServerWSFrame(r *bufio.Reader) (byte, []byte, error) {
	var hdr [2]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return 0, nil, err
	}
	opcode := hdr[0] & 0x0F
	length := uint64(hdr[1] & 0x7F)
	switch length {
	case 126:
		var ext [2]byte
		if _, err := io.ReadFull(r, ext[:]); err != nil {
			return 0, nil, err
		}
		length = uint64(binary.BigEndian.Uint16(ext[:]))
	case 127:
		var ext [8]byte
		if _, err := io.ReadFull(r, ext[:]); err != nil {
			return 0, nil, err
		}
		length = binary.BigEndian.Uint64(ext[:])
	}
	payload := make([]byte, length)
	if length > 0 {
		if _, err := io.ReadFull(r, payload); err != nil {
			return 0, nil, err
		}
	}
	return opcode, payload, nil
}

func TestWebSocket_TCNConnectAndGetLineInfo(t *testing.T) {
	srv := newTestServer(t)
	srv.dispatcher.Register("onConnectAuth", func(ctx *RPCContext, args []interface{}) (interface{}, error) {
		ctx.Connection.SetSession("sess-1", "acc-1", "hero")
		return nil, nil
	})
	srv.dispatcher.Register("getLineInfo", func(ctx *RPCContext, args []interface{}) (interface{}, error) {
		return []map[string]interface{}{
			{"id": float64(0), "name": "Line 1", "status": float64(10), "clients": float64(1), "max": float64(500)},
		}, nil
	})

	ts, br, bw, closer := dialTestWS(t, srv, "tcn")
	defer ts.Close()
	defer closer.Close()

	connFrame, err := encodeWSFrame("_connect", 1, []interface{}{[]interface{}{"G", "hero", "md5pass", "", "false", "d168"}})
	require.NoError(t, err)
	require.NoError(t, writeMaskedClientWSFrame(bw, wsOpcodeBinary, connFrame))

	op, payload, err := readServerWSFrame(br)
	require.NoError(t, err)
	require.Equal(t, wsOpcodeBinary, op)
	method, txID, _, args, err := decodeWSFrame(payload)
	require.NoError(t, err)
	require.Equal(t, "_result", method)
	require.Equal(t, int64(1), txID)
	statusObj, ok := args[0].(map[string]interface{})
	require.True(t, ok)
	require.Equal(t, "NetConnection.Connect.Success", statusObj["code"])

	lineFrame, err := encodeWSFrame("getLineInfo", 2, nil)
	require.NoError(t, err)
	require.NoError(t, writeMaskedClientWSFrame(bw, wsOpcodeBinary, lineFrame))

	op, payload, err = readServerWSFrame(br)
	require.NoError(t, err)
	require.Equal(t, wsOpcodeBinary, op)
	method, txID, _, args, err = decodeWSFrame(payload)
	require.NoError(t, err)
	require.Equal(t, "_result", method)
	require.Equal(t, int64(2), txID)
	lines, ok := args[0].([]interface{})
	require.True(t, ok)
	require.Len(t, lines, 1)

	pingPayload := []byte("hb")
	require.NoError(t, writeMaskedClientWSFrame(bw, wsOpcodePing, pingPayload))
	op, payload, err = readServerWSFrame(br)
	require.NoError(t, err)
	require.Equal(t, wsOpcodePong, op)
	require.Equal(t, pingPayload, payload)

	require.NoError(t, writeMaskedClientWSFrame(bw, wsOpcodeClose, nil))
	require.Eventually(t, func() bool {
		return srv.ConnectionCount() == 0
	}, 2*time.Second, 20*time.Millisecond)
}

func TestWebSocket_ConnectAuthErrorAndFragmentation(t *testing.T) {
	srv := newTestServer(t)
	srv.dispatcher.Register("onConnectAuth", func(ctx *RPCContext, args []interface{}) (interface{}, error) {
		return nil, pkgerrors.ErrInvalidCredentials
	})

	ts, br, bw, closer := dialTestWS(t, srv, "tcn")
	defer ts.Close()
	defer closer.Close()

	connFrame, err := encodeWSFrame("_connect", 7, []interface{}{[]interface{}{"G", "baduser", "wrong", "", "false", "d168"}})
	require.NoError(t, err)
	mid := len(connFrame) / 2
	require.NoError(t, writeMaskedClientWSChunk(bw, false, wsOpcodeBinary, connFrame[:mid]))
	require.NoError(t, writeMaskedClientWSChunk(bw, true, wsOpcodeCont, connFrame[mid:]))

	op, payload, err := readServerWSFrame(br)
	require.NoError(t, err)
	require.Equal(t, wsOpcodeBinary, op)
	method, txID, _, args, err := decodeWSFrame(payload)
	require.NoError(t, err)
	require.Equal(t, "_error", method)
	require.Equal(t, int64(7), txID)
	errObj, ok := args[0].(map[string]interface{})
	require.True(t, ok)
	require.Equal(t, ErrLoginFailed, errObj["application"])
}

func TestWebSocket_SceneConnectOnLoginAndCleanup(t *testing.T) {
	srv := newTestServer(t)
	srv.dispatcher.Register("onConnectAuth", func(ctx *RPCContext, args []interface{}) (interface{}, error) {
		ctx.Connection.SetSession("sess-2", "acc-2", "player1")
		_ = ctx.Connection.SendCallback("onLogin", map[string]interface{}{"id": "0", "lv": "0"})
		return nil, nil
	})
	srv.dispatcher.Register("sendCharList", func(ctx *RPCContext, args []interface{}) (interface{}, error) {
		return nil, nil
	})
	srv.dispatcher.Register("setLocale", func(ctx *RPCContext, args []interface{}) (interface{}, error) {
		if len(args) > 0 {
			return args[0], nil
		}
		return "vi", nil
	})

	ts, br, bw, closer := dialTestWS(t, srv, "scene")
	defer ts.Close()
	defer closer.Close()

	connFrame, err := encodeWSFrame("_connect", 1, []interface{}{[]interface{}{"L", "player1", "md5", "", "false", float64(0)}})
	require.NoError(t, err)
	require.NoError(t, writeMaskedClientWSFrame(bw, wsOpcodeBinary, connFrame))

	seenMethods := map[string]bool{}
	for i := 0; i < 2; i++ {
		op, payload, readErr := readServerWSFrame(br)
		require.NoError(t, readErr)
		require.Equal(t, wsOpcodeBinary, op)
		m, _, _, _, decErr := decodeWSFrame(payload)
		require.NoError(t, decErr)
		seenMethods[m] = true
	}
	require.True(t, seenMethods["onLogin"])
	require.True(t, seenMethods["_result"])

	localeFrame, err := encodeWSFrame("setLocale", 2, []interface{}{"en"})
	require.NoError(t, err)
	require.NoError(t, writeMaskedClientWSFrame(bw, wsOpcodeBinary, localeFrame))

	for {
		op, payload, readErr := readServerWSFrame(br)
		require.NoError(t, readErr)
		if op != wsOpcodeBinary {
			continue
		}
		m, txID, _, args, decErr := decodeWSFrame(payload)
		require.NoError(t, decErr)
		if m == "_result" && txID == 2 {
			require.Equal(t, "en", args[0])
			break
		}
	}

	_ = closer.Close()
	require.Eventually(t, func() bool {
		return srv.ConnectionCount() == 0
	}, 2*time.Second, 20*time.Millisecond)
}

func TestWebSocket_OriginAllowlist(t *testing.T) {
	srv := newTestServer(t)

	evilReq := httptest.NewRequest(http.MethodGet, "http://localhost:8888/tcn", nil)
	evilReq.Header.Set("Origin", "https://evil.example.com")
	evilReq.Header.Set("Connection", "Upgrade")
	evilReq.Header.Set("Upgrade", "websocket")
	evilReq.Header.Set("Sec-WebSocket-Key", "dGhlIHNhbXBsZSBub25jZQ==")
	evilReq.Header.Set("Sec-WebSocket-Version", "13")
	evilRec := httptest.NewRecorder()
	srv.ServeWebSocket(evilRec, evilReq, "tcn")
	require.Equal(t, http.StatusForbidden, evilRec.Code)

	nullReq := httptest.NewRequest(http.MethodGet, "http://localhost:8888/tcn", nil)
	nullReq.Header.Set("Origin", "null")
	nullReq.Header.Set("Connection", "Upgrade")
	nullReq.Header.Set("Upgrade", "websocket")
	nullReq.Header.Set("Sec-WebSocket-Key", "dGhlIHNhbXBsZSBub25jZQ==")
	nullReq.Header.Set("Sec-WebSocket-Version", "13")
	nullRec := httptest.NewRecorder()
	srv.ServeWebSocket(nullRec, nullReq, "tcn")
	require.Equal(t, http.StatusForbidden, nullRec.Code)

	srv.SetWSAllowedOrigins([]string{"https://play.example.com"})
	disallowedReq := httptest.NewRequest(http.MethodGet, "http://localhost:8888/tcn", nil)
	disallowedReq.Header.Set("Origin", "http://localhost:8888")
	disallowedReq.Header.Set("Connection", "Upgrade")
	disallowedReq.Header.Set("Upgrade", "websocket")
	disallowedReq.Header.Set("Sec-WebSocket-Key", "dGhlIHNhbXBsZSBub25jZQ==")
	disallowedReq.Header.Set("Sec-WebSocket-Version", "13")
	disallowedRec := httptest.NewRecorder()
	srv.ServeWebSocket(disallowedRec, disallowedReq, "tcn")
	require.Equal(t, http.StatusForbidden, disallowedRec.Code)

	sameHostReq := httptest.NewRequest(http.MethodGet, "http://localhost/tcn", nil)
	sameHostReq.Host = "localhost"
	sameHostReq.Header.Set("Origin", "http://localhost:8888")
	require.True(t, isWebSocketOriginAllowed(sameHostReq, nil))

	allowedReq := httptest.NewRequest(http.MethodGet, "http://localhost/tcn", nil)
	allowedReq.Header.Set("Origin", "https://play.example.com")
	require.True(t, isWebSocketOriginAllowed(allowedReq, []string{"https://play.example.com"}))
}
