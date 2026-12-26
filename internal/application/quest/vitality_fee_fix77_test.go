// FIX_77 D1/B3 tests: rt=13 vitality fee with midnight refund to old day (#19),
// CallBoard bag-full rollback (#12), and L4/L5 material compatibility for 2769/3155 (#11).
package quest

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/pkg/gametime"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type fix77VitalitySpender struct {
	byDay map[string]int
	spend int
}

func (s *fix77VitalitySpender) SpendVitality(_ context.Context, _ int64, amount int) (bool, int, time.Time, error) {
	day := time.Date(2026, 12, 26, 0, 0, 0, 0, gametime.ICT)
	key := gametime.DayKey(day)
	rem := s.byDay[key]
	if rem < amount {
		return false, rem, day, nil
	}
	s.byDay[key] = rem - amount
	s.spend += amount
	return true, s.byDay[key], day, nil
}

func (s *fix77VitalitySpender) RefundVitality(_ context.Context, _ int64, day time.Time, amount int) error {
	key := gametime.DayKey(day)
	s.byDay[key] += amount
	return nil
}

func TestFIX77D1_VitalityFeeMidnightRefundAndMaterialLevels(t *testing.T) {
	ctx := context.Background()
	gd := gamedata.NewManager(nil, zap.NewNop())
	q2769, _ := json.Marshal(models.QuestTemplate{ID: 2769, Name: "Ngọc 4", Type: 6, Rt: 13, Rn: 6, Gender: 2})
	q3155, _ := json.Marshal(models.QuestTemplate{ID: 3155, Name: "Ngọc 5", Type: 6, Rt: 13, Rn: 30, Gender: 2})
	r2769, _ := json.Marshal(models.QuestRequireTemplate{ID: 1, Qid: 2769, Kind: 1, Type: 29, ItemID: 22, Num: 1, Q: 11})
	r3155, _ := json.Marshal(models.QuestRequireTemplate{ID: 2, Qid: 3155, Kind: 1, Type: 29, ItemID: 22, Num: 1, Q: 16})
	it22, _ := json.Marshal(models.ItemTemplateTemplate{ID: 22, Name: "Ngọc", Kind: 6, StackMax: 99})
	it1407, _ := json.Marshal(models.ItemTemplateTemplate{ID: 1407, Name: "Lệnh Bài", Kind: 5, StackMax: 99})
	qCB, _ := json.Marshal(models.QuestTemplate{ID: 9301, Name: "FullCB", Type: 9, MinLevel: 1, MaxLevel: 160, Gender: 2, AwardExpRe: 500})
	_ = gd.GetCache().LoadTable(models.TableQuest, []json.RawMessage{q2769, q3155, qCB})
	_ = gd.GetCache().LoadTable(models.TableQuestRequire, []json.RawMessage{r2769, r3155})
	_ = gd.GetCache().LoadTable(models.TableItemTemplate, []json.RawMessage{it22, it1407})

	c := domainchar.NewCharacter(uuid.New(), "VitHero", 1, 0)
	c.ID, c.Level, c.BagSlotNum = 1, 100, 1
	qRepo := &cbCountQuestRepo{feeTestQuestRepo: &feeTestQuestRepo{}}
	sp := &fix77VitalitySpender{byDay: map[string]int{"2026-12-26": 100, "2026-12-27": 0}}
	svc := NewService(qRepo, zap.NewNop())
	svc.SetGameDataManager(gd)
	svc.SetCharacterRepository(&atCharRepo{c: c})
	svc.SetDailyActSpender(sp)

	qRepo.saveErr = errors.New("save failed after midnight")
	_, _, fee, err := svc.AcceptQuestWithFeeInfo(ctx, 1, 2769, nil)
	if err == nil || fee.Amount != 0 {
		t.Fatalf("expected save error, got err=%v fee=%+v", err, fee)
	}
	if sp.byDay["2026-12-26"] != 100 || sp.byDay["2026-12-27"] != 0 {
		t.Fatalf("refund must return to old day 2026-12-26: %+v", sp.byDay)
	}

	qRepo.saveErr = nil
	if _, _, fee, err := svc.AcceptQuestWithFeeInfo(ctx, 1, 2769, svc.GetInitialObjectives(2769)); err != nil || fee.VitalityRemaining != 94 {
		t.Fatalf("rt=13 accept failed: err=%v fee=%+v", err, fee)
	}

	itemRepo := &cbItemRepo{b3ItemRepo: &b3ItemRepo{items: map[int64]*domainitem.Item{}}}
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetGameDataManager(gd)
	itemSvc.SetCharacterRepository(&atCharRepo{c: c})
	svc.SetItemService(itemSvc)

	itemRepo.items[1] = &domainitem.Item{ID: 1, CharacterID: 1, TemplateID: 22, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1, ColorCode: 0}
	if _, _, err := svc.CompleteQuest(ctx, 1, 2769); err == nil {
		t.Fatal("L1 Ngọc (colorCode=0) must NOT satisfy quest 2769 (q=11, L4)")
	}
	itemRepo.items[1].ColorCode = 3
	if _, _, err := svc.CompleteQuest(ctx, 1, 2769); err != nil {
		t.Fatalf("L4 Ngọc (colorCode=3) must satisfy quest 2769: %v", err)
	}

	if _, err := svc.AcceptQuest(ctx, 1, 3155, svc.GetInitialObjectives(3155)); err != nil {
		t.Fatal(err)
	}
	itemRepo.items[2] = &domainitem.Item{ID: 2, CharacterID: 1, TemplateID: 22, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1, ColorCode: 4}
	if _, _, err := svc.CompleteQuest(ctx, 1, 3155); err != nil {
		t.Fatalf("L5 Ngọc (colorCode=4) must satisfy quest 3155: %v", err)
	}

	maxSlots := c.MaxBagSlots()
	for i := 0; i < maxSlots; i++ {
		id := int64(10 + i)
		itemRepo.items[id] = &domainitem.Item{ID: id, CharacterID: 1, TemplateID: 9999, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: i, StackCount: 1}
	}
	qRepo.active = append(qRepo.active, &domainquest.QuestProgress{ID: 99, CharacterID: 1, QuestID: 9301, Status: domainquest.QuestStatusActive})
	if _, _, err := svc.CompleteQuest(ctx, 1, 9301); RuleErrorMessage(err) != MsgBagFull {
		t.Fatalf("full bag callboard must return MsgBagFull, got %v", err)
	}
	if len(qRepo.active) == 0 {
		t.Fatal("full bag callboard must preserve active quest")
	}
}
