// FIX_119: the elder relics survive quests 1950 and 1941 and are only taken by the return quests.
package quest

import (
	"context"
	"encoding/json"
	"testing"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func TestFix119_RelicsAreShownNotTakenUntilReturnQuest(t *testing.T) {
	const sixth = 3764
	five := []int{3792, 3763, 3765, 3766, 3767}
	all := append([]int{sixth}, five...)

	gd := gamedata.NewManager(nil, zap.NewNop())
	var itemRows, requireRows []json.RawMessage
	for _, id := range all {
		itemRows = append(itemRows, mustQuestJSON(t, models.ItemTemplateTemplate{ID: int64(id), Name: "Relic", StackMax: 99}))
	}
	itemRows = append(itemRows, mustQuestJSON(t, models.ItemTemplateTemplate{ID: 3795, Name: "Blessing", StackMax: 99}))
	require := func(qid int, ids ...int) {
		for _, id := range ids {
			requireRows = append(requireRows, mustQuestJSON(t, models.QuestRequireTemplate{ID: int64(len(requireRows) + 1), Qid: float64(qid), Kind: 1, Type: 29, ItemID: float64(id), Num: 1, Q: -1}))
		}
	}
	require(1950, five...)
	require(1941, all...)
	require(31580, sixth)
	load := func(table string, rows ...json.RawMessage) {
		if err := gd.GetCache().LoadTable(table, rows); err != nil {
			t.Fatalf("load %s: %v", table, err)
		}
	}
	load(models.TableItemTemplate, itemRows...)
	load(models.TableQuestRequire, requireRows...)
	load(models.TableQuest,
		mustQuestJSON(t, models.QuestTemplate{ID: 1950, At: 1, Type: 4, Gender: 2}),
		mustQuestJSON(t, models.QuestTemplate{ID: 1941, At: 1, Type: 4, Gender: 2}),
		mustQuestJSON(t, models.QuestTemplate{ID: 31580, At: 1, Type: 2, Gender: 2}))
	load(models.TableQuestAward,
		mustQuestJSON(t, models.QuestAwardTemplate{ID: 2317, Qid: 1950, Kind: 1, Type: 29, ItemID: sixth, Num: 1, Q: -1}),
		mustQuestJSON(t, models.QuestAwardTemplate{ID: 2336, Qid: 31580, Kind: 1, Type: 29, ItemID: 3795, Num: 1, Q: -1}))

	char := domainchar.NewCharacter(uuid.New(), "Relic", 1, 0)
	char.ID, char.Level = 1, 120
	itemRepo := &b3ItemRepo{items: map[int64]*domainitem.Item{}}
	items := appitem.NewService(itemRepo, zap.NewNop())
	items.SetGameDataManager(gd)
	questRepo := &b3QuestRepo{active: map[int]*domainquest.QuestProgress{}}
	svc := NewService(questRepo, zap.NewNop())
	svc.SetGameDataManager(gd)
	svc.SetCharacterRepository(&atCharRepo{c: char})
	svc.SetItemService(items)

	for slot, id := range five {
		if err := itemRepo.Create(context.Background(), &domainitem.Item{CharacterID: 1, TemplateID: id, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: slot, StackCount: 1}); err != nil {
			t.Fatal(err)
		}
	}
	count := func(id int) int {
		total := 0
		for _, it := range itemRepo.items {
			if it.TemplateID == id {
				total += it.StackCount
			}
		}
		return total
	}
	finish := func(questID int) (map[string]interface{}, error) {
		questRepo.active[questID] = &domainquest.QuestProgress{ID: int64(questID), CharacterID: 1, QuestID: questID, Status: domainquest.QuestStatusActive, Objectives: svc.GetInitialObjectives(questID)}
		_, rewards, err := svc.CompleteQuest(context.Background(), 1, questID)
		return rewards, err
	}
	wantAll := func(step string, want int, ids ...int) {
		t.Helper()
		for _, id := range ids {
			if got := count(id); got != want {
				t.Fatalf("%s: relic %d count = %d, want %d", step, id, got, want)
			}
		}
	}

	if _, err := finish(1941); err == nil {
		t.Fatal("1941 must still need the sixth relic")
	}
	rewards, err := finish(1950)
	if err != nil {
		t.Fatalf("finish 1950: %v", err)
	}
	if rewards["consumedItems"] != nil {
		t.Fatalf("1950 reported consumed items: %v", rewards["consumedItems"])
	}
	wantAll("after 1950", 1, all...)
	if _, err := finish(1941); err != nil {
		t.Fatalf("finish 1941: %v", err)
	}
	wantAll("after 1941", 1, all...)
	if _, err := finish(31580); err != nil {
		t.Fatalf("finish 31580: %v", err)
	}
	wantAll("after 31580", 0, sixth)
	wantAll("after 31580", 1, five...)
	wantAll("after 31580 blessing", 1, 3795)
}
