// FIX_89 Part D tests: dungeonrun.IsMapExpMultiEnabled scope and Quest 1850 group kill credit.
package combat

import (
	"context"
	"encoding/json"
	"testing"

	"mcgame-server/internal/application/dungeonrun"
	appquest "mcgame-server/internal/application/quest"
	combatdomain "mcgame-server/internal/domain/combat"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

type memQuest1850Repo struct {
	progress map[int64]*domainquest.QuestProgress
}

func (r *memQuest1850Repo) FindByID(context.Context, int64) (*domainquest.QuestProgress, error) {
	return nil, nil
}
func (r *memQuest1850Repo) FindByCharacterAndQuest(_ context.Context, charID int64, questID int) (*domainquest.QuestProgress, error) {
	if q := r.progress[charID]; q != nil && q.QuestID == questID {
		return q, nil
	}
	return nil, nil
}
func (r *memQuest1850Repo) FindByCharacterID(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	return nil, nil
}
func (r *memQuest1850Repo) FindActiveByCharacter(_ context.Context, charID int64) ([]*domainquest.QuestProgress, error) {
	if q := r.progress[charID]; q != nil {
		return []*domainquest.QuestProgress{q}, nil
	}
	return nil, nil
}
func (r *memQuest1850Repo) FindCompletedByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	return nil, nil
}
func (r *memQuest1850Repo) FindAllByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	return nil, nil
}
func (r *memQuest1850Repo) GetCompletedQuestIDs(context.Context, int64) ([]int, error) {
	return nil, nil
}
func (r *memQuest1850Repo) RecordHistory(context.Context, *domainquest.QuestHistory) error {
	return nil
}
func (r *memQuest1850Repo) Save(_ context.Context, q *domainquest.QuestProgress) error {
	r.progress[q.CharacterID] = q
	return nil
}
func (r *memQuest1850Repo) Update(_ context.Context, q *domainquest.QuestProgress) error {
	r.progress[q.CharacterID] = q
	return nil
}
func (r *memQuest1850Repo) Delete(context.Context, int64) error { return nil }

func TestMatDao_IsMapExpMultiEnabledScope(t *testing.T) {
	for _, id := range []int{140106, 140105, 140104} {
		if !dungeonrun.IsMapExpMultiEnabled(id) {
			t.Fatalf("expected IsMapExpMultiEnabled(%d)=true", id)
		}
	}
	for _, id := range []int{576, 516, 577, 15, 9} {
		if dungeonrun.IsMapExpMultiEnabled(id) {
			t.Fatalf("expected IsMapExpMultiEnabled(%d)=false", id)
		}
	}
}

func TestMatDao_Quest1850GroupKillCredit(t *testing.T) {
	logger := zap.NewNop()
	gd := gamedata.NewManager(nil, logger)
	qRows, _ := json.Marshal([]models.QuestTemplate{
		{ID: 1850, Name: "Mật Đạo Phản Kích Chiến", Type: 6, MinLevel: 30, MaxLevel: 160, StartNPC: 277, FinishNPC: 277},
	})
	var rows []json.RawMessage
	_ = json.Unmarshal(qRows, &rows)
	_ = gd.GetCache().LoadTable(models.TableQuest, rows)

	qRepo := &memQuest1850Repo{progress: map[int64]*domainquest.QuestProgress{}}
	for _, cid := range []int64{1, 2} {
		qRepo.progress[cid] = &domainquest.QuestProgress{
			ID:          cid,
			CharacterID: cid,
			QuestID:     1850,
			Status:      domainquest.QuestStatusActive,
			Objectives: []domainquest.Objective{
				{Type: domainquest.ObjectiveKillMonster, Target: 448, Required: 100},
				{Type: domainquest.ObjectiveKillMonster, Target: 449, Required: 100},
				{Type: domainquest.ObjectiveKillMonster, Target: 450, Required: 100},
				{Type: domainquest.ObjectiveKillMonster, Target: 451, Required: 100},
			},
		}
	}
	qSvc := appquest.NewService(qRepo, logger)
	qSvc.SetGameDataManager(gd)
	h := &Handler{questService: qSvc, logger: logger}

	b12 := combatdomain.NewBattle(combatdomain.BattleTypePVE, 140106)
	b12.Result = &combatdomain.BattleResult{WinnerSide: combatdomain.SidePlayer}
	b12.AddParticipant(&combatdomain.Participant{ID: "npc_1", Side: combatdomain.SideEnemy, IsNPC: true, EntityType: combatdomain.ParticipantTypeCreature, EntityID: 448, IsAlive: false})
	b12.AddParticipant(&combatdomain.Participant{ID: "npc_2", Side: combatdomain.SideEnemy, IsNPC: true, EntityType: combatdomain.ParticipantTypeCreature, EntityID: 449, IsAlive: false})

	for _, cid := range []int64{1, 2} {
		h.collectQuestKillUpdates(context.Background(), cid, b12)
	}
	for _, cid := range []int64{1, 2} {
		qp := qRepo.progress[cid]
		if qp.Objectives[0].Current != 1 || qp.Objectives[1].Current != 1 {
			t.Fatalf("member %d quest 1850 not credited: %+v", cid, qp.Objectives)
		}
	}

	b3 := combatdomain.NewBattle(combatdomain.BattleTypePVE, 140104)
	b3.Result = &combatdomain.BattleResult{WinnerSide: combatdomain.SidePlayer}
	b3.AddParticipant(&combatdomain.Participant{ID: "npc_1", Side: combatdomain.SideEnemy, IsNPC: true, EntityType: combatdomain.ParticipantTypeCreature, EntityID: 723, IsAlive: false})
	b3.AddParticipant(&combatdomain.Participant{ID: "npc_2", Side: combatdomain.SideEnemy, IsNPC: true, EntityType: combatdomain.ParticipantTypeCreature, EntityID: 727, IsAlive: false})
	for _, cid := range []int64{1, 2} {
		h.collectQuestKillUpdates(context.Background(), cid, b3)
	}
	for _, cid := range []int64{1, 2} {
		qp := qRepo.progress[cid]
		if qp.Objectives[0].Current != 1 || qp.Objectives[1].Current != 1 || qp.Objectives[2].Current != 0 || qp.Objectives[3].Current != 0 {
			t.Fatalf("floor 3 creatures must not advance quest 1850 for member %d: %+v", cid, qp.Objectives)
		}
	}
}
