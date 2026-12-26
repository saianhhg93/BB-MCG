// Unit tests for FIX_22 loop quest boss pairing, updated for FIX_77 A1/A4 milestone table and rewards.
package quest

import (
	"testing"

	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func TestQuestLoop_BossPairingAndMilestones(t *testing.T) {
	svc := NewService(nil, zap.NewNop())
	if _, ok := svc.LoopBossSpec(14001); !ok {
		t.Fatalf("expected 200-round boss quest 14001 paired in loopBossByQuest")
	}
	if _, ok := svc.LoopBossSpec(14012); !ok {
		t.Fatalf("expected 200-round boss quest 14012 paired in loopBossByQuest")
	}
	g100, _ := rollLoopMilestoneDrops(9, 100, 100, nil, func(int) int { return 0 })
	if len(g100) != 1 || g100[0].TemplateID != 1662 || g100[0].Count != 1 {
		t.Fatalf("expected lid=9 round 100 milestone (1662, 1), got %+v", g100)
	}
	g10, _ := rollLoopMilestoneDrops(4, 10, 70, nil, func(int) int { return 99 })
	if len(g10) != 1 || g10[0].TemplateID != 4837 || g10[0].Count != 1 {
		t.Fatalf("expected lid=4 round 10 milestone (4837, 1), got %+v", g10)
	}
	r := CalcLoopRoundRewards(9, 100, 20)
	if r.CharExp != 82280 {
		t.Fatalf("expected lid=9 level=100 round=20 exp=82280, got %d", r.CharExp)
	}
	_ = (&models.QuestTemplate{ID: 14001})
}
