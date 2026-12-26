package combat

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	appquest "mcgame-server/internal/application/quest"
	combatdomain "mcgame-server/internal/domain/combat"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type q2QuestRepo struct {
	domainquest.Repository
	mu     sync.Mutex
	quests []*domainquest.QuestProgress
}

func (r *q2QuestRepo) FindActiveByCharacter(_ context.Context, charID int64) ([]*domainquest.QuestProgress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*domainquest.QuestProgress
	for _, q := range r.quests {
		if q.CharacterID == charID {
			out = append(out, q)
		}
	}
	return out, nil
}
func (r *q2QuestRepo) Update(context.Context, *domainquest.QuestProgress) error { return nil }

func TestFIX66A2_EndBattleDoesNotSendDuplicateOnAddChaQuest(t *testing.T) {
	started := time.Now().Add(-5 * time.Second)
	b := combatdomain.NewBattle(combatdomain.BattleTypePVE, 1)
	b.ID = "b-q2-fix66"
	b.StartedAt = &started
	p := combatdomain.NewParticipant("7", "Hero", combatdomain.SidePlayer, false)
	p.EntityID = 7
	p.EntityType = combatdomain.ParticipantTypeCharacter
	p.CurrentHP, p.MaxHP = 500, 1000
	e := combatdomain.NewParticipant("e1", "Wolf", combatdomain.SideEnemy, true)
	e.EntityID = 88
	e.EntityType = combatdomain.ParticipantTypeCreature
	b.AddParticipant(p)
	b.AddParticipant(e)
	b.End(&combatdomain.BattleResult{
		WinnerSide:       combatdomain.SidePlayer,
		CharacterRewards: map[int64]*combatdomain.CharacterReward{7: {ExpReward: 10, MoneyReward: 5}},
		ItemRewards:      []combatdomain.ItemDrop{},
		PetRewards:       []combatdomain.PetReward{},
	})

	h, ctx, tr := newFix54BattleHandler(t, "rtmp", b, nil)
	qRaw, _ := json.Marshal(models.QuestTemplate{ID: 5001, Name: "Kill Wolf", FinishNPC: 272})
	_ = h.gameData.GetCache().LoadTable(models.TableQuest, []json.RawMessage{qRaw})
	qRepo := &q2QuestRepo{
		quests: []*domainquest.QuestProgress{
			{
				ID:          1,
				CharacterID: 7,
				QuestID:     5001,
				Status:      domainquest.QuestStatusActive,
				Objectives: []domainquest.Objective{
					{Type: domainquest.ObjectiveKillMonster, Target: 88, Required: 2, Current: 0},
				},
			},
		},
	}
	qs := appquest.NewService(qRepo, zap.NewNop())
	qs.SetGameDataManager(h.gameData)
	h.questService = qs

	if _, err := h.EndBattle(ctx, []interface{}{b.ID}); err != nil {
		t.Fatalf("EndBattle err=%v", err)
	}
	if tr.hasMethod("onAddChaQuest") {
		t.Fatalf("EndBattle must not send duplicate onAddChaQuest")
	}
	if !tr.hasMethod("onUpdateQuestKill") {
		t.Fatalf("EndBattle must send onUpdateQuestKill")
	}
}

func TestFIX66A3_PartyReplayAndOutsiderGuard(t *testing.T) {
	started := time.Now().Add(-5 * time.Second)
	b := combatdomain.NewBattle(combatdomain.BattleTypePVE, 1)
	b.ID = "b-q12-party"
	b.StartedAt = &started
	for _, id := range []int64{7, 8} {
		p := combatdomain.NewParticipant("p", "Hero", combatdomain.SidePlayer, false)
		p.EntityID = id
		p.EntityType = combatdomain.ParticipantTypeCharacter
		p.CurrentHP, p.MaxHP = 500, 1000
		b.AddParticipant(p)
	}
	e := combatdomain.NewParticipant("e1", "Wolf", combatdomain.SideEnemy, true)
	e.EntityID = 88
	e.EntityType = combatdomain.ParticipantTypeCreature
	b.AddParticipant(e)
	b.End(&combatdomain.BattleResult{
		WinnerSide: combatdomain.SidePlayer,
		CharacterRewards: map[int64]*combatdomain.CharacterReward{
			7: {ExpReward: 10, MoneyReward: 5},
			8: {ExpReward: 10, MoneyReward: 5},
		},
		ItemRewards: []combatdomain.ItemDrop{},
		PetRewards:  []combatdomain.PetReward{},
	})

	h, ctxA, _ := newFix54BattleHandler(t, "rtmp", b, nil)
	qRaw, _ := json.Marshal(models.QuestTemplate{ID: 5001, Name: "Kill Wolf", FinishNPC: 272})
	_ = h.gameData.GetCache().LoadTable(models.TableQuest, []json.RawMessage{qRaw})
	qA := &domainquest.QuestProgress{
		ID: 1, CharacterID: 7, QuestID: 5001, Status: domainquest.QuestStatusActive,
		Objectives: []domainquest.Objective{{Type: domainquest.ObjectiveKillMonster, Target: 88, Required: 5, Current: 0}},
	}
	qB := &domainquest.QuestProgress{
		ID: 2, CharacterID: 8, QuestID: 5001, Status: domainquest.QuestStatusActive,
		Objectives: []domainquest.Objective{{Type: domainquest.ObjectiveKillMonster, Target: 88, Required: 5, Current: 0}},
	}
	qRepo := &q2QuestRepo{quests: []*domainquest.QuestProgress{qA, qB}}
	qs := appquest.NewService(qRepo, zap.NewNop())
	qs.SetGameDataManager(h.gameData)
	h.questService = qs

	connOutsider := rtmp.NewConnection(3, nil, nil, zap.NewNop())
	connOutsider.SetTransport(&fix54CaptureTransport{})
	connOutsider.SetCharacter("999")
	connOutsider.SetBattleID(b.ID)
	ctxOutsider := &rtmp.RPCContext{Context: context.Background(), ConnID: 3, CharacterID: "999", Connection: connOutsider}
	if res, _ := h.EndBattle(ctxOutsider, []interface{}{b.ID}); res.(map[string]interface{})["success"] != false {
		t.Fatalf("outsider must be rejected, got %#v", res)
	}

	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = h.EndBattle(ctxA, []interface{}{b.ID})
		}()
	}
	wg.Wait()
	if qA.Objectives[0].Current != 1 {
		t.Fatalf("player A kill count after 5 calls = %d, want 1", qA.Objectives[0].Current)
	}

	connB := rtmp.NewConnection(2, nil, nil, zap.NewNop())
	connB.SetTransport(&fix54CaptureTransport{})
	connB.SetCharacter("8")
	connB.SetBattleID(b.ID)
	ctxB := &rtmp.RPCContext{Context: context.Background(), ConnID: 2, CharacterID: "8", Connection: connB}
	if _, err := h.EndBattle(ctxB, []interface{}{b.ID}); err != nil {
		t.Fatalf("player B EndBattle err=%v", err)
	}
	if qB.Objectives[0].Current != 1 {
		t.Fatalf("player B kill count = %d, want 1", qB.Objectives[0].Current)
	}
}
