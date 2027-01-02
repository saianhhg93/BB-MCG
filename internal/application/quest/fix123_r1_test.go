// FIX_123 review round 1 (R1) tests covering transient DB errors on loop boss lookup
// and MsgQuestNotReady mapping when turning in a missing loop child quest.
package quest

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/cache"

	"go.uber.org/zap"
)

type errInjectQuestRepo struct {
	domainquest.Repository
	findErr error
}

func (r *errInjectQuestRepo) FindByCharacterAndQuest(ctx context.Context, charID int64, questID int) (*domainquest.QuestProgress, error) {
	if r.findErr != nil {
		return nil, r.findErr
	}
	return r.Repository.FindByCharacterAndQuest(ctx, charID, questID)
}

func TestFIX123R1_LoopBossKeptOnTransientQuestDBError(t *testing.T) {
	ctx := context.Background()
	manager := newLoopBossTestNPCManager(t, []models.NpcTemplate{{ID: 1143, Name: "Phi Tac", Type: 19, ResCode: 111}})
	db := newQuestTestQuestRepo()
	q := domainquest.NewQuestProgress(1, 4671, []domainquest.Objective{{Type: domainquest.ObjectiveKillMonster, Target: 775, Required: 1}})
	if err := db.Save(ctx, q); err != nil {
		t.Fatal(err)
	}
	wrapped := &errInjectQuestRepo{Repository: db}
	loops := newFakeLoopRepo()
	loops.states[1] = map[int]*domainquest.LoopState{4: {CharacterID: 1, LoopID: 4, Active: true, ActiveQuestID: 4671}}

	svc := NewService(wrapped, zap.NewNop())
	svc.SetGameDataManager(manager)
	svc.SetLoopRepository(loops)

	if _, err := svc.SummonLoopBoss(ctx, 1, 2263, 3, 100, 100); err != nil {
		t.Fatal(err)
	}

	wrapped.findErr = errors.New("db connection reset")
	if got := svc.ActiveLoopBossForScene(ctx, 1, 3); len(got) != 0 {
		t.Fatalf("expected no boss entry during transient DB error, got %+v", got)
	}

	wrapped.findErr = nil
	if got := svc.ActiveLoopBossForScene(ctx, 1, 3); len(got) != 1 || got[0].NpcID != 1143 {
		t.Fatalf("transient DB error must not clear summoned boss: got %+v", got)
	}
}

func TestFIX123R1_CompleteMissingLoopChildReturnsMsgQuestNotReady(t *testing.T) {
	ctx := context.Background()
	manager := newLoopBossTestNPCManager(t, []models.NpcTemplate{{ID: 1143, Name: "Phi Tac", Type: 19, ResCode: 111}})
	loopChild, _ := json.Marshal(models.QuestTemplate{ID: 4671, Name: "LoopChild", Type: 7, SubType: "7-4"})
	if err := manager.GetCache().LoadTable(models.TableQuest, []json.RawMessage{loopChild}); err != nil {
		t.Fatal(err)
	}
	db := newQuestTestQuestRepo()
	pc := cache.NewPlayerCache(pbChars{}, pbItems{}, pbSkills{}, pbPets{}, db, nil, zap.NewNop())
	if _, err := pc.LoadPlayer(ctx, 1); err != nil {
		t.Fatal(err)
	}
	cachedRepo := cache.NewCachedQuestRepository(pc, db)
	loops := newFakeLoopRepo()
	loops.states[1] = map[int]*domainquest.LoopState{4: {CharacterID: 1, LoopID: 4, Active: true, ActiveQuestID: 4671}}

	svc := NewService(cachedRepo, zap.NewNop())
	svc.SetGameDataManager(manager)
	svc.SetLoopRepository(loops)

	_, _, err := svc.CompleteQuest(ctx, 1, 4671)
	if got := RuleErrorMessage(err); got != MsgQuestNotReady {
		t.Fatalf("missing loop child message = %q, want %q (err %v)", got, MsgQuestNotReady, err)
	}

	transient := errors.New("db timeout")
	errSvc := NewService(&errInjectQuestRepo{Repository: cachedRepo, findErr: transient}, zap.NewNop())
	errSvc.SetGameDataManager(manager)
	errSvc.SetLoopRepository(loops)
	_, _, err = errSvc.CompleteQuest(ctx, 1, 4671)
	if !errors.Is(err, transient) {
		t.Fatalf("expected transient DB error preserved, got %v", err)
	}
}
