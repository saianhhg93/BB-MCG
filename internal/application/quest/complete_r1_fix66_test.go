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

type r1SeqItemRepo struct {
	domainitem.Repository
	mu     sync.Mutex
	nextID int64
	items  map[int64]*domainitem.Item
}

func (r *r1SeqItemRepo) FindFirstEmptySlot(_ context.Context, charID int64, slotType domainitem.SlotType, maxSlots int) (int, error) {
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
func (r *r1SeqItemRepo) FindByCharacterAndSlotType(_ context.Context, charID int64, slotType domainitem.SlotType) ([]*domainitem.Item, error) {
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
func (r *r1SeqItemRepo) FindByID(_ context.Context, id int64) (*domainitem.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	it := r.items[id]
	if it == nil {
		return nil, errors.New("not found")
	}
	return it.Clone(), nil
}
func (r *r1SeqItemRepo) Create(_ context.Context, it *domainitem.Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.items == nil {
		r.items = make(map[int64]*domainitem.Item)
	}
	r.nextID++
	it.ID = r.nextID
	r.items[it.ID] = it.Clone()
	return nil
}
func (r *r1SeqItemRepo) Update(_ context.Context, it *domainitem.Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[it.ID] = it.Clone()
	return nil
}
func (r *r1SeqItemRepo) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.items, id)
	return nil
}

type r1LoopRepo struct {
	mu            sync.Mutex
	states        []*domainquest.LoopState
	upsertErr     error
	deactivateErr error
}

func (r *r1LoopRepo) GetAll(_ context.Context, _ int64) ([]*domainquest.LoopState, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*domainquest.LoopState, len(r.states))
	for i, s := range r.states {
		cp := *s
		out[i] = &cp
	}
	return out, nil
}
func (r *r1LoopRepo) Upsert(_ context.Context, state *domainquest.LoopState) (*domainquest.LoopState, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.upsertErr != nil {
		return nil, r.upsertErr
	}
	cp := *state
	r.states = []*domainquest.LoopState{&cp}
	return &cp, nil
}
func (r *r1LoopRepo) Deactivate(_ context.Context, _ int64, loopID int) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.deactivateErr != nil {
		return false, r.deactivateErr
	}
	for _, s := range r.states {
		if s.LoopID == loopID {
			s.Active = false
			s.ActiveQuestID = 0
		}
	}
	return true, nil
}

type r1LoopQuestRepo struct {
	domainquest.Repository
	mu        sync.Mutex
	active    map[int]*domainquest.QuestProgress
	deleteErr error
}

func (r *r1LoopQuestRepo) FindByCharacterAndQuest(_ context.Context, _ int64, qid int) (*domainquest.QuestProgress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.active[qid], nil
}
func (r *r1LoopQuestRepo) FindActiveByCharacter(_ context.Context, _ int64) ([]*domainquest.QuestProgress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*domainquest.QuestProgress, 0, len(r.active))
	for _, q := range r.active {
		out = append(out, q)
	}
	return out, nil
}
func (r *r1LoopQuestRepo) Save(_ context.Context, qp *domainquest.QuestProgress) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.active == nil {
		r.active = make(map[int]*domainquest.QuestProgress)
	}
	r.active[qp.QuestID] = qp
	return nil
}
func (r *r1LoopQuestRepo) Update(_ context.Context, qp *domainquest.QuestProgress) error {
	return r.Save(context.Background(), qp)
}
func (r *r1LoopQuestRepo) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.deleteErr != nil {
		return r.deleteErr
	}
	for qid, qp := range r.active {
		if qp.ID == id {
			delete(r.active, qid)
		}
	}
	return nil
}

func TestFIX66R1_N4_LoopMilestoneChecksBagRoomAndRollsBack(t *testing.T) {
	gd := gamedata.NewManager(nil, zap.NewNop())
	ql, _ := json.Marshal(models.QuestLoopTemplate{ID: 4, Num: 10, Nid: 272})
	qt, _ := json.Marshal(models.QuestTemplate{ID: 7401, Name: "Loop 4", Type: 7, SubType: "7-4", At: 1, Gender: 2, AwardExpRe: 500})
	it4837, _ := json.Marshal(models.ItemTemplateTemplate{ID: 4837, Name: "Bảo Rương Thần Bí", StackMax: 1})
	filler, _ := json.Marshal(models.ItemTemplateTemplate{ID: 9001, Name: "Filler", StackMax: 1})
	_ = gd.GetCache().LoadTable(models.TableQuestLoop, []json.RawMessage{ql})
	_ = gd.GetCache().LoadTable(models.TableQuest, []json.RawMessage{qt})
	_ = gd.GetCache().LoadTable(models.TableItemTemplate, []json.RawMessage{it4837, filler})

	c := domainchar.NewCharacter(uuid.New(), "LoopBag", 1, 0)
	c.ID, c.Level, c.BagSlotNum = 1, 50, 1
	maxSlots := c.MaxBagSlots()
	qp := &domainquest.QuestProgress{ID: 1, CharacterID: 1, QuestID: 7401, Status: domainquest.QuestStatusActive}
	qRepo := &r1LoopQuestRepo{active: map[int]*domainquest.QuestProgress{7401: qp}}
	lRepo := &r1LoopRepo{states: []*domainquest.LoopState{{CharacterID: 1, LoopID: 4, Ft: 9, Active: true, ActiveQuestID: 7401}}}
	bagItems := make(map[int64]*domainitem.Item, maxSlots)
	for i := 0; i < maxSlots; i++ {
		id := int64(i + 1)
		bagItems[id] = &domainitem.Item{ID: id, CharacterID: 1, TemplateID: 9001, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: i, StackCount: 1}
	}
	itemRepo := &r1SeqItemRepo{nextID: int64(maxSlots), items: bagItems}
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetGameDataManager(gd)
	itemSvc.SetCharacterRepository(&atCharRepo{c: c})
	svc := NewService(qRepo, zap.NewNop())
	svc.SetGameDataManager(gd)
	svc.SetCharacterRepository(&atCharRepo{c: c})
	svc.SetItemService(itemSvc)
	svc.SetLoopRepository(lRepo)
	svc.SetRNGFunc(func(int) int { return 99 })

	if _, _, err := svc.CompleteQuest(context.Background(), 1, 7401); RuleErrorMessage(err) != MsgBagFull {
		t.Fatalf("full bag at milestone round must fail with MsgBagFull, got %v", err)
	}
	if qRepo.active[7401] == nil || !lRepo.states[0].Active || lRepo.states[0].Ft != 9 {
		t.Fatalf("failed milestone turn-in must leave loop state untouched")
	}

	delete(itemRepo.items, 1)
	if _, rewards, err := svc.CompleteQuest(context.Background(), 1, 7401); err != nil {
		t.Fatalf("after freeing bag slot, CompleteQuest must succeed: err=%v", err)
	} else {
		notified, _ := rewards["notifiedItems"].([]map[string]interface{})
		if len(notified) != 1 || notified[0]["i"] != 4837 {
			t.Fatalf("expected milestone 4837 in notifiedItems, got %#v", rewards["notifiedItems"])
		}
	}
}

func TestFIX66R1_N6_LoopRollbackOnDeleteUpsertDeactivateErrors(t *testing.T) {
	gd := gamedata.NewManager(nil, zap.NewNop())
	ql, _ := json.Marshal(models.QuestLoopTemplate{ID: 4, Num: 10, Nid: 272})
	qt1, _ := json.Marshal(models.QuestTemplate{ID: 7411, Name: "L1", Type: 7, SubType: "7-4", At: 1, Gender: 2, AwardExpRe: 500})
	qt2, _ := json.Marshal(models.QuestTemplate{ID: 7412, Name: "L2", Type: 7, SubType: "7-4", At: 1, Gender: 2, AwardExpRe: 500})
	it4837, _ := json.Marshal(models.ItemTemplateTemplate{ID: 4837, Name: "Bảo Rương Thần Bí", StackMax: 1})
	_ = gd.GetCache().LoadTable(models.TableQuestLoop, []json.RawMessage{ql})
	_ = gd.GetCache().LoadTable(models.TableQuest, []json.RawMessage{qt1, qt2})
	_ = gd.GetCache().LoadTable(models.TableItemTemplate, []json.RawMessage{it4837})

	runCase := func(name string, ft int, setup func(*r1LoopQuestRepo, *r1LoopRepo)) {
		t.Helper()
		c := domainchar.NewCharacter(uuid.New(), "LoopRb", 1, 0)
		c.ID, c.Level, c.Experience, c.BagSlotNum = 1, 50, 100, 10
		qp := &domainquest.QuestProgress{ID: 1, CharacterID: 1, QuestID: 7411, Status: domainquest.QuestStatusActive}
		qRepo := &r1LoopQuestRepo{active: map[int]*domainquest.QuestProgress{7411: qp}}
		lRepo := &r1LoopRepo{states: []*domainquest.LoopState{{CharacterID: 1, LoopID: 4, Ft: ft, Active: true, ActiveQuestID: 7411}}}
		setup(qRepo, lRepo)
		itemRepo := &r1SeqItemRepo{nextID: 0, items: map[int64]*domainitem.Item{}}
		itemSvc := appitem.NewService(itemRepo, zap.NewNop())
		itemSvc.SetGameDataManager(gd)
		itemSvc.SetCharacterRepository(&atCharRepo{c: c})
		svc := NewService(qRepo, zap.NewNop())
		svc.SetGameDataManager(gd)
		cRepo := &atCharRepo{c: c}
		svc.SetCharacterRepository(cRepo)
		svc.SetItemService(itemSvc)
		svc.SetLoopRepository(lRepo)

		if _, _, err := svc.CompleteQuest(context.Background(), 1, 7411); err == nil {
			t.Fatalf("%s: expected error", name)
		}
		if len(itemRepo.items) != 0 {
			t.Fatalf("%s: milestone item must be rolled back, got %d items", name, len(itemRepo.items))
		}
		if cRepo.c.Experience != 100 {
			t.Fatalf("%s: character EXP must be restored to 100, got %d", name, cRepo.c.Experience)
		}
		if qRepo.active[7411] == nil {
			t.Fatalf("%s: active quest progress must be restored", name)
		}
		if !lRepo.states[0].Active || lRepo.states[0].Ft != ft {
			t.Fatalf("%s: loop state must be restored, got %#v", name, lRepo.states[0])
		}
	}

	runCase("delete_error", 9, func(q *r1LoopQuestRepo, _ *r1LoopRepo) {
		q.deleteErr = errors.New("delete failed")
	})
	runCase("upsert_error", 4, func(_ *r1LoopQuestRepo, l *r1LoopRepo) {
		l.upsertErr = errors.New("upsert failed")
	})
	runCase("deactivate_error", 9, func(_ *r1LoopQuestRepo, l *r1LoopRepo) {
		l.deactivateErr = errors.New("deactivate failed")
	})
}
