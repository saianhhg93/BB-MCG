// FIX_31B regression test verifying DoubleEleven, LuckDraw, and Lottery panel payloads.
package lotto

import (
	"context"
	"testing"

	"go.uber.org/zap"
)

func TestFIX31B_LottoPanelPayloads(t *testing.T) {
	ctx := context.Background()
	svc := NewService(nil, zap.NewNop())

	flott := svc.GetFLottData(ctx, 10)
	hAward, ok := flott["hAwardLott"].([]any)
	if !ok {
		t.Fatalf("GetFLottData hAwardLott must be []any, got %T", flott["hAwardLott"])
	}
	for i, item := range hAward {
		if _, isMap := item.(map[string]any); !isMap {
			t.Fatalf("hAwardLott[%d] must be object, got %T", i, item)
		}
	}

	luck := svc.GetLuckDrawData(ctx, 10)
	ldAward, ok := luck["luckDrawAward"].([]any)
	if !ok || len(ldAward) < 2 {
		t.Fatalf("GetLuckDrawData luckDrawAward missing index 1: %#v", luck)
	}
	slot1, ok := ldAward[1].([]any)
	if !ok || len(slot1) != 10 {
		t.Fatalf("GetLuckDrawData luckDrawAward[1] expected 10 items, got %#v", ldAward[1])
	}

	ltry := svc.GetLotteryData(ctx, 10)
	ltAward, ok := ltry["lotteryAward"].([]any)
	if !ok || len(ltAward) != 2 {
		t.Fatalf("GetLotteryData lotteryAward expected 2 pools, got %#v", ltry)
	}
	normal, ok1 := ltAward[0].([]any)
	vip, ok2 := ltAward[1].([]any)
	if !ok1 || !ok2 || len(normal) != 12 || len(vip) != 12 {
		t.Fatalf("GetLotteryData pools expected 12/12 items, got %d/%d", len(normal), len(vip))
	}
}
