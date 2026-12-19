// FIX_31B regression test verifying CrossTeamFight panel payload types for Flash and H5.
package crosspk

import (
	"context"
	"testing"

	"go.uber.org/zap"
)

func TestFIX31B_CrossTeamFightPanelTypes(t *testing.T) {
	svc := NewService(nil, nil, nil, nil, zap.NewNop())
	data := svc.GetTeamPanelData(context.Background(), 10)

	awardMap, ok := data["awardMap"].([]interface{})
	if !ok || len(awardMap) != 4 {
		t.Fatalf("awardMap must be []interface{} of length 4, got %T %#v", data["awardMap"], data["awardMap"])
	}
	group, ok := data["group"].(string)
	if !ok || group != "A" {
		t.Fatalf("group must be string 'A', got %T %#v", data["group"], data["group"])
	}
	betItems, ok := data["betAwardsItems"].([]interface{})
	if !ok || len(betItems) != 3 {
		t.Fatalf("betAwardsItems must be 3 pairs, got %#v", data["betAwardsItems"])
	}
	for i, raw := range betItems {
		pair, ok := raw.([]interface{})
		if !ok || len(pair) != 2 {
			t.Fatalf("betAwardsItems[%d] must be [threshold, itemId] pair, got %#v", i, raw)
		}
	}
	awards, ok := data["awards"].([]interface{})
	if !ok || len(awards) != 8 {
		t.Fatalf("awards must be slice of 8 maps, got %#v", data["awards"])
	}
	for i, raw := range awards {
		m, ok := raw.(map[string]interface{})
		if !ok || len(m) == 0 {
			t.Fatalf("awards[%d] must be non-empty map, got %#v", i, raw)
		}
	}
}
