// FIX_122 tests: key items (parcels of quest 125, item 3790 of quest 31589, letters of quest 1802) are granted on
// accept, topped up from the start NPC without extra copies, and open the follow-up quests.
package quest

import (
	"context"
	"testing"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata/models"
)

func fix122Bench(t *testing.T) *fix121Bench {
	t.Helper()
	b := newFix121Bench(t, &domainchar.Character{ID: 1, Level: 60, RebirthLvl: 5, Gender: 0}, nil)
	key, one := 3790, 1
	quests := []models.QuestTemplate{
		{ID: 125, Name: "8-3", Type: 4, StartNPC: 450, FinishNPC: 450, MinLevel: 26, Gender: 2, AwardExpRe: 1},
		{ID: 31589, Name: "Co Thu", Type: 2, StartNPC: 1850, FinishNPC: 1850, MinLevel: 1, IsRebirth: 1, Gender: 2, StartGrantItem: &key, StartGrantQty: &one},
	}
	reqs := []models.QuestRequireTemplate{{ID: 1, Qid: 125, Kind: 1, Type: 29, ItemID: 800, Num: 5, Q: -1}}
	items := []models.ItemTemplateTemplate{{ID: 800, Name: "Bien Lai", Kind: 5, Type: 508, StackMax: 99999}, {ID: 3790, Name: "Than Ho", Kind: 5, Type: 508, StackMax: 99999}}
	var pres []models.QuestPreTemplate
	var awds []models.QuestAwardTemplate
	for i := 0; i < 5; i++ {
		qid, parcel := 126+i, 587+i
		quests = append(quests, models.QuestTemplate{ID: int64(qid), Name: "Thu", Type: 4, StartNPC: float64(700 + i), FinishNPC: float64(700 + i), MinLevel: 26, PreQuestType: 1, Gender: 2, AwardExpRe: 1})
		pres = append(pres, models.QuestPreTemplate{ID: int64(qid), Qid: float64(qid), Kind: 1, Type: 29, ItemID: float64(parcel), Num: 1})
		reqs = append(reqs, models.QuestRequireTemplate{ID: int64(qid), Qid: float64(qid), Kind: 1, Type: 29, ItemID: float64(parcel), Num: 1, Q: -1})
		awds = append(awds, models.QuestAwardTemplate{ID: int64(qid), Qid: float64(qid), Kind: 1, Type: 29, ItemID: 800, Num: 1, Q: 1})
		items = append(items, models.ItemTemplateTemplate{ID: int64(parcel), Name: "Buu Kien", Kind: 5, Type: 508, StackMax: 99999})
	}
	for qid := 31590; qid <= 31593; qid++ {
		quests = append(quests, models.QuestTemplate{ID: int64(qid), Name: "Thanh Vat", Type: 2, StartNPC: 1873, FinishNPC: 1873, MinLevel: 1, IsRebirth: 1, PreQuestType: 1, Gender: 2})
		pres = append(pres, models.QuestPreTemplate{ID: int64(qid), Qid: float64(qid), Kind: 1, Type: 29, ItemID: 3790, Num: 1})
	}
	b.loadTables(t, quests, pres, reqs, awds, items)
	return b
}

func (b *fix121Bench) mustTake(t *testing.T, questID, npcID int) {
	t.Helper()
	if res, err := b.handler.TakeQuest(b.ctx, []interface{}{float64(questID), float64(npcID)}); err != nil || res != nil {
		t.Fatalf("TakeQuest(%d): res=%#v err=%v", questID, res, err)
	}
}

func TestFix122_ParcelChainCanBeFinished(t *testing.T) {
	b := fix122Bench(t)
	b.mustTake(t, 125, 450)
	b.handler.BackfillQuestStartItemsForNPC(b.ctx, 1, 450)
	for parcel := 587; parcel <= 591; parcel++ {
		if got := b.questBagCount(t, parcel); got != 1 {
			t.Fatalf("parcel %d = %d, want 1", parcel, got)
		}
	}
	for i := 0; i < 5; i++ {
		b.mustTake(t, 126+i, 700+i)
		if res, err := b.handler.FinishQuest(b.ctx, []interface{}{float64(126 + i)}); err != nil || res.(map[string]interface{})["flag"] != true {
			t.Fatalf("FinishQuest(%d): res=%#v err=%v", 126+i, res, err)
		}
	}
	b.handler.BackfillQuestStartItemsForNPC(b.ctx, 1, 450)
	for parcel := 587; parcel <= 591; parcel++ {
		if got := b.carriedCount(t, parcel); got != 0 {
			t.Fatalf("parcel %d handed out again after delivery: %d", parcel, got)
		}
	}
	if res, err := b.handler.FinishQuest(b.ctx, []interface{}{float64(125)}); err != nil || res.(map[string]interface{})["flag"] != true {
		t.Fatalf("FinishQuest(125): res=%#v err=%v", res, err)
	}
}

func TestFix122_StuckPlayersGetKeyItemsFromStartNPC(t *testing.T) {
	b := fix122Bench(t)
	for _, qid := range []int{125, 31589} {
		qp := &domainquest.QuestProgress{CharacterID: 1, QuestID: qid, Status: domainquest.QuestStatusActive, Objectives: b.questSvc.GetInitialObjectives(qid), StartedAt: time.Now()}
		if qid == 31589 {
			qp.Objectives = []domainquest.Objective{{Type: domainquest.ObjectiveCollectItem, Target: 3772, ItemTableType: 29, Required: 1}}
		}
		if err := b.questRep.Save(context.Background(), qp); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 2; i++ {
		b.handler.BackfillQuestStartItemsForNPC(b.ctx, 1, 450)
		b.handler.BackfillQuestStartItemsForNPC(b.ctx, 1, 1850)
	}
	for _, item := range []int{587, 588, 589, 590, 591, 3790} {
		if got := b.questBagCount(t, item); got != 1 {
			t.Fatalf("item %d = %d, want 1", item, got)
		}
	}
}

func TestFix122_HolyRelicKeyOpensFourQuestsAndNeverPilesUp(t *testing.T) {
	b := fix122Bench(t)
	b.mustTake(t, 31589, 1850)
	if res, err := b.handler.CancelQuest(b.ctx, []interface{}{float64(31589)}); err != nil || res.(map[string]interface{})["flag"] != true {
		t.Fatalf("CancelQuest: res=%#v err=%v", res, err)
	}
	b.mustTake(t, 31589, 1850)
	if got := b.questBagCount(t, 3790); got != 1 {
		t.Fatalf("item 3790 = %d after retaking, want 1", got)
	}
	for qid := 31590; qid <= 31593; qid++ {
		b.mustTake(t, qid, 1873)
	}
}
