// FIX_121 tests for quest start item grants, multi-item grants, quest 1802-1810 letter chain, quest bag capacity check, and post-accept failure messaging.
package quest

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
)

func TestFix121_TakeQuest19Grants430AndCompletes(t *testing.T) {
	seed := loadFix121SeedGrants(t)
	var grantItem *int
	var grantQty *int
	if sg, ok := seed[19]; ok {
		i, q := sg.itemID, sg.qty
		grantItem, grantQty = &i, &q
	}
	b := newFix121Bench(t, &domainchar.Character{ID: 1, Level: 10, Gender: 0}, nil)
	b.loadTables(t,
		[]models.QuestTemplate{{
			ID: 19, Name: "Xuat Phat Ve Dong Huyen Thanh", Type: 1,
			StartNPC: 231, FinishNPC: 272, MinLevel: 10, Gender: 2, AwardExpRe: 1,
			StartGrantItem: grantItem, StartGrantQty: grantQty,
		}},
		nil,
		[]models.QuestRequireTemplate{{ID: 1, Qid: 19, Kind: 1, Type: 29, ItemID: 430, Num: 1, Q: -1}},
		nil,
		[]models.ItemTemplateTemplate{{ID: 430, Name: "Giay Chung Nhan", Kind: 5, Type: 508, StackMax: 99}},
	)
	res, err := b.handler.TakeQuest(b.ctx, []interface{}{float64(19), float64(231)})
	if err != nil || res != nil {
		t.Fatalf("TakeQuest(19) failed: res=%#v err=%v", res, err)
	}
	if got := b.questBagCount(t, 430); got != 1 {
		t.Fatalf("expected item 430 qty 1 in quest bag, got %d", got)
	}
	if _, _, err := b.questSvc.CompleteQuest(context.Background(), 1, 19); err != nil {
		t.Fatalf("CompleteQuest(19) failed: %v", err)
	}
	if got := b.questBagCount(t, 430); got != 0 {
		t.Fatalf("expected item 430 consumed after turn-in, got %d", got)
	}
}

func TestFix121_MultiItemQuestsGrantAllItems(t *testing.T) {
	cases := []struct {
		name    string
		questID int
		npcID   int
		itemIDs []int
	}{
		{name: "quest 3349", questID: 3349, npcID: 896, itemIDs: []int{1748, 1746, 1744}},
		{name: "quest 3710", questID: 3710, npcID: 942, itemIDs: []int{1909, 1905}},
		{name: "quest 4608", questID: 4608, npcID: 604, itemIDs: []int{2099, 2106}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := newFix121Bench(t, &domainchar.Character{ID: 1, Level: 130, Gender: 0}, nil)
			reqs := make([]models.QuestRequireTemplate, 0, len(tc.itemIDs))
			items := make([]models.ItemTemplateTemplate, 0, len(tc.itemIDs))
			for idx, id := range tc.itemIDs {
				reqs = append(reqs, models.QuestRequireTemplate{ID: int64(idx + 1), Qid: float64(tc.questID), Kind: 1, Type: 29, ItemID: float64(id), Num: 1, Q: -1})
				items = append(items, models.ItemTemplateTemplate{ID: int64(id), Name: "Item", Kind: 5, Type: 508, StackMax: 1})
			}
			b.loadTables(t,
				[]models.QuestTemplate{{ID: int64(tc.questID), Name: tc.name, Type: 2, StartNPC: float64(tc.npcID), FinishNPC: float64(tc.npcID), MinLevel: 1, Gender: 2, AwardExpRe: 1}},
				nil, reqs, nil, items,
			)
			res, err := b.handler.TakeQuest(b.ctx, []interface{}{float64(tc.questID), float64(tc.npcID)})
			if err != nil || res != nil {
				t.Fatalf("TakeQuest(%d) failed: res=%#v err=%v", tc.questID, res, err)
			}
			for _, id := range tc.itemIDs {
				if got := b.questBagCount(t, id); got != 1 {
					t.Fatalf("expected item %d qty 1 in quest bag, got %d", id, got)
				}
			}
			if _, _, err := b.questSvc.CompleteQuest(context.Background(), 1, tc.questID); err != nil {
				t.Fatalf("CompleteQuest(%d) failed: %v", tc.questID, err)
			}
			for _, id := range tc.itemIDs {
				if got := b.questBagCount(t, id); got != 0 {
					t.Fatalf("expected item %d consumed, got %d", id, got)
				}
			}
		})
	}
}

func TestFix121_QuestChain1802To1810LetterBalance(t *testing.T) {
	b := newFix121Bench(t, &domainchar.Character{ID: 1, Level: 80, Gender: 0}, nil)
	quests := []models.QuestTemplate{{ID: 1802, Name: "Co Chuyen Lon", Type: 2, StartNPC: 272, FinishNPC: 272, MinLevel: 76, Gender: 2, AwardExpRe: 1}}
	var pres []models.QuestPreTemplate
	reqs := []models.QuestRequireTemplate{{ID: 1, Qid: 1802, Kind: 1, Type: 29, ItemID: 784, Num: 8, Q: -1}}
	var awds []models.QuestAwardTemplate
	npcs := []int{434, 421, 639, 310, 489, 312, 311, 427}
	for i, npc := range npcs {
		qid := 1803 + i
		quests = append(quests, models.QuestTemplate{ID: int64(qid), Name: "Gui Thu", Type: 2, StartNPC: float64(npc), FinishNPC: float64(npc), MinLevel: 76, PreQuestType: 1, Gender: 2, AwardExpRe: 1})
		pres = append(pres, models.QuestPreTemplate{ID: int64(qid), Qid: float64(qid), Kind: 1, Type: 29, ItemID: 180, Num: 1})
		reqs = append(reqs, models.QuestRequireTemplate{ID: int64(qid), Qid: float64(qid), Kind: 1, Type: 29, ItemID: 180, Num: 1, Q: -1})
		awds = append(awds, models.QuestAwardTemplate{ID: int64(qid), Qid: float64(qid), Kind: 1, Type: 29, ItemID: 784, Num: 1, Q: -1})
	}
	items := []models.ItemTemplateTemplate{
		{ID: 180, Name: "Mat Thu Cua Boi Tu", Kind: 5, Type: 508, StackMax: 99999},
		{ID: 784, Name: "Thu Hoi Am", Kind: 5, Type: 508, StackMax: 99999},
	}
	b.loadTables(t, quests, pres, reqs, awds, items)
	if res, err := b.handler.TakeQuest(b.ctx, []interface{}{float64(1802), float64(272)}); err != nil || res != nil {
		t.Fatalf("TakeQuest(1802) failed: res=%#v err=%v", res, err)
	}
	if got := b.questBagCount(t, 180); got != 8 {
		t.Fatalf("expected 8 copies of item 180 after accepting 1802, got %d", got)
	}
	for i, npc := range npcs {
		qid := 1803 + i
		if res, err := b.handler.TakeQuest(b.ctx, []interface{}{float64(qid), float64(npc)}); err != nil || res != nil {
			t.Fatalf("TakeQuest(%d) failed: res=%#v err=%v", qid, res, err)
		}
		if res, err := b.handler.FinishQuest(b.ctx, []interface{}{float64(qid)}); err != nil || res.(map[string]interface{})["flag"] != true {
			t.Fatalf("FinishQuest(%d) failed: res=%#v err=%v", qid, res, err)
		}
		if got := b.questBagCount(t, 180); got != 7-i {
			t.Fatalf("after %d: item 180 = %d, want %d", qid, got, 7-i)
		}
		if got := b.carriedCount(t, 784); got != i+1 {
			t.Fatalf("after %d: item 784 = %d, want %d", qid, got, i+1)
		}
	}
	if res, err := b.handler.FinishQuest(b.ctx, []interface{}{float64(1802)}); err != nil || res.(map[string]interface{})["flag"] != true {
		t.Fatalf("FinishQuest(1802) failed: res=%#v err=%v", res, err)
	}
	if got180, got784 := b.questBagCount(t, 180), b.carriedCount(t, 784); got180 != 0 || got784 != 0 {
		t.Fatalf("expected 0/0 left after 1802, got 180=%d 784=%d", got180, got784)
	}
}

func TestFix121_FullQuestBagRejectsAcceptWithoutFeeOrQuest(t *testing.T) {
	for _, tc := range []struct {
		name string
		call func(b *fix121Bench) (interface{}, error)
	}{
		{name: "TakeQuest", call: func(b *fix121Bench) (interface{}, error) {
			return b.handler.TakeQuest(b.ctx, []interface{}{float64(19), float64(231)})
		}},
		{name: "TakeBuildQuest", call: func(b *fix121Bench) (interface{}, error) {
			return b.handler.TakeBuildQuest(b.ctx, []interface{}{float64(19), float64(231)})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			grantItem, grantQty := 430, 1
			b := newFix121Bench(t, &domainchar.Character{ID: 1, Level: 10, Gender: 0, Money: 1000}, nil)
			b.loadTables(t,
				[]models.QuestTemplate{{
					ID: 19, Name: "Quest 19", Type: 1, StartNPC: 231, FinishNPC: 272,
					MinLevel: 10, Gender: 2, Rt: 2, Rn: 500, AwardExpRe: 1,
					StartGrantItem: &grantItem, StartGrantQty: &grantQty,
				}},
				nil,
				[]models.QuestRequireTemplate{{ID: 1, Qid: 19, Kind: 1, Type: 29, ItemID: 430, Num: 1, Q: -1}},
				nil,
				[]models.ItemTemplateTemplate{{ID: 430, Name: "Item 430", Kind: 5, Type: 508, StackMax: 1}},
			)
			for slot := 0; slot < domainitem.DefaultQuestBagSlots; slot++ {
				if err := b.itemRepo.Create(context.Background(), &domainitem.Item{
					CharacterID: 1, TemplateID: 9000 + slot, ItemType: domainitem.ItemTypeQuest,
					SlotType: domainitem.SlotTypeQuestBag, SlotIndex: slot, StackCount: 1,
				}); err != nil {
					t.Fatalf("fill slot %d: %v", slot, err)
				}
			}
			res, err := tc.call(b)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			m, ok := res.(map[string]interface{})
			if !ok || m["flag"] != false || m["info"] == "" {
				t.Fatalf("expected flag=false with non-empty info, got %#v", res)
			}
			if b.charRepo.char.Money != 1000 {
				t.Fatalf("expected money unchanged (1000), got %d", b.charRepo.char.Money)
			}
			if _, qErr := b.questRep.FindByCharacterAndQuest(context.Background(), 1, 19); qErr == nil {
				t.Fatalf("quest 19 must not be created when quest bag is full")
			}
		})
	}
}

func TestFix121_AlreadyHoldingRequiredItemGrantsNoExtraAndKeepsNonRequiredGrants(t *testing.T) {
	grantItem, grantQty := 430, 1
	b := newFix121Bench(t, &domainchar.Character{ID: 1, Level: 120, Gender: 0}, nil)
	b.loadTables(t,
		[]models.QuestTemplate{
			{ID: 19, Name: "Q19", Type: 1, StartNPC: 231, FinishNPC: 272, MinLevel: 1, Gender: 2, AwardExpRe: 1, StartGrantItem: &grantItem, StartGrantQty: &grantQty},
			{ID: 4671, Name: "Q4671", Type: 2, StartNPC: 1, FinishNPC: 1, MinLevel: 1, Gender: 2, AwardExpRe: 1},
			{ID: 7667, Name: "Q7667", Type: 2, StartNPC: 1, FinishNPC: 1, MinLevel: 1, Gender: 2, AwardExpRe: 1},
		},
		nil,
		[]models.QuestRequireTemplate{{ID: 1, Qid: 19, Kind: 1, Type: 29, ItemID: 430, Num: 1, Q: -1}},
		nil,
		[]models.ItemTemplateTemplate{
			{ID: 430, Name: "Item 430", Kind: 5, Type: 508, StackMax: 99},
			{ID: 2263, Name: "Token 2263", Kind: 5, Type: 508, StackMax: 99},
			{ID: 4843, Name: "Token 4843", Kind: 5, Type: 508, StackMax: 99},
		},
	)
	for idx, tid := range []int{430, 2263, 4843} {
		_ = b.itemRepo.Create(context.Background(), &domainitem.Item{
			CharacterID: 1, TemplateID: tid, ItemType: domainitem.ItemTypeQuest,
			SlotType: domainitem.SlotTypeQuestBag, SlotIndex: idx, StackCount: 1,
		})
	}
	for _, qid := range []int{19, 4671, 7667} {
		if res, err := b.handler.TakeQuest(b.ctx, []interface{}{float64(qid), float64(1)}); err != nil || res != nil {
			t.Fatalf("TakeQuest(%d) failed: res=%#v err=%v", qid, res, err)
		}
	}
	if got := b.questBagCount(t, 430); got != 1 {
		t.Fatalf("expected required item 430 to stay 1, got %d", got)
	}
	if got := b.questBagCount(t, 2263); got != 2 {
		t.Fatalf("expected non-required item 2263 to increase to 2, got %d", got)
	}
	if got := b.questBagCount(t, 4843); got != 2 {
		t.Fatalf("expected non-required item 4843 to increase to 2, got %d", got)
	}
}

func TestFix121_PostAcceptGrantFailureSendsSystemMidMsg(t *testing.T) {
	base := newLifecycleTestItemRepo()
	grantItem, grantQty := 430, 1
	b := newFix121Bench(t, &domainchar.Character{ID: 1, Level: 10, Gender: 0}, &failingQuestBagRepo{lifecycleTestItemRepo: base})
	b.itemRepo = base
	b.loadTables(t,
		[]models.QuestTemplate{{
			ID: 19, Name: "Q19", Type: 1, StartNPC: 231, FinishNPC: 272,
			MinLevel: 1, Gender: 2, AwardExpRe: 1,
			StartGrantItem: &grantItem, StartGrantQty: &grantQty,
		}},
		nil,
		[]models.QuestRequireTemplate{{ID: 1, Qid: 19, Kind: 1, Type: 29, ItemID: 430, Num: 1, Q: -1}},
		nil,
		[]models.ItemTemplateTemplate{{ID: 430, Name: "Item 430", Kind: 5, Type: 508, StackMax: 1}},
	)
	if _, err := b.handler.TakeQuest(b.ctx, []interface{}{float64(19), float64(231)}); err != nil {
		t.Fatalf("TakeQuest(19) unexpected error: %v", err)
	}
	found := false
	for _, c := range b.tr.calls {
		if c.method == "onSystemMidMsg" && len(c.args) > 0 {
			if msg, ok := c.args[0].(string); ok && msg != "" {
				found = true
			}
		}
	}
	if !found {
		t.Fatalf("expected onSystemMidMsg on post-accept grant failure, got calls=%#v", b.tr.calls)
	}
}
