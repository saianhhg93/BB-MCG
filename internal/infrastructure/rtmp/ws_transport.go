// WebSocket AMF0 transport for H5 clients speaking the mcgame.amf0 protocol.
package rtmp

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"

	rtmpmsg "mcgame-server/pkg/rtmp/message"

	"github.com/yutopp/go-amf0"
	"go.uber.org/zap"
)

const WSSubprotocolAMF0 = "mcgame.amf0"

type WSTransport struct {
	ws     *wsConn
	logger *zap.Logger
	mu     sync.Mutex
}

func NewWSTransport(ws *wsConn, logger *zap.Logger) *WSTransport {
	return &WSTransport{ws: ws, logger: logger}
}

func (t *WSTransport) Kind() string {
	return "ws"
}

func (t *WSTransport) Close() error {
	if t == nil || t.ws == nil {
		return nil
	}
	return t.ws.Close()
}

func (t *WSTransport) WriteCommand(ctx context.Context, method string, args []interface{}) error {
	return t.writeFrame(method, 0, args)
}

func (t *WSTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.writeFrame(method, 0, args)
}

func (t *WSTransport) WriteResult(ctx context.Context, txID int64, result interface{}) error {
	return t.writeFrame("_result", txID, []interface{}{result})
}

func (t *WSTransport) WriteError(ctx context.Context, txID int64, err error) error {
	code := "NetConnection.Call.Failed"
	appCode := ""
	desc := ""
	if err != nil {
		desc = err.Error()
	}

	var closeErr *ConnectionCloseError
	var rejectErr *ConnectionRejectError
	if errors.As(err, &closeErr) {
		code = "NetConnection.Connect.Closed"
		appCode = closeErr.ApplicationCode()
		desc = closeErr.Description()
	} else if errors.As(err, &rejectErr) {
		code = "NetConnection.Connect.Rejected"
		appCode = rejectErr.ApplicationCode()
		desc = rejectErr.Description()
	}

	errorInfo := map[string]interface{}{
		"level":       "error",
		"code":        code,
		"description": desc,
	}
	if appCode != "" {
		errorInfo["application"] = appCode
	}
	return t.writeFrame("_error", txID, []interface{}{errorInfo})
}

func (t *WSTransport) writeFrame(method string, txID int64, args []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.ws == nil {
		return errors.New("ws transport closed")
	}

	payload, err := encodeWSFrame(method, txID, args)
	if err != nil {
		return err
	}
	return t.ws.WriteBinary(payload)
}

func encodeWSFrame(method string, txID int64, args []interface{}) ([]byte, error) {
	buf := borrowAMFBuffer()
	enc := amf0.NewEncoder(buf)
	if err := enc.Encode(method); err != nil {
		amfBodyPool.Put(buf)
		return nil, fmt.Errorf("encode method: %w", err)
	}
	if err := enc.Encode(float64(txID)); err != nil {
		amfBodyPool.Put(buf)
		return nil, fmt.Errorf("encode txid: %w", err)
	}
	if err := enc.Encode(nil); err != nil {
		amfBodyPool.Put(buf)
		return nil, fmt.Errorf("encode cmd object: %w", err)
	}
	for i, arg := range args {
		if err := enc.Encode(arg); err != nil {
			amfBodyPool.Put(buf)
			return nil, fmt.Errorf("encode arg %d: %w", i, err)
		}
	}
	return releaseAMFBuffer(buf), nil
}

func decodeWSFrame(payload []byte) (method string, txID int64, cmdObj interface{}, args []interface{}, err error) {
	dec := amf0.NewDecoder(bytes.NewReader(payload))

	var rawMethod interface{}
	if err = dec.Decode(&rawMethod); err != nil {
		return "", 0, nil, nil, fmt.Errorf("decode method: %w", err)
	}
	method, ok := rawMethod.(string)
	if !ok || method == "" {
		return "", 0, nil, nil, errors.New("frame method must be a non-empty string")
	}

	var rawTxID interface{}
	if err = dec.Decode(&rawTxID); err != nil {
		return "", 0, nil, nil, fmt.Errorf("decode txid: %w", err)
	}
	txID, ok = parseWSTxID(rawTxID)
	if !ok {
		return "", 0, nil, nil, errors.New("frame txid must be numeric")
	}

	if err = dec.Decode(&cmdObj); err != nil && err != io.EOF {
		return "", 0, nil, nil, fmt.Errorf("decode cmd object: %w", err)
	}

	for {
		var arg interface{}
		if decErr := dec.Decode(&arg); decErr != nil {
			if decErr == io.EOF {
				break
			}
			return method, txID, cmdObj, args, fmt.Errorf("decode arg: %w", decErr)
		}
		args = append(args, arg)
	}
	return method, txID, cmdObj, args, nil
}

func parseWSTxID(v interface{}) (int64, bool) {
	switch val := v.(type) {
	case float64:
		return int64(val), true
	case int64:
		return val, true
	case int:
		return int64(val), true
	default:
		return 0, false
	}
}

func (s *Server) ServeWebSocket(w http.ResponseWriter, r *http.Request, appName string) {
	ws, err := upgradeWebSocket(w, r, WSSubprotocolAMF0, s.wsAllowedOrigins)
	if err != nil {
		if s.logger != nil {
			s.logger.Debug("WebSocket upgrade failed", zap.String("app", appName), zap.Error(err))
		}
		return
	}

	conn := s.AllocateConnection()
	conn.netConn = ws.nc
	transport := NewWSTransport(ws, s.logger)
	conn.SetTransport(transport)

	if s.logger != nil {
		s.logger.Info("WebSocket AMF0 client connected",
			zap.Uint32("conn_id", conn.ID),
			zap.String("app", appName),
			zap.String("remote", r.RemoteAddr))
	}

	defer conn.OnClose()

	for {
		opcode, payload, readErr := ws.ReadMessage()
		if readErr != nil {
			if !errors.Is(readErr, io.EOF) && s.logger != nil {
				s.logger.Debug("WebSocket read ended",
					zap.Uint32("conn_id", conn.ID),
					zap.Error(readErr))
			}
			return
		}
		if opcode != wsOpcodeBinary {
			continue
		}

		method, txID, cmdObj, args, decErr := decodeWSFrame(payload)
		if decErr != nil {
			if s.logger != nil {
				s.logger.Warn("WebSocket AMF0 frame decode failed",
					zap.Uint32("conn_id", conn.ID),
					zap.Error(decErr))
			}
			continue
		}

		if method == "_connect" {
			scheme := "ws"
			if strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") || r.TLS != nil {
				scheme = "wss"
			}
			tcURL := fmt.Sprintf("%s://%s/%s", scheme, r.Host, appName)
			cmd := &rtmpmsg.NetConnectionConnect{
				Command: rtmpmsg.NetConnectionConnectCommand{
					App:   appName,
					TCURL: tcURL,
				},
				ExtraArgs: args,
			}
			if onErr := conn.OnConnect(0, cmd); onErr != nil {
				_ = transport.WriteError(context.Background(), txID, onErr)
				_ = ws.WriteClose(1008, "connect rejected")
				return
			}
			conn.mutex.Lock()
			conn.session.Protocol = "ws"
			conn.mutex.Unlock()
			if resErr := transport.WriteResult(context.Background(), txID, map[string]interface{}{
				"level":       "status",
				"code":        "NetConnection.Connect.Success",
				"description": "Connection succeeded.",
			}); resErr != nil {
				return
			}
			continue
		}

		decodedArgs := make([]interface{}, 0, 1+len(args))
		decodedArgs = append(decodedArgs, cmdObj)
		decodedArgs = append(decodedArgs, args...)
		cmd := &rtmpmsg.CommandMessage{
			CommandName:   method,
			TransactionID: txID,
			Encoding:      rtmpmsg.EncodingTypeAMF0,
			DecodedArgs:   decodedArgs,
		}
		if callErr := conn.OnUnknownCommandMessage(0, cmd); callErr != nil {
			if s.logger != nil {
				s.logger.Warn("WebSocket command failed",
					zap.Uint32("conn_id", conn.ID),
					zap.String("method", method),
					zap.Error(callErr))
			}
		}
	}
}
