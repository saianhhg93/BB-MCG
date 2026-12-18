// Regression tests for FIX_28 LoopBossSummon persistence across server restarts and explicit cleanup.
package quest

import (
	"context"
	"testing"

	domainquest "mcgame-server/internal/domain/quest"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func TestLoopBossSummon_PersistsAcrossRestartAndClears(t *testing.T) {
	ctx := context.Background()
	npcTpl := models.NpcTemplate{ID: 1143, Name: "Phi Tac", Type: 19, PosX: 500, PosY: 600, ResCode: 12345}
	manager := newLoopBossTestNPCManager(t, []models.NpcTemplate{npcTpl})
	questRepo := newQuestTestQuestRepo()
	loopRepo := newFakeLoopRepo()
	featureRepo := &atFeatRepo{states: make(map[string]*domainfeature.CharacterFeatureState)}

	loopRepo.states[1] = map[int]*domainquest.LoopState{
		4: {CharacterID: 1, LoopID: 4, Active: true, ActiveQuestID: 4671},
	}
	progress := domainquest.NewQuestProgress(1, 4671, []domainquest.Objective{
		{Type: domainquest.ObjectiveKillMonster, Target: 775, Required: 1, Current: 0},
	})
	if err := questRepo.Save(ctx, progress); err != nil {
		t.Fatalf("save progress: %v", err)
	}

	svc1 := NewService(questRepo, zap.NewNop())
	svc1.SetGameDataManager(manager)
	svc1.SetLoopRepository(loopRepo)
	svc1.SetFeatureStateRepository(featureRepo)
	if _, err := svc1.SummonLoopBoss(ctx, 1, 2263, 3, 200, 220); err != nil {
		t.Fatalf("SummonLoopBoss: %v", err)
	}

	svc2 := NewService(questRepo, zap.NewNop())
	svc2.SetGameDataManager(manager)
	svc2.SetLoopRepository(loopRepo)
	svc2.SetFeatureStateRepository(featureRepo)

	entries := svc2.ActiveLoopBossForScene(ctx, 1, 3)
	if len(entries) != 1 || entries[0].NpcID != 1143 {
		t.Fatalf("expected persisted LoopBoss after restart, got %+v", entries)
	}

	svc2.ClearLoopBossSummonWithContext(ctx, 1)
	if entriesAfter := svc2.ActiveLoopBossForScene(ctx, 1, 3); len(entriesAfter) != 0 {
		t.Fatalf("expected no LoopBoss after ClearLoopBossSummonWithContext, got %+v", entriesAfter)
	}
}
