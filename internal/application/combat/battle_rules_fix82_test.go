// FIX_82 stage battle setup: kept boss health, shadows copied from the players, and the leader's health in the result.
package combat

import (
	"context"
	"testing"

	domaincombat "mcgame-server/internal/domain/combat"

	"go.uber.org/zap"
)

func TestBossKeepsLostHealthAndReportsWhatIsLeft(t *testing.T) {
	b := newStageTestBattle("city", 25, "stage")
	lead := b.GetParticipant("npc_0")
	lead.BossFlag, lead.MaxHP, lead.CurrentHP = 1, 1000, 1000
	b.BossCtx.Rules = &domaincombat.BattleRules{LeadHP: 400, PhaseHPPct: 50, ReflectPct: 20, PhaseSkills: [][]int{nil, {3727}}}
	applyBattleRules(b)
	if lead.CurrentHP != 400 || lead.MaxHP != 1000 || lead.ReflectPct != 20 {
		t.Fatalf("lead = %d/%d reflect %d", lead.CurrentHP, lead.MaxHP, lead.ReflectPct)
	}
	svc := NewService(newTestBattleRepo(), &testBattleLogRepo{}, nil, &testCharacterRepo{}, nil, nil, zap.NewNop())
	spy := &spyStageRecorder{}
	svc.SetStageBattleRecorder(spy)
	lead.CurrentHP = 250
	svc.EndBattle(context.Background(), b, domaincombat.SideEnemy)
	if spy.count() != 1 || spy.events[0].LeadHP != 250 {
		t.Fatalf("events = %+v", spy.events)
	}
}

func TestWithoutRulesNothingChanges(t *testing.T) {
	b := newStageTestBattle("city", 2, "stage")
	lead := b.GetParticipant("npc_0")
	lead.BossFlag, lead.MaxHP, lead.CurrentHP = 1, 1000, 1000
	applyBattleRules(b)
	if lead.CurrentHP != 1000 || lead.ReflectPct != 0 || lead.FocusID != "" {
		t.Fatalf("lead changed: %+v", lead)
	}
}

func TestShadowsCopyTheirPlayer(t *testing.T) {
	b := newStageTestBattle("city", 24, "stage")
	b.BossCtx.Rules = &domaincombat.BattleRules{Mirror: true}
	hero := b.GetParticipant("102")
	hero.MaxHP, hero.CurrentHP, hero.Attack, hero.Defense, hero.Level = 7000, 10, 800, 90, 88
	second := domaincombat.NewParticipant("npc_1", "Bóng", domaincombat.SideEnemy, true)
	second.EntityType, second.EntityID, second.ResCode, second.Position = domaincombat.ParticipantTypeCreature, 2359, 41, 12
	b.AddParticipant(second)
	applyBattleRules(b)
	if second.MaxHP != 7000 || second.CurrentHP != 7000 || second.Attack != 800 || second.Defense != 90 {
		t.Fatalf("shadow stats = %+v", second)
	}
	if second.FocusID != "102" || second.Side != domaincombat.SideEnemy || !second.IsNPC || second.EntityID != 2359 || second.ResCode != 41 || second.Position != 12 || second.ID != "npc_1" {
		t.Fatalf("shadow identity = %+v", second)
	}
	if hero.CurrentHP != 10 || hero.Side != domaincombat.SidePlayer {
		t.Fatal("the player was changed")
	}
}
