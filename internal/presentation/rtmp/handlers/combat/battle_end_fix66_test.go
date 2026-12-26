package combat

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	appquest "mcgame-server/internal/application/quest"
	combatdomain "mcgame-server/internal/domain/combat"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

type q2QuestRepo struct {
	domainquest.Repository
	quests []*domainquest.QuestProgress
}

func (r *q2QuestRepo) FindActiveByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	return r.quests, nil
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
