// Part A combat tests verifying stage battle recording without battlePlayEnd, loss/flee/timeout, and deduplication.
package combat

import (
	"context"
	"sync"
	"testing"
	"time"

	domaincombat "mcgame-server/internal/domain/combat"

	"go.uber.org/zap"
)

type spyStageRecorder struct {
	mu     sync.Mutex
	events []StageBattleResult
}

func (s *spyStageRecorder) OnStageBattleEnd(_ context.Context, ev StageBattleResult) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, ev)
}

func (s *spyStageRecorder) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.events)
}

func newStageTestBattle(stageKey string, floor int, source string) *domaincombat.Battle {
	b := domaincombat.NewBattle(domaincombat.BattleTypePVE, 79)
	b.ChannelID = 1
	b.BossCtx = &domaincombat.BossContext{
		BossNID:    2301,
		Source:     source,
		StageKey:   stageKey,
		StageFloor: floor,
	}
	p1 := domaincombat.NewParticipant("101", "HeroA", domaincombat.SidePlayer, false)
	p1.EntityType = domaincombat.ParticipantTypeCharacter
	p1.EntityID = 101
	p1.IsAlive = false
	p2 := domaincombat.NewParticipant("102", "HeroB", domaincombat.SidePlayer, false)
	p2.EntityType = domaincombat.ParticipantTypeCharacter
	p2.EntityID = 102
	p2.IsAlive = true
	e1 := domaincombat.NewParticipant("npc_0", "Boss", domaincombat.SideEnemy, true)
	e1.EntityType = domaincombat.ParticipantTypeCreature
	e1.EntityID = 2192
	b.AddParticipant(p1)
	b.AddParticipant(p2)
	b.AddParticipant(e1)
	b.Start()
	return b
}

func TestEndBattle_RecordsStageWinWithoutPlayEndAndDeduplicates(t *testing.T) {
	ctx := context.Background()
	svc := NewService(newTestBattleRepo(), &testBattleLogRepo{}, nil, &testCharacterRepo{}, nil, nil, zap.NewNop())
	svc.SetNowFunc(func() time.Time { return time.Unix(1700000000, 0) })
	spy := &spyStageRecorder{}
	svc.SetStageBattleRecorder(spy)

	b := newStageTestBattle("corridor", 3, "stage")
	svc.EndBattle(ctx, b, domaincombat.SidePlayer)
	svc.EndBattle(ctx, b, domaincombat.SidePlayer)

	if spy.count() != 1 {
		t.Fatalf("expected 1 stage record even after duplicate EndBattle, got %d", spy.count())
	}
	ev := spy.events[0]
	if !ev.Won || ev.StageKey != "corridor" || ev.StageFloor != 3 || len(ev.PlayerIDs) != 2 {
		t.Fatalf("unexpected stage event: %+v", ev)
	}

	bLoss := newStageTestBattle("corridor", 4, "stage")
	svc.EndBattle(ctx, bLoss, domaincombat.SideEnemy)
	if spy.count() != 2 || spy.events[1].Won {
		t.Fatalf("expected loss recorded as Won=false, got %+v", spy.events)
	}

	bFlee := newStageTestBattle("corridor", 5, "stage")
	bFlee.SetPlayerFled()
	svc.EndBattle(ctx, bFlee, domaincombat.SidePlayer)
	if spy.count() != 3 || spy.events[2].Won {
		t.Fatalf("expected fled battle recorded as Won=false, got %+v", spy.events)
	}

	bNPC := newStageTestBattle("corridor", 6, "schedule")
	svc.EndBattle(ctx, bNPC, domaincombat.SidePlayer)
	if spy.count() != 3 {
		t.Fatalf("non-stage battle must not record stage progress, got %d events", spy.count())
	}
}
