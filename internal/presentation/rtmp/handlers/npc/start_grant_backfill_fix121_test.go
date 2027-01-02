// FIX_121 Part C tests for backfilling missing quest start items when clicking the start NPC.
package npc_test

import (
	"context"
	"encoding/json"
	"sync"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appcombat "mcgame-server/internal/application/combat"
	appitem "mcgame-server/internal/application/item"
	appquest "mcgame-server/internal/application/quest"
	domainchar "mcgame-server/internal/domain/character"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"
	npchandler "mcgame-server/internal/presentation/rtmp/handlers/npc"
	questhandler "mcgame-server/internal/presentation/rtmp/handlers/quest"

	"go.uber.org/zap"
)

type f121Harness struct {
	npcH     *npchandler.Handler
	questH   *questhandler.Handler
	itemRepo *f121ItemRepo
	qRepo    *f121QuestRepo
	bRepo    *f121BattleRepo
	tr       *f121Transport
	ctx      *infrartmp.RPCContext
}

func newF121Harness(t *testing.T, active []*domainquest.QuestProgress) *f121Harness {
	t.Helper()
	logger := zap.NewNop()
	data := gamedata.NewManager(nil, logger)
	grant430, qty1, grant2808 := 430, 1, 2808
	load := func(table string, rows ...interface{}) {
		raw := make([]json.RawMessage, 0, len(rows))
		for _, row := range rows {
			b, err := json.Marshal(row)
			if err != nil {
				t.Fatalf("marshal %s: %v", table, err)
			}
			raw = append(raw, b)
		}
		if err := data.GetCache().LoadTable(table, raw); err != nil {
			t.Fatalf("load %s: %v", table, err)
		}
	}
	load(models.TableNpc,
		&models.NpcTemplate{ID: 231, Name: "Truong Thon Stoff", Type: 1},
		&models.NpcTemplate{ID: 999, Name: "NPC Khac", Type: 1},
		&models.NpcTemplate{ID: 1517, Name: "Phu Thuy Blair", Type: 10, SubType: "5158"},
	)
	load(models.TableCreature, &models.CreatureTemplate{
		ID: 917, Name: "Blair", UseLv: 50, Life: 1000, GrowBase: 1,
		AttStrength: 5, AttAgility: 5, AttStamina: 5, AttIntelligence: 5, AttEnergy: 5,
		AptStrength: 4, AptAgility: 4, AptStamina: 4, AptIntelligence: 4, AptEnergy: 4,
		PropHit: 100, PropSpeed: 100,
	})
	load(models.TableNpcCreature, &models.NpcCreatureTemplate{ID: 1, Nid: 1517, Cid: 917, Level: 50, StartRate: 0, EndRate: 100, UniqueFlag: 1})
	load(models.TableQuest,
		&models.QuestTemplate{ID: 19, Name: "Q19", Type: 1, StartNPC: 231, FinishNPC: 272, MinLevel: 1, MaxLevel: 200, Gender: 2, StartGrantItem: &grant430, StartGrantQty: &qty1},
		&models.QuestTemplate{ID: 4671, Name: "Q4671", Type: 2, StartNPC: 999, FinishNPC: 999, MinLevel: 1, MaxLevel: 200, Gender: 2},
		&models.QuestTemplate{ID: 5158, Name: "Q5158", Type: 4, StartNPC: 1517, FinishNPC: 288, MinLevel: 1, MaxLevel: 200, Gender: 2, StartGrantItem: &grant2808, StartGrantQty: &qty1},
	)
	load(models.TableQuestRequire,
		&models.QuestRequireTemplate{ID: 1, Qid: 19, Kind: 1, Type: 29, ItemID: 430, Num: 1, Q: -1},
		&models.QuestRequireTemplate{ID: 2, Qid: 5158, Kind: 1, Type: 29, ItemID: 2808, Num: 1, Q: -1},
		&models.QuestRequireTemplate{ID: 3, Qid: 5158, Kind: 2, Type: 12, ItemID: 917, Num: 1, Q: -1},
	)
	load(models.TableItemTemplate,
		&models.ItemTemplateTemplate{ID: 430, Name: "Giay Chung Nhan", Kind: 5, Type: 508, StackMax: 99},
		&models.ItemTemplateTemplate{ID: 2263, Name: "Token 2263", Kind: 5, Type: 508, StackMax: 99},
		&models.ItemTemplateTemplate{ID: 2808, Name: "Thanh Quang Kinh", Kind: 5, Type: 508, StackMax: 1},
	)
	charRepo := &f121CharRepo{char: &domainchar.Character{ID: 1, Name: "Hero", MapID: 3, Level: 100, ClassID: 1, MaxHP: 500, CurrentHP: 500, MaxMP: 200, CurrentMP: 200, Attack: 80, Defense: 40, Speed: 120, Hit: 100}}
	itemRepo := newF121ItemRepo()
	qRepo := &f121QuestRepo{active: active}
	bRepo := newF121BattleRepo()
	itemSvc := appitem.NewService(itemRepo, logger)
	questSvc := appquest.NewService(qRepo, logger)
	charSvc := appchar.NewService(charRepo, logger)
	combatSvc := appcombat.NewService(bRepo, nil, nil, charRepo, nil, &f121PetRepo{}, logger)
	itemSvc.SetGameDataManager(data)
	itemSvc.SetCharacterRepository(charRepo)
	itemSvc.SetQuestService(questSvc)
	questSvc.SetGameDataManager(data)
	questSvc.SetCharacterRepository(charRepo)
	questSvc.SetItemService(itemSvc)
	combatSvc.SetGameDataManager(data)
	questH := questhandler.NewHandler(questSvc, logger)
	questH.SetItemService(itemSvc)
	questH.SetGameDataManager(data)
	npcH := npchandler.NewHandler(nil, charSvc, questSvc, infrartmp.NewSceneManager(), nil, logger)
	npcH.SetGameDataManager(data)
	npcH.SetCombatService(combatSvc)
	npcH.SetItemService(itemSvc)
	npcH.SetQuestStartGrantBackfiller(questH)
	tr := &f121Transport{}
	conn := infrartmp.NewConnection(1, nil, nil, logger)
	conn.SetTransport(tr)
	conn.SetSceneInfo(3, 1)
	conn.SetChannelID(1)
	conn.SetPlayerInFront(true)
	ctx := &infrartmp.RPCContext{Context: context.Background(), CharacterID: "1", Connection: conn, ConnID: 1}
	return &f121Harness{npcH: npcH, questH: questH, itemRepo: itemRepo, qRepo: qRepo, bRepo: bRepo, tr: tr, ctx: ctx}
}

func TestFix121_ClickNpcBackfillsStuckQuest19(t *testing.T) {
	active := []*domainquest.QuestProgress{{
		ID: 1, CharacterID: 1, QuestID: 19, Status: domainquest.QuestStatusActive,
		Objectives: []domainquest.Objective{{Type: domainquest.ObjectiveCollectItem, Target: 430, ItemTableType: 29, Required: 1, Current: 0}},
	}}
	h := newF121Harness(t, active)
	if _, err := h.npcH.ClickNpc(h.ctx, []interface{}{float64(231)}); err != nil {
		t.Fatalf("first ClickNpc(231): %v", err)
	}
	if got := h.itemRepo.countTemplate(1, 430); got != 1 {
		t.Fatalf("expected item 430 qty 1 after first ClickNpc, got %d", got)
	}
	if _, err := h.npcH.ClickNpc(h.ctx, []interface{}{float64(231)}); err != nil {
		t.Fatalf("second ClickNpc(231): %v", err)
	}
	if got := h.itemRepo.countTemplate(1, 430); got != 1 {
		t.Fatalf("expected item 430 qty 1 after second ClickNpc, got %d", got)
	}
}

func TestFix121_ClickNpcBackfillConcurrentGrantsOnce(t *testing.T) {
	active := []*domainquest.QuestProgress{{
		ID: 1, CharacterID: 1, QuestID: 19, Status: domainquest.QuestStatusActive,
		Objectives: []domainquest.Objective{{Type: domainquest.ObjectiveCollectItem, Target: 430, ItemTableType: 29, Required: 1, Current: 0}},
	}}
	h := newF121Harness(t, active)
	var wg sync.WaitGroup
	wg.Add(2)
	for i := 0; i < 2; i++ {
		go func() {
			defer wg.Done()
			_, _ = h.npcH.ClickNpc(h.ctx, []interface{}{float64(231)})
		}()
	}
	wg.Wait()
	if got := h.itemRepo.countTemplate(1, 430); got != 1 {
		t.Fatalf("expected item 430 qty 1 after concurrent ClickNpc, got %d", got)
	}
}

func TestFix121_ClickNpcBackfillIgnoresNonRequiredAndSkipsEmptyReads(t *testing.T) {
	hNoQuest := newF121Harness(t, nil)
	before := hNoQuest.itemRepo.reads.Load()
	if _, err := hNoQuest.npcH.ClickNpc(hNoQuest.ctx, []interface{}{float64(231)}); err != nil {
		t.Fatalf("ClickNpc(231) without quest: %v", err)
	}
	if _, err := hNoQuest.npcH.ClickNpc(hNoQuest.ctx, []interface{}{float64(999)}); err != nil {
		t.Fatalf("ClickNpc(999) without quest: %v", err)
	}
	if got := hNoQuest.itemRepo.reads.Load() - before; got != 0 {
		t.Fatalf("expected 0 extra item repo reads when no matching quest active, got %d", got)
	}

	activeNonReq := []*domainquest.QuestProgress{{
		ID: 2, CharacterID: 1, QuestID: 4671, Status: domainquest.QuestStatusActive,
		Objectives: []domainquest.Objective{{Type: domainquest.ObjectiveKillMonster, Target: 50, Required: 1, Current: 0}},
	}}
	hNonReq := newF121Harness(t, activeNonReq)
	if _, err := hNonReq.npcH.ClickNpc(hNonReq.ctx, []interface{}{float64(999)}); err != nil {
		t.Fatalf("ClickNpc(999) for non-required grant: %v", err)
	}
	if got := hNonReq.itemRepo.countTemplate(1, 2263); got != 0 {
		t.Fatalf("expected non-required item 2263 not backfilled, got %d", got)
	}
}

func TestFix121_ClickNpcBackfillPreservesBattleGate(t *testing.T) {
	active := []*domainquest.QuestProgress{{
		ID: 3, CharacterID: 1, QuestID: 5158, Status: domainquest.QuestStatusActive,
		Objectives: []domainquest.Objective{
			{Type: domainquest.ObjectiveCollectItem, Target: 2808, ItemTableType: 29, Required: 1, Current: 0},
			{Type: domainquest.ObjectiveKillMonster, Target: 917, Required: 1, Current: 0},
		},
	}}
	h := newF121Harness(t, active)
	if _, err := h.npcH.ClickNpc(h.ctx, []interface{}{float64(1517)}); err != nil {
		t.Fatalf("ClickNpc(1517): %v", err)
	}
	if got := h.itemRepo.countTemplate(1, 2808); got != 1 {
		t.Fatalf("expected item 2808 backfilled to 1, got %d", got)
	}
	if got := h.bRepo.count(); got != 1 {
		t.Fatalf("expected battle gate to still start fight, got %d battles", got)
	}
}
