// Unit tests for FIX_22 loop quest milestone rewards, scaling, and 200-round boss pairing.
package quest

import (
	"context"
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
	if tid, qty := lookupLoopMilestoneItem(9, 100); tid != 1624 || qty != 2 {
		t.Fatalf("expected lid=9 round 100 milestone (1624, 2), got (%d, %d)", tid, qty)
	}
	if tid, qty := lookupLoopMilestoneItem(4, 10); tid != 1624 || qty != 1 {
		t.Fatalf("expected lid=4 round 10 milestone (1624, 1), got (%d, %d)", tid, qty)
	}

	rewards := map[string]interface{}{"exp": int64(1000)}
	svc.applyLoopMilestoneBonus(context.Background(), 1, 9, 5, rewards)
	if got := rewards["exp"].(int64); got != 1400 {
		t.Fatalf("expected round 5 scaled exp=1400 (+40%%), got %d", got)
	}
	_ = (&models.QuestTemplate{ID: 14001})
}
