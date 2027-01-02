// FIX_118 Part D byte/frame-level tests: NullResult emits AMF0 null (0x05) on both RTMP and WS while nil emits nothing.
package rtmp

import (
	"bytes"
	"context"
	"io"
	"testing"

	rtmpmsg "mcgame-server/pkg/rtmp/message"

	"github.com/yutopp/go-amf0"
	"go.uber.org/zap"
)

func TestFIX118_EncodeAMFNullResultBytes(t *testing.T) {
	rtmpBody, err := encodeAMFResponseBody(nil)
	if err != nil {
		t.Fatalf("encodeAMFResponseBody(nil): %v", err)
	}
	if !bytes.Equal(rtmpBody, []byte{0x05, 0x05}) {
		t.Fatalf("RTMP _result null bytes = %x, want 0505 (cmdObj=null, result=null)", rtmpBody)
	}

	wsFrame, err := encodeWSFrame("_result", 42, []interface{}{nil})
	if err != nil {
		t.Fatalf("encodeWSFrame(null): %v", err)
	}
	method, txID, cmdObj, args, err := decodeWSFrame(wsFrame)
	if err != nil {
		t.Fatalf("decodeWSFrame: %v", err)
	}
	if method != "_result" || txID != 42 || cmdObj != nil || len(args) != 1 || args[0] != nil {
		t.Fatalf("decoded WS null frame = (%q, %d, %#v, %#v), want (\"_result\", 42, nil, [nil])", method, txID, cmdObj, args)
	}
	if wsFrame[len(wsFrame)-1] != 0x05 {
		t.Fatalf("WS null frame trailing byte = 0x%02x, want 0x05", wsFrame[len(wsFrame)-1])
	}
}

func TestFIX118_ConnectionNullResultVsNilOnWSAndRTMP(t *testing.T) {
	t.Run("ws_frame_level", func(t *testing.T) {
		server := newTestServer(t)
		server.dispatcher.Register("explicitNull", func(_ *RPCContext, _ []interface{}) (interface{}, error) {
			return NullResult, nil
		})
		server.dispatcher.Register("plainNil", func(_ *RPCContext, _ []interface{}) (interface{}, error) {
			return nil, nil
		})

		ts, br, bw, nc := dialTestWS(t, server, "game")
		defer ts.Close()
		defer nc.Close()

		nilFrame, err := encodeWSFrame("plainNil", 10, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := writeMaskedClientWSFrame(bw, wsOpcodeBinary, nilFrame); err != nil {
			t.Fatal(err)
		}
		nullFrame, err := encodeWSFrame("explicitNull", 11, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := writeMaskedClientWSFrame(bw, wsOpcodeBinary, nullFrame); err != nil {
			t.Fatal(err)
		}

		opcode, payload, err := readServerWSFrame(br)
		if err != nil {
			t.Fatal(err)
		}
		if opcode != wsOpcodeBinary {
			t.Fatalf("opcode = %d, want binary", opcode)
		}
		method, txID, cmdObj, args, err := decodeWSFrame(payload)
		if err != nil {
			t.Fatalf("decodeWSFrame: %v", err)
		}
		if method != "_result" || txID != 11 || cmdObj != nil || len(args) != 1 || args[0] != nil {
			t.Fatalf("unexpected WS frame: method=%q txID=%d cmdObj=%#v args=%#v", method, txID, cmdObj, args)
		}
		if payload[len(payload)-1] != 0x05 {
			t.Fatalf("WS _result null trailing byte = 0x%02x, want 0x05", payload[len(payload)-1])
		}
	})

	t.Run("rtmp_body_encoding_roundtrip", func(t *testing.T) {
		dispatcher := NewRPCDispatcher(zap.NewNop())
		dispatcher.Register("explicitNull", func(_ *RPCContext, _ []interface{}) (interface{}, error) {
			return NullResult, nil
		})
		dispatcher.Register("plainNil", func(_ *RPCContext, _ []interface{}) (interface{}, error) {
			return nil, nil
		})
		conn := NewConnection(1, nil, dispatcher, zap.NewNop())
		capTr := &fix118RTMPByteTransport{}
		conn.SetTransport(capTr)

		_ = conn.OnUnknownCommandMessage(0, &rtmpmsg.CommandMessage{
			CommandName:   "plainNil",
			TransactionID: 1,
			Encoding:      rtmpmsg.EncodingTypeAMF0,
			DecodedArgs:   []interface{}{nil},
		})
		if len(capTr.bodies) != 0 {
			t.Fatalf("plain nil emitted %d RTMP bodies, want 0", len(capTr.bodies))
		}

		_ = conn.OnUnknownCommandMessage(0, &rtmpmsg.CommandMessage{
			CommandName:   "explicitNull",
			TransactionID: 2,
			Encoding:      rtmpmsg.EncodingTypeAMF0,
			DecodedArgs:   []interface{}{nil},
		})
		if len(capTr.bodies) != 1 {
			t.Fatalf("NullResult emitted %d RTMP bodies, want 1", len(capTr.bodies))
		}
		dec := amf0.NewDecoder(bytes.NewReader(capTr.bodies[0]))
		var cmdObj, resVal interface{}
		if err := dec.Decode(&cmdObj); err != nil {
			t.Fatalf("decode cmdObj: %v", err)
		}
		if err := dec.Decode(&resVal); err != nil && err != io.EOF {
			t.Fatalf("decode resVal: %v", err)
		}
		if cmdObj != nil || resVal != nil || !bytes.Equal(capTr.bodies[0], []byte{0x05, 0x05}) {
			t.Fatalf("RTMP body = %x (cmdObj=%#v res=%#v), want 0505", capTr.bodies[0], cmdObj, resVal)
		}
	})
}

type fix118RTMPByteTransport struct {
	bodies [][]byte
}

func (t *fix118RTMPByteTransport) WriteCommand(context.Context, string, []interface{}) error {
	return nil
}

func (t *fix118RTMPByteTransport) WriteCommandSync(context.Context, string, []interface{}) error {
	return nil
}

func (t *fix118RTMPByteTransport) WriteResult(_ context.Context, _ int64, result interface{}) error {
	body, err := encodeAMFResponseBody(result)
	if err != nil {
		return err
	}
	t.bodies = append(t.bodies, body)
	return nil
}

func (t *fix118RTMPByteTransport) WriteError(context.Context, int64, error) error { return nil }
func (t *fix118RTMPByteTransport) Kind() string                                  { return "rtmp" }
func (t *fix118RTMPByteTransport) Close() error                                  { return nil }
