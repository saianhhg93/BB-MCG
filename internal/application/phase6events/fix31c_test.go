// FIX_31C regression tests verifying ExtractCard schema, free flip, tier 0..3 awards, and limit cap.
package phase6events

import (
	"context"
	"testing"
)

func TestFIX31C_ExtractCardSchemaFreeFlipAndAwards(t *testing.T) {
	ctx := context.Background()
	svc, repo := newTestPhase6EventsService()
	svc.items = &fakeASIItemGranter{}
	repo.char.Gold = 100

	data := svc.ExtractCardActivityGetData(ctx, 11)
	if data["date"] == nil || data["freeTime"] != 1 {
		t.Fatalf("missing date/freeTime: %#v", data)
	}
	cfg, ok := data["config"].(map[string]interface{})
	if !ok || cfg["key"] == nil {
		t.Fatalf("missing config.key: %#v", data["config"])
	}
	rule, ok := data["rule"].(map[string]interface{})
	if !ok || len(rule) != 18 {
		t.Fatalf("expected 18 rule entries, got %#v", data["rule"])
	}
	award, ok := data["award"].(map[string]interface{})
	if !ok || len(award) != 4 {
		t.Fatalf("expected 4 award tiers 0..3, got %#v", data["award"])
	}

	_, ex1 := svc.ExtractCardActivityExtract(ctx, 11, 2)
	if ex1["type"] != 1 || repo.char.Gold != 100 {
		t.Fatalf("first daily flip should be free: res=%#v gold=%d", ex1, repo.char.Gold)
	}
	gid := intFromAny(ex1["gid"], 0)
	if gid < 1 || gid > 18 || rule[itoa(gid)] == nil {
		t.Fatalf("gid=%d must exist in rule 1..18", gid)
	}

	_, ex2 := svc.ExtractCardActivityExtract(ctx, 11, 3)
	if ex2["type"] != 1 || repo.char.Gold != 80 {
		t.Fatalf("second flip should cost 20 gold: res=%#v gold=%d", ex2, repo.char.Gold)
	}

	_, aw0 := svc.ExtractCardActivityGetAward(ctx, 11, 0, 1)
	if aw0["flag"] != true || aw0["data"] == nil || aw0["award"] == nil {
		t.Fatalf("tier 0 award should succeed: %#v", aw0)
	}
	for i := 0; i < 2; i++ {
		_, _ = svc.ExtractCardActivityGetAward(ctx, 11, 0, 1)
	}
	_, awOver := svc.ExtractCardActivityGetAward(ctx, 11, 0, 1)
	if awOver["flag"] != false {
		t.Fatalf("tier 0 award should enforce limit=3: %#v", awOver)
	}
}
