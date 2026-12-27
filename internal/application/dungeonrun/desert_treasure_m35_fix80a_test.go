// FIX_80A Part D tests: M35 scaling using real DB creature values, Pharaoh rewards (60/80/100/120/>160), and 50% boundary.
package dungeonrun

import (
	"context"
	"testing"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/gamedata/models"
)

func calcPharaohReward(level int, roll float64) PendingReward {
	spec, _ := SpecByKey(DesertTreasureKey)
	return CalcFinalReward(spec.Final, level, func() float64 { return roll })
}

func TestDesertTreasureM35_RealDBPharaohValuesAndNonDTUnchanged(t *testing.T) {
	pharaoh := &models.CreatureTemplate{
		ID:              321,
		Name:            "Pharaoh Cabu III",
		Life:            3500,
		AptStrength:     4000,
		AptAgility:      3000,
		AptStamina:      4000,
		AptIntelligence: 3000,
		AptEnergy:       3000,
		GrowBase:        1,
	}
	guard := &models.CreatureTemplate{
		ID:              322,
		Name:            "Đại Tư Tế Bồi Táng",
		Life:            3500,
		AptStrength:     3000,
		AptAgility:      3000,
		AptStamina:      3500,
		AptIntelligence: 4000,
		AptEnergy:       3500,
		GrowBase:        1,
	}
	rawPharaoh := appcombat.CalculateCreatureStats(pharaoh, 60)
	rawGuard := appcombat.CalculateCreatureStats(guard, 60)
	rawPharaoh.ID = 321
	rawGuard.ID = 322

	scaled := ApplyEncounterScale(689, []appcombat.NPCTemplateData{rawPharaoh, rawGuard})
	if scaled[0].Life != rawPharaoh.Life*4/100 {
		t.Fatalf("Pharaoh HP got %d, want %d (raw=%d)", scaled[0].Life, rawPharaoh.Life*4/100, rawPharaoh.Life)
	}
	if scaled[0].Attack != rawPharaoh.Attack*8/100 {
		t.Fatalf("Pharaoh Atk got %d, want %d (raw=%d)", scaled[0].Attack, rawPharaoh.Attack*8/100, rawPharaoh.Attack)
	}
	if scaled[0].Defense != rawPharaoh.Defense*10/100 {
		t.Fatalf("Pharaoh Def got %d, want %d (raw=%d)", scaled[0].Defense, rawPharaoh.Defense*10/100, rawPharaoh.Defense)
	}
	if scaled[1].Life != rawGuard.Life*1/100 {
		t.Fatalf("Pharaoh guard HP got %d, want %d (raw=%d)", scaled[1].Life, rawGuard.Life*1/100, rawGuard.Life)
	}
	if scaled[1].Attack != rawGuard.Attack*4/100 {
		t.Fatalf("Pharaoh guard Atk got %d, want %d (raw=%d)", scaled[1].Attack, rawGuard.Attack*4/100, rawGuard.Attack)
	}
	if scaled[1].Defense != rawGuard.Defense*8/100 {
		t.Fatalf("Pharaoh guard Def got %d, want %d (raw=%d)", scaled[1].Defense, rawGuard.Defense*8/100, rawGuard.Defense)
	}

	nonDT := ApplyEncounterScale(1823, []appcombat.NPCTemplateData{rawPharaoh})
	if nonDT[0].Life != rawPharaoh.Life || nonDT[0].Attack != rawPharaoh.Attack || nonDT[0].Defense != rawPharaoh.Defense {
		t.Fatal("non-Desert-Treasure boss stats must not be modified by M35")
	}
}

func TestCalcDesertTreasurePharaohReward_LevelsAndBoundary(t *testing.T) {
	cases := []struct {
		lv    int
		exp   int64
		money int64
	}{
		{60, 535500, 77039},
		{80, 841500, 210700},
		{100, 1309000, 481180},
		{120, 2210000, 963745},
	}
	for _, tc := range cases {
		r := calcPharaohReward(tc.lv, 0.99)
		if r.Exp != tc.exp || r.MoneyBind != tc.money {
			t.Fatalf("lv %d: got exp=%d money=%d, want exp=%d money=%d", tc.lv, r.Exp, r.MoneyBind, tc.exp, tc.money)
		}
	}
	r160 := calcPharaohReward(160, 0.99)
	r200 := calcPharaohReward(200, 0.99)
	if r200.Exp != r160.Exp || r200.MoneyBind != r160.MoneyBind {
		t.Fatalf("level >160 must cap at 160: r160=%+v r200=%+v", r160, r200)
	}

	win5122 := calcPharaohReward(60, 0.4999)
	if len(win5122.Items) != 2 || win5122.Items[1].TemplateID != 5122 {
		t.Fatalf("roll 0.4999 must award 5122, got %+v", win5122.Items)
	}
	miss5122 := calcPharaohReward(60, 0.5000)
	if len(miss5122.Items) != 1 || miss5122.Items[0].TemplateID != 4673 {
		t.Fatalf("roll 0.5000 must award only 4673, got %+v", miss5122.Items)
	}
}

func TestOnStageBattleEnd_VictoryOnlyAndSinglePharaohReward(t *testing.T) {
	ctx := context.Background()
	repo := newMemRepo()
	svc := NewService(repo)
	spec, _ := SpecByKey(DesertTreasureKey)
	run, _ := svc.CreateRun(ctx, spec, 1, 1, 1, []int64{1, 2})

	svc.OnStageBattleEnd(ctx, appcombat.StageBattleResult{
		StageKey: StageKeyDesertTreasure, InstanceRunID: run.ID, BossNID: 689, PlayerIDs: []int64{1, 2}, Won: false,
	}, func(context.Context, int64) int { return 60 }, func() float64 { return 0.1 })
	if p, _ := svc.ListPendingRewards(ctx, 1); len(p) != 0 {
		t.Fatal("losing Pharaoh must not queue reward")
	}

	svc.OnStageBattleEnd(ctx, appcombat.StageBattleResult{
		StageKey: StageKeyDesertTreasure, InstanceRunID: run.ID, BossNID: 689, PlayerIDs: []int64{1, 2}, Won: true,
	}, func(context.Context, int64) int { return 60 }, func() float64 { return 0.1 })
	if p, _ := svc.ListPendingRewards(ctx, 1); len(p) != 1 {
		t.Fatalf("expected 1 pending reward for player 1, got %d", len(p))
	}
	if _, err := svc.ClaimPendingReward(ctx, run.ID, 1); err != nil {
		t.Fatalf("ClaimPendingReward: %v", err)
	}
	svc.OnStageBattleEnd(ctx, appcombat.StageBattleResult{
		StageKey: StageKeyDesertTreasure, InstanceRunID: run.ID, BossNID: 689, PlayerIDs: []int64{1, 2}, Won: true,
	}, func(context.Context, int64) int { return 60 }, func() float64 { return 0.1 })
	if p, _ := svc.ListPendingRewards(ctx, 1); len(p) != 0 {
		t.Fatal("second Pharaoh kill must not grant another reward")
	}
}
