package quest

import (
	"context"
	"encoding/json"
	"testing"

	appquest "mcgame-server/internal/application/quest"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type notifyTestRepo struct {
	domainquest.Repository
	quests []*domainquest.QuestProgress
}

func (r *notifyTestRepo) FindActiveByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	return r.quests, nil
}
func (r *notifyTestRepo) FindCompletedByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	return nil, nil
}

type notifyTestTransport struct {
	calls []notifyTestCall
}

type notifyTestCall struct {
	method string
	args   []interface{}
}

func (t *notifyTestTransport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	t.calls = append(t.calls, notifyTestCall{method: method, args: args})
	return nil
}
func (t *notifyTestTransport) WriteCommandSync(_ context.Context, method string, args []interface{}) error {
	t.calls = append(t.calls, notifyTestCall{method: method, args: args})
	return nil
}
func (t *notifyTestTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *notifyTestTransport) WriteError(context.Context, int64, error) error        { return nil }
func (t *notifyTestTransport) Kind() string                                          { return "mock" }
func (t *notifyTestTransport) Close() error                                          { return nil }

func TestFIX66A1_PushCollectQuestNpcStatesZeroOnAddChaQuestAndDedup(t *testing.T) {
	gd := gamedata.NewManager(nil, zap.NewNop())
	q1, _ := json.Marshal(models.QuestTemplate{ID: 1001, Name: "Q1", FinishNPC: 272})
	q2, _ := json.Marshal(models.QuestTemplate{ID: 1002, Name: "Q2", FinishNPC: 272})
	q3, _ := json.Marshal(models.QuestTemplate{ID: 1003, Name: "Q3", FinishNPC: 273})
	q4, _ := json.Marshal(models.QuestTemplate{ID: 1004, Name: "Q4", FinishNPC: 274})
	q5, _ := json.Marshal(models.QuestTemplate{ID: 1005, Name: "Q5", FinishNPC: 275})
	if err := gd.GetCache().LoadTable(models.TableQuest, []json.RawMessage{q1, q2, q3, q4, q5}); err != nil {
		t.Fatalf("load quests: %v", err)
	}
	repo := &notifyTestRepo{
		quests: []*domainquest.QuestProgress{
			{CharacterID: 1, QuestID: 1001, Status: domainquest.QuestStatusActive, Objectives: []domainquest.Objective{{Type: domainquest.ObjectiveCollectItem, Target: 1, Required: 1, Current: 1}}},
			{CharacterID: 1, QuestID: 1002, Status: domainquest.QuestStatusActive, Objectives: []domainquest.Objective{{Type: domainquest.ObjectiveCollectItem, Target: 2, Required: 1, Current: 0}}},
			{CharacterID: 1, QuestID: 1003, Status: domainquest.QuestStatusActive, Objectives: []domainquest.Objective{{Type: domainquest.ObjectiveKillMonster, Target: 3, Required: 1, Current: 0}}},
			{CharacterID: 1, QuestID: 1004, Status: domainquest.QuestStatusActive, Objectives: []domainquest.Objective{{Type: domainquest.ObjectiveKillMonster, Target: 4, Required: 1, Current: 0}}},
			{CharacterID: 1, QuestID: 1005, Status: domainquest.QuestStatusActive, Objectives: []domainquest.Objective{{Type: domainquest.ObjectiveKillMonster, Target: 5, Required: 1, Current: 0}}},
		},
	}
	qs := appquest.NewService(repo, zap.NewNop())
	qs.SetGameDataManager(gd)
	helper := NewQuestNotifyHelper(qs, gd, zap.NewNop())
	tr := &notifyTestTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetSceneInfo(9, 1)
	conn.SetTransport(tr)
	ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "1", Connection: conn}

	for i := 0; i < 10; i++ {
		helper.PushCollectQuestNpcStates(ctx, 1)
	}

	addQuestCalls := 0
	npc272State104 := 0
	for _, c := range tr.calls {
		if c.method == "onAddChaQuest" {
			addQuestCalls++
		}
		if c.method == "onSetNpcState" && len(c.args) >= 2 && c.args[0] == 272 && c.args[1] == 104 {
			npc272State104++
		}
	}
	if addQuestCalls != 0 {
		t.Fatalf("expected 0 onAddChaQuest calls, got %d", addQuestCalls)
	}
	if npc272State104 != 1 {
		t.Fatalf("expected exactly 1 onSetNpcState(272, 104), got %d", npc272State104)
	}

	conn.SetSceneInfo(10, 1)
	helper.PushCollectQuestNpcStates(ctx, 1)
	npc272State104 = 0
	for _, c := range tr.calls {
		if c.method == "onSetNpcState" && len(c.args) >= 2 && c.args[0] == 272 && c.args[1] == 104 {
			npc272State104++
		}
	}
	if npc272State104 != 2 {
		t.Fatalf("expected cache cleared on map change (total 2 pushes), got %d", npc272State104)
	}
}
