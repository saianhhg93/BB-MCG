// FIX_86_R1 test verifying R2: Step 4 rollback sends SendLedger callbacks with the recreated item ID to the client.
package npc

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	appfestival "mcgame-server/internal/application/festival"
	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/pkg/gametime"

	"github.com/google/uuid"
	"go.uber.org/zap/zaptest"
)

type r2Callback struct {
	method string
	args   []interface{}
}

type r2Transport struct {
	calls []r2Callback
}

func (t *r2Transport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	t.calls = append(t.calls, r2Callback{method: method, args: args})
	return nil
}

func (t *r2Transport) WriteCommandSync(_ context.Context, method string, args []interface{}) error {
	t.calls = append(t.calls, r2Callback{method: method, args: args})
	return nil
}

func (t *r2Transport) WriteResult(_ context.Context, _ int64, _ interface{}) error { return nil }
func (t *r2Transport) WriteError(_ context.Context, _ int64, _ error) error        { return nil }
func (t *r2Transport) Kind() string                                                { return "rtmp" }
func (t *r2Transport) Close() error                                                { return nil }

type r2SeqItemRepo struct {
	nextID int64
	items  map[int64]*domainitem.Item
}

func (r *r2SeqItemRepo) FindByID(_ context.Context, id int64) (*domainitem.Item, error) {
	it := r.items[id]
	if it == nil {
		return nil, errors.New("not found")
	}
	return it.Clone(), nil
}
func (r *r2SeqItemRepo) FindByCharacterID(_ context.Context, charID int64) ([]*domainitem.Item, error) {
	out := make([]*domainitem.Item, 0)
	for _, it := range r.items {
		if it.CharacterID == charID {
			out = append(out, it.Clone())
		}
	}
	return out, nil
}
func (r *r2SeqItemRepo) FindByCharacterAndSlotType(_ context.Context, charID int64, slotType domainitem.SlotType) ([]*domainitem.Item, error) {
	out := make([]*domainitem.Item, 0)
	for _, it := range r.items {
		if it.CharacterID == charID && it.SlotType == slotType {
			out = append(out, it.Clone())
		}
	}
	return out, nil
}
func (r *r2SeqItemRepo) FindEquipped(_ context.Context, _ int64) ([]*domainitem.Item, error) {
	return nil, nil
}
func (r *r2SeqItemRepo) FindBySlot(_ context.Context, charID int64, slotType domainitem.SlotType, slotIndex int) (*domainitem.Item, error) {
	for _, it := range r.items {
		if it.CharacterID == charID && it.SlotType == slotType && it.SlotIndex == slotIndex {
			return it.Clone(), nil
		}
	}
	return nil, errors.New("not found")
}
func (r *r2SeqItemRepo) Create(_ context.Context, it *domainitem.Item) error {
	r.nextID++
	it.ID = r.nextID
	r.items[it.ID] = it.Clone()
	return nil
}
func (r *r2SeqItemRepo) Update(_ context.Context, it *domainitem.Item) error {
	r.items[it.ID] = it.Clone()
	return nil
}
func (r *r2SeqItemRepo) Delete(_ context.Context, id int64) error {
	delete(r.items, id)
	return nil
}
func (r *r2SeqItemRepo) DeleteByCharacterID(_ context.Context, charID int64) error {
	for id, it := range r.items {
		if it.CharacterID == charID {
			delete(r.items, id)
		}
	}
	return nil
}
func (r *r2SeqItemRepo) UpdateStack(_ context.Context, id int64, count int) error {
	if it := r.items[id]; it != nil {
		it.StackCount = count
	}
	return nil
}
func (r *r2SeqItemRepo) MoveItem(_ context.Context, id int64, slotType domainitem.SlotType, slotIndex int) error {
	if it := r.items[id]; it != nil {
		it.SlotType = slotType
		it.SlotIndex = slotIndex
	}
	return nil
}
func (r *r2SeqItemRepo) FindFirstEmptySlot(_ context.Context, charID int64, slotType domainitem.SlotType, maxSlots int) (int, error) {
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
func (r *r2SeqItemRepo) CountBySlotType(_ context.Context, charID int64, slotType domainitem.SlotType) (int, error) {
	n := 0
	for _, it := range r.items {
		if it.CharacterID == charID && it.SlotType == slotType {
			n++
		}
	}
	return n, nil
}

type r2FailUpdateCharRepo struct {
	npcTetCharRepo
}

func (r *r2FailUpdateCharRepo) Update(_ context.Context, _ *domainchar.Character) error {
	return errors.New("char update failed")
}

func TestFIX86R2_Step4RollbackSendsUpdatedBagLedgerToClient(t *testing.T) {
	logger := zaptest.NewLogger(t)
	gd := gamedata.NewManager(nil, logger)
	rawQ := make([]json.RawMessage, 0, 4)
	for _, q := range []models.QuestTemplate{
		{ID: 1762, MinLevel: 25, MaxLevel: 34, AwardExpRe: 30000},
		{ID: 1763, MinLevel: 35, MaxLevel: 44, AwardExpRe: 50000},
		{ID: 1764, MinLevel: 45, MaxLevel: 54, AwardExpRe: 80000},
		{ID: 1765, MinLevel: 55, MaxLevel: 160, AwardExpRe: 100000},
	} {
		b, _ := json.Marshal(q)
		rawQ = append(rawQ, b)
	}
	_ = gd.GetCache().LoadTable(models.TableQuest, rawQ)
	rawI := make([]json.RawMessage, 0, 2)
	for _, it := range []models.ItemTemplateTemplate{
		{ID: 731, Name: "Đông Huyền Lệnh Kỳ", Type: 550, Kind: 5, StackMax: 99999},
		{ID: 1288, Name: "Kẹo Ngưu Ngưu", Type: 508, Kind: 5, StackMax: 99999},
	} {
		b, _ := json.Marshal(it)
		rawI = append(rawI, b)
	}
	_ = gd.GetCache().LoadTable(models.TableItemTemplate, rawI)

	char := domainchar.NewCharacter(uuid.New(), "R2Hero", 1, 1)
	char.ID, char.Level, char.MapID, char.BagSlotNum = 1, 40, 9, 30
	charRepo := &r2FailUpdateCharRepo{npcTetCharRepo: npcTetCharRepo{char: char}}

	itemRepo := &r2SeqItemRepo{nextID: 10, items: map[int64]*domainitem.Item{}}
	oldCandy := &domainitem.Item{
		CharacterID: 1, TemplateID: appfestival.TetItemCandy, ItemType: domainitem.ItemTypeQuest,
		SlotType: domainitem.SlotTypeQuestBag, SlotIndex: 0, StackCount: 100, IsBound: true,
	}
	_ = itemRepo.Create(context.Background(), oldCandy)
	oldCandyID := oldCandy.ID

	itemSvc := appitem.NewService(itemRepo, logger)
	itemSvc.SetCharacterRepository(charRepo)
	itemSvc.SetGameDataManager(gd)

	festSvc := appfestival.NewService(charRepo, itemSvc, nil, gd, npcTetLimiter{}, nil, appfestival.DefaultTetConfig(), logger)
	festSvc.SetNowFunc(func() time.Time { return time.Date(2027, 2, 4, 12, 0, 0, 0, gametime.ICT) })

	h := NewHandler(nil, nil, nil, nil, nil, logger)
	h.SetGameDataManager(gd)
	h.SetItemService(itemSvc)
	h.SetFestivalService(festSvc)

	tr := &r2Transport{}
	conn := infrartmp.NewConnection(1, nil, nil, logger)
	conn.SetSceneInfo(9, 1)
	conn.SetTransport(tr)
	ctx := &infrartmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "1", Connection: conn}

	if _, err := h.NpcScript(ctx, []interface{}{"tet_submit_candy"}); err != nil {
		t.Fatalf("NpcScript returned err: %v", err)
	}

	var recreatedID int64
	for id, it := range itemRepo.items {
		if it.TemplateID == appfestival.TetItemCandy && it.SlotType == domainitem.SlotTypeQuestBag {
			recreatedID = id
		}
		if it.TemplateID == appfestival.TetItemBanner {
			t.Fatalf("banner 731 must be rolled back, found %+v", it)
		}
	}
	if recreatedID == 0 || recreatedID == oldCandyID {
		t.Fatalf("expected candy recreated with new ID != %d, got %d", oldCandyID, recreatedID)
	}

	sawDelOld, sawAddNew, sawNpcMsg := false, false, false
	for _, call := range tr.calls {
		switch call.method {
		case "onDelCharactorSlot":
			if len(call.args) > 0 && call.args[0] == float64(oldCandyID) {
				sawDelOld = true
			}
		case "onAddCharactorSlot":
			if len(call.args) > 0 {
				if dto, ok := call.args[0].(map[string]interface{}); ok {
					if idVal, ok := dto["id"]; ok && (idVal == recreatedID || idVal == float64(recreatedID) || idVal == int(recreatedID)) {
						sawAddNew = true
					}
					if tidVal, ok := dto["tid"]; ok && (tidVal == appfestival.TetItemBanner || tidVal == float64(appfestival.TetItemBanner)) {
						t.Fatalf("must not push rolled-back banner 731 to client: %+v", dto)
					}
				}
			}
		case "onNpcMsg":
			sawNpcMsg = true
		}
	}
	if !sawDelOld || !sawAddNew || !sawNpcMsg {
		t.Fatalf("expected delOld=%v addNew=%v npcMsg=%v; calls=%#v", sawDelOld, sawAddNew, sawNpcMsg, tr.calls)
	}
}
