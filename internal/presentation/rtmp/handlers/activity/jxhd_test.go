// Unit tests for GetJXHDAward RPC return shape without missing CallBack methods.
package activity

import (
	"testing"

	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func TestGetJXHDAward_ReturnsEmptyAwardListWithoutCallback(t *testing.T) {
	handler := NewHandler(nil, zap.NewNop())
	ctx := &rtmp.RPCContext{
		ConnID:      1,
		CharacterID: "1",
		Connection:  &rtmp.Connection{},
	}

	resp, err := handler.GetJXHDAward(ctx, []interface{}{"ConsumeAward"})
	if err != nil {
		t.Fatalf("GetJXHDAward() error = %v", err)
	}

	result, ok := resp.([]interface{})
	if !ok || len(result) != 2 {
		t.Fatalf("resp = %#v (%T), want 2-element slice", resp, resp)
	}
	if key, _ := result[0].(string); key != "ConsumeAward" {
		t.Fatalf("result[0] = %q, want ConsumeAward", key)
	}
	awards, ok := result[1].([]interface{})
	if !ok || len(awards) != 0 {
		t.Fatalf("result[1] = %#v (%T), want empty slice", result[1], result[1])
	}
}
