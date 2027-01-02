// Review probe: loop boss summon cleanup and turn-in message through the real cached quest repository.
package quest

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	domainquest "mcgame-server/internal/domain/quest"
	domainskill "mcgame-server/internal/domain/skill"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/cache"

	"go.uber.org/zap"
)

type pbChars struct{ domainchar.Repository }

func (pbChars) FindByID(_ context.Context, id int64) (*domainchar.Character, error) {
	return &domainchar.Character{ID: id, Level: 50}, nil
}
func (pbChars) Update(context.Context, *domainchar.Character) error { return nil }

type pbItems struct{ domainitem.Repository }

func (pbItems) FindByCharacterID(context.Context, int64) ([]*domainitem.Item, error) { return nil, nil }

type pbSkills struct{ domainskill.Repository }

func (pbSkills) FindByCharacterID(context.Context, int64) ([]*domainskill.CharacterSkill, error) {
	return nil, nil
}

type pbPets struct{ domainpet.Repository }

func (pbPets) FindByCharacterID(context.Context, int64) ([]*domainpet.Pet, error) { return nil, nil }

func TestProbeLoopBossAfterAbandon(t *testing.T) {
	ctx := context.Background()
	manager := newLoopBossTestNPCManager(t, []models.NpcTemplate{{ID: 1143, Name: "Phi Tac", Type: 19, ResCode: 111}})
	db := newQuestTestQuestRepo()
	pc := cache.NewPlayerCache(pbChars{}, pbItems{}, pbSkills{}, pbPets{}, db, nil, zap.NewNop())
	if _, err := pc.LoadPlayer(ctx, 1); err != nil {
		t.Fatal(err)
	}
	repo := cache.NewCachedQuestRepository(pc, db)
	loops := newFakeLoopRepo()
	svc := NewService(repo, zap.NewNop())
	svc.SetGameDataManager(manager)
	svc.SetLoopRepository(loops)
	loops.states[1] = map[int]*domainquest.LoopState{4: {CharacterID: 1, LoopID: 4, Active: true, ActiveQuestID: 4671}}
	fresh := func() {
		q := domainquest.NewQuestProgress(1, 4671, []domainquest.Objective{{Type: domainquest.ObjectiveKillMonster, Target: 775, Required: 1}})
		if err := repo.Save(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	fresh()
	if _, err := svc.SummonLoopBoss(ctx, 1, 2263, 3, 100, 100); err != nil {
		t.Fatal(err)
	}
	if err := svc.AbandonQuest(ctx, 1, 4671); err != nil {
		t.Fatal(err)
	}
	if err := pc.SavePlayer(ctx, 1); err != nil {
		t.Fatal(err)
	}
	svc.ActiveLoopBossForScene(ctx, 1, 3)
	fresh()
	if got := svc.ActiveLoopBossForScene(ctx, 1, 3); len(got) != 0 {
		t.Errorf("boss returns without a new order item: %+v", got)
	}
}

func TestProbeTurnInMessage(t *testing.T) {
	ctx := context.Background()
	db := newQuestTestQuestRepo()
	pc := cache.NewPlayerCache(pbChars{}, pbItems{}, pbSkills{}, pbPets{}, db, nil, zap.NewNop())
	if _, err := pc.LoadPlayer(ctx, 1); err != nil {
		t.Fatal(err)
	}
	svc := NewService(cache.NewCachedQuestRepository(pc, db), zap.NewNop())
	_, _, err := svc.CompleteQuest(ctx, 1, 999)
	if got := RuleErrorMessage(err); got != MsgQuestNotReady {
		t.Errorf("message = %q, want %q (err %v)", got, MsgQuestNotReady, err)
	}
}
