// Open-sourced by BaoLT

// FIX_26 tests: sthPlayIsInGroup must return an object with openflag/group so the
// Flash SecretTreasureHuntPanel.ifShowPanel and H5 port never read fields off a Boolean.
package sth

import (
	"context"
	"testing"

	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func TestSTHPlayIsInGroupReturnsObject(t *testing.T) {
	h := NewHandler(nil, nil)
	for _, ws := range []bool{false, true} {
		conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
		if ws {
			conn.SetProtocol("ws")
		}
		conn.SetSceneInfo(1001, 7)
		out, err := h.STHPlayIsInGroup(&rtmp.RPCContext{Context: context.Background(), Connection: conn}, nil)
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		m, ok := out.(map[string]interface{})
		if !ok {
			t.Fatalf("ws=%v: result type %T, want object", ws, out)
		}
		if m["openflag"] != true || m["group"] != true {
			t.Fatalf("ws=%v: result = %+v, want openflag=true group=true", ws, m)
		}
	}
}

func TestSTHPlayIsInGroupWithoutCharacter(t *testing.T) {
	h := NewHandler(nil, nil)
	out, _ := h.STHPlayIsInGroup(nil, nil)
	m, ok := out.(map[string]interface{})
	if !ok || m["openflag"] != false {
		t.Fatalf("nil ctx result = %#v, want openflag=false object", out)
	}
	conn := rtmp.NewConnection(2, nil, nil, zap.NewNop())
	out, _ = h.STHPlayIsInGroup(&rtmp.RPCContext{Context: context.Background(), Connection: conn}, nil)
	if m, ok := out.(map[string]interface{}); !ok || m["openflag"] != false {
		t.Fatalf("no character result = %#v", out)
	}
}
