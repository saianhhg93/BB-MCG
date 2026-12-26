package quest

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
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

type b3QuestRepo struct {
	domainquest.Repository
	mu        sync.Mutex
	active    map[int]*domainquest.QuestProgress
	histories []*domainquest.QuestHistory
	updateErr error
}

func (r *b3QuestRepo) FindByCharacterAndQuest(_ context.Context, _ int64, qid int) (*domainquest.QuestProgress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.active == nil {
		return nil, nil
	}
	return r.active[qid], nil
}
func (r *b3QuestRepo) Update(_ context.Context, qp *domainquest.QuestProgress) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.updateErr != nil {
		return r.updateErr
	}
	if r.active == nil {
		r.active = make(map[int]*domainquest.QuestProgress)
	}
	r.active[qp.QuestID] = qp
	return nil
}
func (r *b3QuestRepo) RecordHistory(_ context.Context, h *domainquest.QuestHistory) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.histories = append(r.histories, h)
	return nil
}

type b3ItemRepo struct {
	domainitem.Repository
	mu     sync.Mutex
	nextID int64
	items  map[int64]*domainitem.Item
}

func (r *b3ItemRepo) FindFirstEmptySlot(_ context.Context, charID int64, slotType domainitem.SlotType, maxSlots int) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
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
func (r *b3ItemRepo) FindByCharacterAndSlotType(_ context.Context, charID int64, slotType domainitem.SlotType) ([]*domainitem.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*domainitem.Item, 0)
	for _, it := range r.items {
		if it.CharacterID == charID && it.SlotType == slotType {
			out = append(out, it.Clone())
		}
	}
	return out, nil
}
func (r *b3ItemRepo) FindByID(_ context.Context, id int64) (*domainitem.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	it := r.items[id]
	if it == nil {
		return nil, errors.New("not found")
	}
	return it.Clone(), nil
}
func (r *b3ItemRepo) Create(_ context.Context, it *domainitem.Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.items == nil {
		r.items = make(map[int64]*domainitem.Item)
	}
	if it.ID == 0 {
		r.nextID++
		it.ID = r.nextID
	}
	r.items[it.ID] = it.Clone()
	return nil
}
func (r *b3ItemRepo) Update(_ context.Context, it *domainitem.Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[it.ID] = it.Clone()
	return nil
}
func (r *b3ItemRepo) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.items, id)
	return nil
}

func TestFIX66B3_AwardSelectionAt123(t *testing.T) {
	gd := gamedata.NewManager(nil, zap.NewNop())
	q2, _ := json.Marshal(models.QuestTemplate{ID: 6002, Name: "Choose1", At: 2, Gender: 2})
	q3, _ := json.Marshal(models.QuestTemplate{ID: 6003, Name: "ByClass", At: 3, Gender: 2})
	a1, _ := json.Marshal(models.QuestAwardTemplate{ID: 101, Qid: 6002, Kind: 1, Type: 29, ItemID: 1001, Num: 1})
	a2, _ := json.Marshal(models.QuestAwardTemplate{ID: 102, Qid: 6002, Kind: 1, Type: 29, ItemID: 1002, Num: 1})
	a3, _ := json.Marshal(models.QuestAwardTemplate{ID: 201, Qid: 6003, Kind: 1, Type: 29, ItemID: 1001, Num: 1})
	a4, _ := json.Marshal(models.QuestAwardTemplate{ID: 202, Qid: 6003, Kind: 1, Type: 29, ItemID: 1002, Num: 1})
	i1, _ := json.Marshal(models.ItemTemplateTemplate{ID: 1001, Name: "ItemA", ReqClass: "|1|", StackMax: 99})
	i2, _ := json.Marshal(models.ItemTemplateTemplate{ID: 1002, Name: "ItemB", ReqClass: "|2|", StackMax: 99})
	_ = gd.GetCache().LoadTable(models.TableQuest, []json.RawMessage{q2, q3})
	_ = gd.GetCache().LoadTable(models.TableQuestAward, []json.RawMessage{a1, a2, a3, a4})
	_ = gd.GetCache().LoadTable(models.TableItemTemplate, []json.RawMessage{i1, i2})

	svc := NewService(nil, zap.NewNop())
	svc.SetGameDataManager(gd)

	if _, err := svc.selectAwardsForQuest(gd.GetQuest(6002), gd.GetQuestAwards(6002), 1, 0); RuleErrorMessage(err) != MsgChooseOneReward {
		t.Fatalf("at=2 missing choice must fail, got %v", err)
	}
	if _, err := svc.selectAwardsForQuest(gd.GetQuest(6002), gd.GetQuestAwards(6002), 1, -1); RuleErrorMessage(err) != MsgChooseOneReward {
		t.Fatalf("at=2 -1 choice must fail, got %v", err)
	}
	if _, err := svc.selectAwardsForQuest(gd.GetQuest(6002), gd.GetQuestAwards(6002), 1, 999); RuleErrorMessage(err) != MsgChooseOneReward {
		t.Fatalf("at=2 foreign award id must fail, got %v", err)
	}
	picked, err := svc.selectAwardsForQuest(gd.GetQuest(6002), gd.GetQuestAwards(6002), 1, 102)
	if err != nil || len(picked) != 1 || picked[0].ID != 102 {
		t.Fatalf("at=2 valid choice must return exact 1 row (102), got %#v err=%v", picked, err)
	}
	byClass, err := svc.selectAwardsForQuest(gd.GetQuest(6003), gd.GetQuestAwards(6003), 2, 0)
	if err != nil || len(byClass) != 1 || byClass[0].ID != 202 {
		t.Fatalf("at=3 class 2 must return exact 1 row (202), got %#v err=%v", byClass, err)
	}
}

func TestFIX66B3_CompleteQuestConcurrentOnceAndRollback(t *testing.T) {
	gd := gamedata.NewManager(nil, zap.NewNop())
	q1, _ := json.Marshal(models.QuestTemplate{ID: 6101, Name: "Done", At: 1, Gender: 2, AwardExpRe: 500})
	a1, _ := json.Marshal(models.QuestAwardTemplate{ID: 301, Qid: 6101, Kind: 1, Type: 29, ItemID: 1001, Num: 1})
	i1, _ := json.Marshal(models.ItemTemplateTemplate{ID: 1001, Name: "Gift", StackMax: 99})
	_ = gd.GetCache().LoadTable(models.TableQuest, []json.RawMessage{q1})
	_ = gd.GetCache().LoadTable(models.TableQuestAward, []json.RawMessage{a1})
	_ = gd.GetCache().LoadTable(models.TableItemTemplate, []json.RawMessage{i1})

	c := domainchar.NewCharacter(uuid.New(), "CompHero", 1, 0)
	c.ID, c.Level = 1, 10
	qRepo := &b3QuestRepo{
		active: map[int]*domainquest.QuestProgress{
			6101: {ID: 1, CharacterID: 1, QuestID: 6101, Status: domainquest.QuestStatusActive},
		},
	}
	itemRepo := &b3ItemRepo{items: map[int64]*domainitem.Item{}}
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetGameDataManager(gd)
	svc := NewService(qRepo, zap.NewNop())
	svc.SetGameDataManager(gd)
	svc.SetCharacterRepository(&atCharRepo{c: c})
	svc.SetItemService(itemSvc)

	var wg sync.WaitGroup
	var mu sync.Mutex
	okCount := 0
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, _, err := svc.CompleteQuest(context.Background(), 1, 6101); err == nil {
				mu.Lock()
				okCount++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if okCount != 1 {
		t.Fatalf("concurrent CompleteQuest must succeed once, got %d", okCount)
	}
}

func TestFIX66B4_LoopMilestone4837AndNotifiedItems(t *testing.T) {
	gd := gamedata.NewManager(nil, zap.NewNop())
	chest, _ := json.Marshal(models.ItemTemplateTemplate{ID: 4837, Name: "Bảo Rương Thần Bí", Kind: 1, StackMax: 99})
	_ = gd.GetCache().LoadTable(models.TableItemTemplate, []json.RawMessage{chest})

	c := domainchar.NewCharacter(uuid.New(), "LoopHero", 1, 0)
	c.ID, c.Level, c.Experience = 1, 1, 0
	itemRepo := &b3ItemRepo{items: map[int64]*domainitem.Item{}}
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetGameDataManager(gd)
	svc := NewService(nil, zap.NewNop())
	svc.SetGameDataManager(gd)
	svc.SetCharacterRepository(&atCharRepo{c: c})
	svc.SetItemService(itemSvc)

	rewards := map[string]interface{}{
		"exp":           int64(1000),
		"notifiedItems": []map[string]interface{}{{"i": 999, "n": "Existing"}},
	}
	grants, medalID := rollLoopMilestoneDrops(4, 10, 70, gd, func(int) int { return 99 })
	ledger := itemSvc.OpenLedger(1)
	if _, err := svc.applyLoopMilestoneBonusWithLedger(context.Background(), ledger, 1, grants, medalID, rewards); err != nil {
		t.Fatalf("applyLoopMilestoneBonusWithLedger: %v", err)
	}

	notified := rewards["notifiedItems"].([]map[string]interface{})
	if len(notified) != 2 || notified[0]["i"] != 999 || notified[1]["i"] != 4837 {
		t.Fatalf("notifiedItems must preserve existing and append 4837: %#v", notified)
	}
	items := rewards["items"].([]map[string]interface{})
	if len(items) != 1 || items[0]["itemId"] == nil && items[0]["i"] == nil && items[0]["templateId"] == nil {
		t.Fatalf("items must contain client DTO for 4837: %#v", items)
	}
}

type failingCharRepo struct {
	*atCharRepo
	updateErr error
}

func (r *failingCharRepo) Update(ctx context.Context, c *domainchar.Character) error {
	if r.updateErr != nil {
		return r.updateErr
	}
	return r.atCharRepo.Update(ctx, c)
}

func TestFIX66B3_LedgerRollbackOnQuestAndCharUpdateErrors(t *testing.T) {
	gd := gamedata.NewManager(nil, zap.NewNop())
	q1, _ := json.Marshal(models.QuestTemplate{ID: 6201, Name: "Rollback", At: 1, Gender: 2, AwardExpRe: 100})
	a1, _ := json.Marshal(models.QuestAwardTemplate{ID: 401, Qid: 6201, Kind: 1, Type: 29, ItemID: 1002, Num: 1})
	i1, _ := json.Marshal(models.ItemTemplateTemplate{ID: 1001, Name: "Collect", StackMax: 99})
	i2, _ := json.Marshal(models.ItemTemplateTemplate{ID: 1002, Name: "Reward", StackMax: 99})
	_ = gd.GetCache().LoadTable(models.TableQuest, []json.RawMessage{q1})
	_ = gd.GetCache().LoadTable(models.TableQuestAward, []json.RawMessage{a1})
	_ = gd.GetCache().LoadTable(models.TableItemTemplate, []json.RawMessage{i1, i2})

	seed := func() (*domainchar.Character, *b3QuestRepo, *b3ItemRepo, *Service) {
		c := domainchar.NewCharacter(uuid.New(), "RbHero", 1, 0)
		c.ID, c.Level = 1, 10
		qp := &domainquest.QuestProgress{
			ID: 1, CharacterID: 1, QuestID: 6201, Status: domainquest.QuestStatusActive,
			Objectives: []domainquest.Objective{{Type: domainquest.ObjectiveCollectItem, Target: 1001, ItemTableType: 29, Required: 2, Current: 2, Quality: -1}},
		}
		qRepo := &b3QuestRepo{active: map[int]*domainquest.QuestProgress{6201: qp}}
		itemRepo := &b3ItemRepo{
			nextID: 1,
			items: map[int64]*domainitem.Item{
				1: {ID: 1, CharacterID: 1, TemplateID: 1001, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 2},
			},
		}
		itemSvc := appitem.NewService(itemRepo, zap.NewNop())
		itemSvc.SetGameDataManager(gd)
		svc := NewService(qRepo, zap.NewNop())
		svc.SetGameDataManager(gd)
		svc.SetCharacterRepository(&atCharRepo{c: c})
		svc.SetItemService(itemSvc)
		return c, qRepo, itemRepo, svc
	}

	_, qRepo, itemRepo, svc := seed()
	qRepo.updateErr = errors.New("quest db error")
	if _, _, err := svc.CompleteQuest(context.Background(), 1, 6201); err == nil {
		t.Fatalf("expected questRepo.Update failure")
	}
	if len(itemRepo.items) != 1 || itemRepo.items[1] == nil || itemRepo.items[1].StackCount != 2 {
		t.Fatalf("questRepo.Update failure must restore collect item via Ledger: %#v", itemRepo.items)
	}
	if qRepo.active[6201].Status != domainquest.QuestStatusActive {
		t.Fatalf("quest must remain active after questRepo.Update failure")
	}

	c2, qRepo2, itemRepo2, svc2 := seed()
	svc2.SetCharacterRepository(&failingCharRepo{atCharRepo: &atCharRepo{c: c2}, updateErr: errors.New("char db error")})
	if _, _, err := svc2.CompleteQuest(context.Background(), 1, 6201); err == nil {
		t.Fatalf("expected charRepo.Update failure")
	}
	if len(itemRepo2.items) != 1 || itemRepo2.items[1] == nil || itemRepo2.items[1].StackCount != 2 {
		t.Fatalf("charRepo.Update failure must restore collect item and remove reward: %#v", itemRepo2.items)
	}
	if qRepo2.active[6201].Status != domainquest.QuestStatusActive {
		t.Fatalf("quest must remain active after charRepo.Update failure")
	}
}
