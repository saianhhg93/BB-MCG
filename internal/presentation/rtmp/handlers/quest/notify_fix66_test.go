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

func TestFIX66A1_PushQuestProgressDedupsFinishNPC(t *testing.T) {
	gd := gamedata.NewManager(nil, zap.NewNop())
	q1, _ := json.Marshal(models.QuestTemplate{ID: 1001, Name: "Q1", FinishNPC: 272})
	q2, _ := json.Marshal(models.QuestTemplate{ID: 1002, Name: "Q2", FinishNPC: 272})
	if err := gd.GetCache().LoadTable(models.TableQuest, []json.RawMessage{q1, q2}); err != nil {
		t.Fatalf("load quests: %v", err)
	}
	repo := &notifyTestRepo{
		quests: []*domainquest.QuestProgress{
			{CharacterID: 1, QuestID: 1001, Status: domainquest.QuestStatusActive, Objectives: []domainquest.Objective{{Type: domainquest.ObjectiveKillMonster, Target: 1, Required: 1, Current: 1}}},
			{CharacterID: 1, QuestID: 1002, Status: domainquest.QuestStatusActive, Objectives: []domainquest.Objective{{Type: domainquest.ObjectiveKillMonster, Target: 2, Required: 1, Current: 1}}},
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

	helper.PushQuestProgress(ctx, 1)

	npcStateCalls := 0
	for _, c := range tr.calls {
		if c.method == "onSetNpcState" && len(c.args) > 0 && c.args[0] == 272 {
			npcStateCalls++
		}
	}
	if npcStateCalls != 1 {
		t.Fatalf("expected onSetNpcState for NPC 272 exactly once, got %d", npcStateCalls)
	}
}
