// FIX_118: quest NPCs of type 10 show their quest list unless an unfinished quest needs a fight with them.
package npc

import (
	"context"
	"encoding/json"
	"sync"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appcombat "mcgame-server/internal/application/combat"
	appquest "mcgame-server/internal/application/quest"
	domainchar "mcgame-server/internal/domain/character"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type fix118Transport struct {
	mu    sync.Mutex
	calls map[string][]interface{}
}

func (t *fix118Transport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.calls[method] = args
	return nil
}
func (t *fix118Transport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.WriteCommand(ctx, method, args)
}
func (t *fix118Transport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *fix118Transport) WriteError(context.Context, int64, error) error        { return nil }
func (t *fix118Transport) Close() error                                          { return nil }
func (t *fix118Transport) Kind() string                                          { return "mock" }

func TestFix118_QuestNPCFightsOnlyWhenAQuestNeedsIt(t *testing.T) {
	kill := func(target, current int) domainquest.Objective {
		return domainquest.Objective{Type: domainquest.ObjectiveKillMonster, Target: target, Required: 1, Current: current}
	}
	collect := func(target, current int) domainquest.Objective {
		return domainquest.Objective{Type: domainquest.ObjectiveCollectItem, Target: target, Required: 1, Current: current}
	}
	cases := []struct {
		name       string
		subType    string
		questID    int
		objectives []domainquest.Objective
		wantBattle bool
	}{
		{"no active quest shows quest list", "3247", 0, nil, false},
		{"unrelated quest shows quest list", "3247", 900, []domainquest.Objective{kill(999, 0)}, false},
		{"listed kill quest fights", "3247", 3247, []domainquest.Objective{kill(43, 0)}, true},
		{"listed item quest fights", "3247", 3247, []domainquest.Objective{collect(700, 0)}, true},
		{"kill done item missing fights", "3247", 3247, []domainquest.Objective{kill(43, 1), collect(700, 0)}, true},
		{"listed quest done shows quest list", "3247", 3247, []domainquest.Objective{kill(43, 1), collect(700, 1)}, false},
		{"unlisted quest killing its creature fights", "3247", 901, []domainquest.Objective{kill(43, 0)}, true},
		{"unlisted quest looting its creature fights", "3247", 182, []domainquest.Objective{collect(592, 0)}, true},
		{"unlisted loot already owned shows quest list", "3247", 182, []domainquest.Objective{collect(592, 1)}, false},
		{"unlisted quest capturing its creature fights", "3247", 69, []domainquest.Objective{{Type: domainquest.ObjectiveSubmitPet, Target: 43, Required: 1}}, true},
		{"several listed quests", "1839|1840|1841", 1841, []domainquest.Objective{collect(700, 0)}, true},
		{"map boss all", "all", 0, nil, true},
		{"map boss minus one", "-1", 0, nil, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var active []*domainquest.QuestProgress
			if tc.questID > 0 {
				active = append(active, &domainquest.QuestProgress{CharacterID: 1, QuestID: tc.questID, Status: domainquest.QuestStatusActive, Objectives: tc.objectives})
			}
			handler, battles, transport, ctx := newFix118Bench(t, tc.subType, active)
			if _, err := handler.ClickNpc(ctx, []interface{}{float64(462)}); err != nil {
				t.Fatalf("ClickNpc: %v", err)
			}
			if got := len(battles.battles) > 0; got != tc.wantBattle {
				t.Fatalf("battle started = %v, want %v", got, tc.wantBattle)
			}
			args, gotList := transport.calls["npcFuncInit"]
			if gotList == tc.wantBattle {
				t.Fatalf("npcFuncInit sent = %v, want %v", gotList, !tc.wantBattle)
			}
			if gotList {
				list := args[0].(map[string]interface{})["npcQuest"].(map[string]interface{})["list"].(map[string]interface{})
				if _, ok := list["180"]; !ok {
					t.Fatalf("quest 180 missing from list %v", list)
				}
			}
		})
	}
}

func newFix118Bench(t *testing.T, subType string, active []*domainquest.QuestProgress) (*Handler, *questBattleRepo, *fix118Transport, *infrartmp.RPCContext) {
	t.Helper()
	data := gamedata.NewManager(nil, zap.NewNop())
	load := func(table string, rows ...interface{}) {
		raw := make([]json.RawMessage, 0, len(rows))
		for _, row := range rows {
			raw = append(raw, mustQuestBattleJSON(t, row))
		}
		if err := data.GetCache().LoadTable(table, raw); err != nil {
			t.Fatalf("load %s: %v", table, err)
		}
	}
	load(models.TableNpc, &models.NpcTemplate{ID: 462, Name: "NPC", Type: 10, SubType: subType})
	load(models.TableCreature, &models.CreatureTemplate{ID: 43, Name: "Creature", UseLv: 5, Life: 1000, GrowBase: 1, AttStrength: 5, AttAgility: 5, AttStamina: 5, AttIntelligence: 5, AttEnergy: 5, AptStrength: 4, AptAgility: 4, AptStamina: 4, AptIntelligence: 4, AptEnergy: 4, PropHit: 100, PropSpeed: 100})
	load(models.TableNpcCreature, &models.NpcCreatureTemplate{ID: 1, Nid: 462, Cid: 43, Level: 5, StartRate: 0, EndRate: 100, UniqueFlag: 1})
	load(models.TableCreatureLoot, &models.CreatureLootTemplate{ID: 1, Cid: 43, ItemID: 592, Qid: 182, Rate: 100})
	load(models.TableQuest, &models.QuestTemplate{ID: 180, Name: "Quest", StartNPC: 462, FinishNPC: 462, MinLevel: 1, MaxLevel: 200})

	logger := zap.NewNop()
	charRepo := &questBattleCharacterRepo{char: &domainchar.Character{ID: 1, Name: "tester", MapID: 3, Level: 35, ClassID: 1, MaxHP: 320, CurrentHP: 320, MaxMP: 180, CurrentMP: 180, Attack: 72, Defense: 40, Speed: 135, Hit: 120}}
	quests := appquest.NewService(&questBattleQuestRepo{active: active}, logger)
	quests.SetGameDataManager(data)
	chars := appchar.NewService(charRepo, logger)
	quests.SetCharacterRepository(charRepo)
	battles := newQuestBattleRepo()
	combat := appcombat.NewService(battles, nil, nil, charRepo, nil, &questBattlePetRepo{}, logger)
	combat.SetGameDataManager(data)
	handler := NewHandler(nil, chars, quests, infrartmp.NewSceneManager(), nil, logger)
	handler.SetGameDataManager(data)
	handler.SetCombatService(combat)

	conn := infrartmp.NewConnection(1, &questBattleStubNetConn{}, nil, logger)
	transport := &fix118Transport{calls: make(map[string][]interface{})}
	conn.SetTransport(transport)
	conn.SetSceneInfo(3, 1)
	conn.SetChannelID(1)
	conn.SetPlayerInFront(true)
	return handler, battles, transport, &infrartmp.RPCContext{Context: context.Background(), CharacterID: "1", Connection: conn, ConnID: 1}
}
