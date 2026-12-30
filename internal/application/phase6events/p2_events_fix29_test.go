// Regression tests for FIX_29 P2 seasonal events: consume tracking, ManagePlan, TreasureBowl, ExtractCard, Groupon, WorldCup, MCZD replay.
package phase6events

import (
	"context"
	"testing"
	"time"
)

func TestFIX29_P2SeasonalEventsFlows(t *testing.T) {
	ctx := context.Background()
	svc, repo := newTestPhase6EventsService()
	items := &fakeASIItemGranter{}
	svc.items = items
	repo.char.Gold = 5000
	now := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	svc.SetNowFunc(func() time.Time { return now })

	if _, code := svc.TakeConsumeAward(ctx, 11); code != 3 {
		t.Fatalf("expected consume award blocked below 100 gold spent, got %d", code)
	}

	_, tb := svc.BuyTreasureBowl(ctx, 11, 0)
	if tb["type"] != 1 || tb["iid"] != 4724 {
		t.Fatalf("unexpected BuyTreasureBowl: %#v", tb)
	}
	_, gp, ok := svc.BuyGroupon(ctx, 11, 1)
	if !ok || gp["1"] != 1 {
		t.Fatalf("unexpected BuyGroupon: ok=%v counts=%#v", ok, gp)
	}
	conf, _ := svc.GetGrouponInfo(ctx, 11)
	if conf["items"] == nil || conf["counts"] == nil {
		t.Fatalf("expected Groupon catalog and counts, got %#v", conf)
	}

	total, stages := svc.GetConsumeTotals(ctx, 11)
	if total < 120 || stages["0"] == nil {
		t.Fatalf("expected real consume total >= 120 from TreasureBowl+Groupon, got %d", total)
	}
	if _, code := svc.TakeConsumeAward(ctx, 11); code != 1 {
		t.Fatalf("expected consume award granted once total >= 100, got %d", code)
	}

	_, mp := svc.BuyManagePlan(ctx, 11, "silver", 1)
	if mp["leftTime2"].(int64) <= 0 || mp["leftTime3"].(int64) <= 0 {
		t.Fatalf("expected non-zero leftTime2/leftTime3 right after buy, got %#v", mp)
	}
	_, mpEarly := svc.TakeManagePlanAward(ctx, 11, "silver", 2)
	if mpEarly["take2"] == true {
		t.Fatalf("expected ManagePlan day 2 blocked before +24h")
	}

	_, ecEarly := svc.ExtractCardActivityGetAward(ctx, 11, 1, 1)
	if ecEarly["type"] != 0 {
		t.Fatalf("expected ExtractCard award blocked before drawing cards, got %#v", ecEarly)
	}
	_, ex := svc.ExtractCardActivityExtract(ctx, 11, 0)
	if ex["type"] != 1 {
		t.Fatalf("expected ExtractCard extract ok, got %#v", ex)
	}
	_, ecOk := svc.ExtractCardActivityGetAward(ctx, 11, 1, 1)
	if ecOk["flag"] != true {
		t.Fatalf("expected ExtractCard award granted after 1 draw, got %#v", ecOk)
	}

	_, _, _, _, _, _, ver, _ := svc.InitWorldCupPanelData(ctx, 11)
	if ver != "1" {
		t.Fatalf("expected WorldCup version=1, got %q", ver)
	}
	_, fp := svc.GetWorldCupFreePoint(ctx, 11)
	if fp["points"] != 10 {
		t.Fatalf("expected WorldCup free point=10, got %#v", fp)
	}
	_, fp2 := svc.GetWorldCupFreePoint(ctx, 11)
	if fp2["points"] != 10 {
		t.Fatalf("expected WorldCup free point deduped same day, got %#v", fp2)
	}
	_, wcBet := svc.UpdateCharWorldCupData(ctx, 11, 1, 10)
	if wcBet["points"] != 0 {
		t.Fatalf("expected WorldCup bet spent points, got %#v", wcBet)
	}
	wcChar, _ := svc.AddWorldCupPointByGold(ctx, 11, 25)
	if wcChar == nil || wcChar.GoldWorldCup != 25 {
		t.Fatalf("expected 25 gold to become 25 football tickets, got %#v", wcChar)
	}

	_, _, fightRes := svc.StartFightMCZD(ctx, 11)
	list, _ := fightRes["list"].(map[string]interface{})
	entry5, _ := list["5"].(map[string]interface{})
	bid, _ := entry5["bid"].(string)
	startPayload, rounds, found := svc.GetMCZDReplay(bid)
	if !found || startPayload == nil || len(rounds) == 0 {
		t.Fatalf("expected cached MCZD replay for bid=%q, found=%v rounds=%d", bid, found, len(rounds))
	}
}
