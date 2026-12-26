package quest

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	appitem "mcgame-server/internal/application/item"
	appquest "mcgame-server/internal/application/quest"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type n5SeqItemRepo struct {
	domainitem.Repository
	nextID int64
	items  map[int64]*domainitem.Item
}

func (r *n5SeqItemRepo) FindFirstEmptySlot(_ context.Context, charID int64, slotType domainitem.SlotType, maxSlots int) (int, error) {
	used := make(map[int]bool)
	for _, it := range r.items {
		if it.CharacterID == charID && it.SlotType == slotType {
			used[it.SlotIndex] = true
		}
	}
	for i := 0; i < maxSlots; i++ {
		if !used[i] {
			return i, nil
		}
	}
	return -1, errors.New("full")
}
func (r *n5SeqItemRepo) FindByCharacterAndSlotType(_ context.Context, charID int64, slotType domainitem.SlotType) ([]*domainitem.Item, error) {
	out := make([]*domainitem.Item, 0)
	for _, it := range r.items {
		if it.CharacterID == charID && it.SlotType == slotType {
			out = append(out, it.Clone())
		}
	}
	return out, nil
}
func (r *n5SeqItemRepo) FindByID(_ context.Context, id int64) (*domainitem.Item, error) {
	it := r.items[id]
	if it == nil {
		return nil, errors.New("not found")
	}
	return it.Clone(), nil
}
func (r *n5SeqItemRepo) Create(_ context.Context, it *domainitem.Item) error {
	r.nextID++
	it.ID = r.nextID
	r.items[it.ID] = it.Clone()
	return nil
}
func (r *n5SeqItemRepo) Update(_ context.Context, it *domainitem.Item) error {
	r.items[it.ID] = it.Clone()
	return nil
}
func (r *n5SeqItemRepo) Delete(_ context.Context, id int64) error {
	delete(r.items, id)
	return nil
}

type n5QuestRepo struct {
	domainquest.Repository
	qp *domainquest.QuestProgress
}

func (r *n5QuestRepo) FindByCharacterAndQuest(context.Context, int64, int) (*domainquest.QuestProgress, error) {
	return r.qp, nil
}
func (r *n5QuestRepo) FindActiveByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	return []*domainquest.QuestProgress{r.qp}, nil
}
func (r *n5QuestRepo) Update(_ context.Context, qp *domainquest.QuestProgress) error {
	r.qp = qp
	return nil
}

type n5CharRepo struct {
	domainchar.Repository
	c *domainchar.Character
}

func (r *n5CharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return r.c, nil
}

func TestFIX66R1_N5_BagFullRollbackPushesNewItemIDToClient(t *testing.T) {
	gd := gamedata.NewManager(nil, zap.NewNop())
	qt, _ := json.Marshal(models.QuestTemplate{ID: 6301, Name: "FullBag", At: 1, Gender: 2})
	a1, _ := json.Marshal(models.QuestAwardTemplate{ID: 1, Qid: 6301, Kind: 1, Type: 29, ItemID: 2001, Num: 1})
	a2, _ := json.Marshal(models.QuestAwardTemplate{ID: 2, Qid: 6301, Kind: 1, Type: 29, ItemID: 2002, Num: 1})
	iCollect, _ := json.Marshal(models.ItemTemplateTemplate{ID: 1001, Name: "Collect", StackMax: 1})
	iR1, _ := json.Marshal(models.ItemTemplateTemplate{ID: 2001, Name: "R1", StackMax: 1})
	iR2, _ := json.Marshal(models.ItemTemplateTemplate{ID: 2002, Name: "R2", StackMax: 1})
	_ = gd.GetCache().LoadTable(models.TableQuest, []json.RawMessage{qt})
	_ = gd.GetCache().LoadTable(models.TableQuestAward, []json.RawMessage{a1, a2})
	_ = gd.GetCache().LoadTable(models.TableItemTemplate, []json.RawMessage{iCollect, iR1, iR2})

	c := domainchar.NewCharacter(uuid.New(), "N5Hero", 1, 0)
	c.ID, c.Level, c.BagSlotNum = 1, 20, 1
	maxSlots := c.MaxBagSlots()
	iFiller, _ := json.Marshal(models.ItemTemplateTemplate{ID: 9001, Name: "Filler", StackMax: 1})
	_ = gd.GetCache().LoadTable(models.TableItemTemplate, []json.RawMessage{iCollect, iR1, iR2, iFiller})
	qp := &domainquest.QuestProgress{
		ID: 1, CharacterID: 1, QuestID: 6301, Status: domainquest.QuestStatusActive,
		Objectives: []domainquest.Objective{{Type: domainquest.ObjectiveCollectItem, Target: 1001, ItemTableType: 29, Required: 1, Current: 1, Quality: -1}},
	}
	bagItems := make(map[int64]*domainitem.Item, maxSlots)
	for i := 0; i < maxSlots-1; i++ {
		id := int64(i + 1)
		bagItems[id] = &domainitem.Item{ID: id, CharacterID: 1, TemplateID: 9001, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: i, StackCount: 1}
	}
	oldCollectID := int64(maxSlots)
	bagItems[oldCollectID] = &domainitem.Item{ID: oldCollectID, CharacterID: 1, TemplateID: 1001, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: maxSlots - 1, StackCount: 1}
	itemRepo := &n5SeqItemRepo{nextID: oldCollectID, items: bagItems}
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetGameDataManager(gd)
	itemSvc.SetCharacterRepository(&n5CharRepo{c: c})
	qs := appquest.NewService(&n5QuestRepo{qp: qp}, zap.NewNop())
	qs.SetGameDataManager(gd)
	qs.SetCharacterRepository(&n5CharRepo{c: c})
	qs.SetItemService(itemSvc)

	h := NewHandler(qs, zap.NewNop())
	h.SetItemService(itemSvc)
	tr := &notifyTestTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetCharacter("1")
	conn.SetTransport(tr)
	ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "1", Connection: conn}

	res, err := h.FinishQuest(ctx, []interface{}{map[string]interface{}{"i": float64(6301)}})
	if err != nil {
		t.Fatalf("FinishQuest err=%v", err)
	}
	m := res.(map[string]interface{})
	if m["flag"] != false || m["info"] != appquest.MsgBagFull {
		t.Fatalf("expected flag=false info=MsgBagFull, got %#v", res)
	}
	wantNewID := oldCollectID + 1
	if itemRepo.items[wantNewID] == nil || itemRepo.items[wantNewID].StackCount != 1 {
		t.Fatalf("expected recreated item with new ID %d, got len=%d", wantNewID, len(itemRepo.items))
	}
	sawAddNew := false
	for _, call := range tr.calls {
		if call.method == "onAddCharactorSlot" {
			if len(call.args) > 0 {
				if dto, ok := call.args[0].(map[string]interface{}); ok {
					if idVal, ok := dto["id"]; ok && (idVal == wantNewID || idVal == int(wantNewID) || idVal == float64(wantNewID)) {
						sawAddNew = true
					}
				}
			}
		}
	}
	if !sawAddNew {
		t.Fatalf("expected onAddCharactorSlot push carrying new item ID %d (old=%d), calls=%#v", wantNewID, oldCollectID, tr.calls)
	}
}
