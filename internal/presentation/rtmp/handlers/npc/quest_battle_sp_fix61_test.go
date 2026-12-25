// FIX_61 R1 test for notifyQuestBattleStarted (via tryHandleQuestBattleNPCClick): sends onUPP {currentSp: 150} before
// onBattleStart when the character's saved SP is 10.
package npc

import (
	"context"
	"sync"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appcombat "mcgame-server/internal/application/combat"
	appquest "mcgame-server/internal/application/quest"
	domainchar "mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/persistence/postgres"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type npcSPCall struct {
	method string
	args   []interface{}
}

type npcSPTransport struct {
	mu    sync.Mutex
	calls []npcSPCall
}

func (t *npcSPTransport) WriteCommand(_ context.Context, m string, a []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.calls = append(t.calls, npcSPCall{method: m, args: a})
	return nil
}
func (t *npcSPTransport) WriteCommandSync(ctx context.Context, m string, a []interface{}) error {
	return t.WriteCommand(ctx, m, a)
}
func (t *npcSPTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *npcSPTransport) WriteError(context.Context, int64, error) error        { return nil }
func (t *npcSPTransport) Kind() string                                          { return "mock" }
func (t *npcSPTransport) Close() error                                          { return nil }

type npcSPPetRepo struct{ domainpet.Repository }

func (npcSPPetRepo) FindByCharacterID(context.Context, int64) ([]*domainpet.Pet, error) {
	return nil, nil
}

func TestFIX61_R1_QuestBattleSendsFullSPBeforeBattleStart(t *testing.T) {
	char := &domainchar.Character{ID: 7, Name: "Hero", Level: 50, MapID: 1, MaxHP: 1000, CurrentHP: 1000, MaxMP: 500, CurrentMP: 500, MaxSP: 150, CurrentSP: 10}
	charRepo := memrepo.NewCharacters(char)
	gd := memrepo.GameData(t, map[string][]string{
		models.TableNpc:         {`{"id":475,"name":"Ke Vuong","type":20,"sub_type":"50|5418","subType":"50|5418"}`},
		models.TableCreature:    {`{"id":157,"name":"Ke Vuong","use_lv":18,"life":10000,"grow_base":1,"att_strength":10,"att_agility":10,"att_stamina":10,"att_intelligence":10}`},
		models.TableQuest:       {`{"id":5418,"name":"Kill","start_npc":475,"finish_npc":475,"startNPC":475,"finishNPC":475}`},
		models.TableNpcCreature: {`{"id":1,"nid":475,"cid":157,"level":18}`},
	})
	questRepo := &questBattleQuestRepo{active: []*domainquest.QuestProgress{{ID: 1, CharacterID: 7, QuestID: 5418, Status: domainquest.QuestStatusActive, Objectives: []domainquest.Objective{{Type: domainquest.ObjectiveKillMonster, Target: 157, Required: 1}}}}}
	combatSvc := appcombat.NewService(postgres.NewInMemoryBattleRepository(), nil, nil, charRepo, nil, npcSPPetRepo{}, zap.NewNop())
	combatSvc.SetGameDataManager(gd)
	questSvc := appquest.NewService(questRepo, zap.NewNop())
	questSvc.SetGameDataManager(gd)
	h := NewHandler(nil, appchar.NewService(charRepo, zap.NewNop()), questSvc, nil, nil, zap.NewNop())
	h.SetCombatService(combatSvc)
	h.SetGameDataManager(gd)

	tr := &npcSPTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	conn.SetCharacter("7")
	ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "7", Connection: conn}

	handled, _, err := h.tryHandleQuestBattleNPCClick(ctx, 7, 475)
	if !handled || err != nil {
		t.Fatalf("tryHandleQuestBattleNPCClick handled=%v err=%v", handled, err)
	}
	uppIdx, startIdx := -1, -1
	for i, c := range tr.calls {
		if c.method == "onUPP" {
			if p, ok := c.args[0].(map[string]interface{}); ok && p["currentSp"] == 150 && uppIdx == -1 {
				uppIdx = i
			}
		}
		if c.method == "onBattleStart" && startIdx == -1 {
			startIdx = i
		}
	}
	if uppIdx == -1 || startIdx == -1 || uppIdx >= startIdx {
		t.Fatalf("expected onUPP {currentSp: 150} before onBattleStart, got %v", tr.calls)
	}
}
