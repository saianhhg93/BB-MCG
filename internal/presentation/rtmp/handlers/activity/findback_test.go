package activity

import (
	"context"
	"testing"

	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func TestFindBackHandlers(t *testing.T) {
	h := NewHandler(nil, zap.NewNop())
	ctx := &rtmp.RPCContext{
		Context:     context.Background(),
		CharacterID: "1",
	}

	raw, err := h.GetFindBackData(ctx, nil)
	if err != nil {
		t.Fatalf("GetFindBackData error = %v", err)
	}
	data, ok := raw.(map[string]interface{})
	if !ok || data["num"] == nil || data["exp"] == nil {
		t.Fatalf("unexpected GetFindBackData payload: %#v", raw)
	}

	claimRaw, err := h.FindBackXiuXing(ctx, []interface{}{float64(2)})
	if err != nil {
		t.Fatalf("FindBackXiuXing error = %v", err)
	}
	claim, ok := claimRaw.(map[string]interface{})
	if !ok || claim["type"] != 1 || claim["num"] != 1 {
		t.Fatalf("unexpected FindBackXiuXing reply: %#v", claimRaw)
	}
}
