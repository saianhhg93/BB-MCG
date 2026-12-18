// Open-sourced by BaoLT

package item

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"testing"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

type itemGiftTestPetService struct {
	mu          sync.Mutex
	templateIDs []int
	pets        []*domainpet.Pet
}

func (s *itemGiftTestPetService) ContractPets(ctx context.Context, charID int64, templateIDs []int) ([]*domainpet.Pet, error) {
	s.mu.Lock()
	s.templateIDs = append([]int(nil), templateIDs...)
	s.mu.Unlock()
	return s.pets, nil
}

func (s *itemGiftTestPetService) ContractPetsWithQuality(ctx context.Context, charID int64, templateIDs []int, quality int) ([]*domainpet.Pet, error) {
	return s.ContractPets(ctx, charID, templateIDs)
}

func TestItemHandler_UseItem_SinglePetGiftDoesNotQueueMultiSelect(t *testing.T) {
	char := &domainchar.Character{ID: 1, Name: "tester", Level: 10}
	giftItem := &domainitem.Item{
		ID:          301,
		CharacterID: char.ID,
		TemplateID:  5002,
		ItemType:    domainitem.ItemTypeConsumable,
		SlotType:    domainitem.SlotTypeBag,
		SlotIndex:   0,
		StackCount:  1,
	}

	handler, ctx := buildItemTestHandler(t, char, giftItem)
	loadItemHandlerGiftTemplate(t, handler, models.ItemTemplateTemplate{
		ID:          5002,
		Name:        "Tui Qua Kim Nguu",
		Type:        550,
		UseType:     1,
		Description: "Mo chon nhan pet Kim Nguu pham chat 1.5",
	})
	loadItemHandlerCreatureTemplate(t, handler, models.CreatureTemplate{
		ID:   702,
		Name: "Kim Nguu",
	})

	petService := &itemGiftTestPetService{
		pets: []*domainpet.Pet{{
			ID:          9002,
			CharacterID: char.ID,
			TemplateID:  702,
			Name:        "Kim Nguu",
			Property:    map[string]interface{}{"state": 3},
		}},
	}
	handler.itemService.SetPetService(petService)

	resp, err := handler.UseItem(ctx, []interface{}{float64(1), float64(-1), float64(giftItem.ID)})
	if err != nil {
		t.Fatalf("UseItem() error = %v", err)
	}

	result, ok := resp.(map[string]interface{})
	if !ok {
		t.Fatalf("expected map response, got %T", resp)
	}
	if success, _ := result["success"].(bool); !success {
		t.Fatalf("expected success=true, got %#v", result["success"])
	}
	if len(petService.templateIDs) != 1 || petService.templateIDs[0] != 702 {
		t.Fatalf("ContractPets() templateIDs = %v, want [702]", petService.templateIDs)
	}

	handler.pendingGiftBoxesMu.Lock()
	_, hasPendingGiftBox := handler.pendingGiftBoxes[char.ID]
	handler.pendingGiftBoxesMu.Unlock()
	if hasPendingGiftBox {
		t.Fatalf("expected no pending gift box for single-pet gift")
	}

	if _, err := handler.itemService.GetItemByID(ctx.Context, char.ID, giftItem.ID); !pkgerrors.Is(err, pkgerrors.ErrItemNotFound) {
		t.Fatalf("expected gift item to be consumed, got %v", err)
	}
}

func loadItemHandlerGiftTemplate(t *testing.T, handler *Handler, template models.ItemTemplateTemplate) {
	t.Helper()

	raw, err := json.Marshal(template)
	if err != nil {
		t.Fatalf("marshal item template: %v", err)
	}
	if err := handler.gameData.GetCache().LoadTable(models.TableItemTemplate, []json.RawMessage{raw}); err != nil {
		t.Fatalf("load item template: %v", err)
	}
}

func loadItemHandlerCreatureTemplate(t *testing.T, handler *Handler, template models.CreatureTemplate) {
	t.Helper()

	raw, err := json.Marshal(template)
	if err != nil {
		t.Fatalf("marshal creature template: %v", err)
	}
	if err := handler.gameData.GetCache().LoadTable(models.TableCreature, []json.RawMessage{raw}); err != nil {
		t.Fatalf("load creature template: %v", err)
	}
}

func TestItemHandler_UseItem_MultiPetGiftSendsItemIDInItemMultitoSel(t *testing.T) {
	char := &domainchar.Character{ID: 1, Name: "tester", Level: 10}
	giftItem := &domainitem.Item{
		ID:          42,
		CharacterID: char.ID,
		TemplateID:  6050,
		ItemType:    domainitem.ItemTypeConsumable,
		SlotType:    domainitem.SlotTypeBag,
		SlotIndex:   0,
		StackCount:  1,
	}

	handler, ctx := buildItemTestHandler(t, char, giftItem)
	loadItemHandlerGiftTemplate(t, handler, models.ItemTemplateTemplate{
		ID:          6050,
		Name:        "Túi Quà Pet Siêu Cấp",
		Type:        550,
		UseType:     1,
		Description: "Chứa 12 pet lam (tự chọn 1 loại) và 1 Nội Đơn Tinh Linh",
	})
	preferredCIDs := []int{903, 776, 876, 735, 488, 721, 953, 902, 921, 1177, 1151, 1088}
	for _, cid := range preferredCIDs {
		loadItemHandlerCreatureTemplate(t, handler, models.CreatureTemplate{
			ID:       int64(cid),
			Name:     fmt.Sprintf("Pet_%d", cid),
			GrowBase: 1.5,
		})
	}

	petService := &itemGiftTestPetService{
		pets: []*domainpet.Pet{{
			ID:          9003,
			CharacterID: char.ID,
			TemplateID:  903,
			Name:        "Tho Baby",
			Property:    map[string]interface{}{"state": 3},
		}},
	}
	handler.itemService.SetPetService(petService)

	resp, err := handler.UseItem(ctx, []interface{}{float64(1), float64(-1), float64(giftItem.ID)})
	if err != nil {
		t.Fatalf("UseItem() error = %v", err)
	}
	result, ok := resp.(map[string]interface{})
	if !ok {
		t.Fatalf("expected map response, got %T", resp)
	}
	if success, _ := result["success"].(bool); !success {
		t.Fatalf("expected success=true, got %#v", result["success"])
	}

	handler.pendingGiftBoxesMu.Lock()
	pending := handler.pendingGiftBoxes[char.ID]
	handler.pendingGiftBoxesMu.Unlock()
	if pending == nil {
		t.Fatalf("expected pending gift box for char %d", char.ID)
	}
	if pending.ItemID != giftItem.ID {
		t.Fatalf("pending.ItemID = %d, want %d", pending.ItemID, giftItem.ID)
	}
	if len(pending.Choices) != 12 {
		t.Fatalf("len(pending.Choices) = %d, want 12", len(pending.Choices))
	}
	expectedCID := pending.Choices[0].ID

	selResp, err := handler.SelMultiItemByIdx(ctx, []interface{}{float64(giftItem.ID), float64(0)})
	if err != nil {
		t.Fatalf("SelMultiItemByIdx() error = %v", err)
	}
	if selResp != 0 {
		t.Fatalf("SelMultiItemByIdx() = %#v, want 0", selResp)
	}
	if len(petService.templateIDs) != 1 || petService.templateIDs[0] != expectedCID {
		t.Fatalf("ContractPets() templateIDs = %v, want [%d]", petService.templateIDs, expectedCID)
	}
	if _, err := handler.itemService.GetItemByID(ctx.Context, char.ID, giftItem.ID); !pkgerrors.Is(err, pkgerrors.ErrItemNotFound) {
		t.Fatalf("expected gift item to be consumed, got %v", err)
	}
}

func TestItemHandler_UseItem_ItemMultitoSelPackItemListIsOrderedArray(t *testing.T) {
	char := &domainchar.Character{ID: 1, Name: "tester", Level: 10}
	giftItem := &domainitem.Item{
		ID:          77,
		CharacterID: char.ID,
		TemplateID:  6050,
		ItemType:    domainitem.ItemTypeConsumable,
		SlotType:    domainitem.SlotTypeBag,
		SlotIndex:   0,
		StackCount:  1,
	}

	handler, ctx := buildItemTestHandler(t, char, giftItem)
	loadItemHandlerGiftTemplate(t, handler, models.ItemTemplateTemplate{
		ID:          6050,
		Name:        "Túi Quà Pet Siêu Cấp",
		Type:        550,
		UseType:     1,
		Description: "Chứa 12 pet lam (tự chọn 1 loại) và 1 Nội Đơn Tinh Linh",
	})
	for _, cid := range []int{903, 776, 876, 735} {
		loadItemHandlerCreatureTemplate(t, handler, models.CreatureTemplate{
			ID:       int64(cid),
			Name:     fmt.Sprintf("Pet_%d", cid),
			ShowAble: 1,
			UseLv:    50,
			QLevel:   3,
			IconCode: 3060100100020,
			ResCode:  2060100100020,
			GrowBase: 1.5,
		})
	}

	resp, err := handler.UseItem(ctx, []interface{}{float64(1), float64(-1), float64(giftItem.ID)})
	if err != nil {
		t.Fatalf("UseItem() error = %v", err)
	}
	result, _ := resp.(map[string]interface{})
	if success, _ := result["success"].(bool); !success {
		t.Fatalf("expected success=true, got %#v", result)
	}

	handler.pendingGiftBoxesMu.Lock()
	pending := handler.pendingGiftBoxes[char.ID]
	handler.pendingGiftBoxesMu.Unlock()
	if pending == nil || len(pending.Choices) != 4 || len(pending.ChoicesByIdx) != 4 {
		t.Fatalf("unexpected pending gift box state: %+v", pending)
	}
	if pending.Choices[0].ID != 735 || pending.Choices[1].ID != 776 || pending.Choices[2].ID != 876 || pending.Choices[3].ID != 903 {
		t.Fatalf("expected deterministic ID-sorted choices [735 776 876 903], got %+v", pending.Choices)
	}
}

func TestPetDTO_AndCreatureCacheTrackerFor2331(t *testing.T) {
	p := &domainpet.Pet{
		ID:          9,
		CharacterID: 1,
		TemplateID:  2331,
		Name:        "Kim Lan Tinh Trạch",
		Level:       1,
		GrowRate:    1.9,
		Property:    map[string]interface{}{"state": 3},
	}
	dto := p.ToDTO()
	data, ok := dto["data"].(map[string]interface{})
	if !ok || data == nil {
		t.Fatalf("expected non-nil dto.data")
	}
	if _, ok := data["creatureData"].(map[string]interface{}); !ok {
		t.Fatalf("expected non-nil creatureData in dto.data, got %#v", data["creatureData"])
	}
	if _, ok := data["property"].(map[string]interface{}); !ok {
		t.Fatalf("expected non-nil property in dto.data")
	}
	if _, ok := data["pi"].(map[string]interface{}); !ok {
		t.Fatalf("expected non-nil pi in dto.data")
	}
	if _, ok := data["soulInfo"].(map[string]interface{}); !ok {
		t.Fatalf("expected non-nil soulInfo in dto.data")
	}

	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	if !conn.HasLoadedCreatureTemplate(2292) {
		t.Fatalf("expected embedded SWF creature 2292 to be marked loaded")
	}
	if conn.HasLoadedCreatureTemplate(2331) {
		t.Fatalf("expected non-SWF creature 2331 to require preload before gdc(12, 2331)")
	}
	done := make(chan bool, 1)
	go func() {
		done <- conn.WaitForCreatureTemplateLoaded(2331, time.Second)
	}()
	time.Sleep(20 * time.Millisecond)
	conn.MarkCreatureTemplateLoaded(2331)
	if !<-done {
		t.Fatalf("expected WaitForCreatureTemplateLoaded(2331) to wake up")
	}
	if !conn.HasLoadedCreatureTemplate(2331) {
		t.Fatalf("expected creature 2331 to be cached after MarkCreatureTemplateLoaded")
	}
}

func TestSelMultiItemByIdx_ConcurrentSinglePickIsAtomic(t *testing.T) {
	char := &domainchar.Character{ID: 77, Name: "racer", Level: 20}
	giftItem := &domainitem.Item{
		ID:          401,
		CharacterID: char.ID,
		TemplateID:  6050,
		ItemType:    domainitem.ItemTypeConsumable,
		SlotType:    domainitem.SlotTypeBag,
		SlotIndex:   0,
		StackCount:  1,
	}
	handler, ctx := buildItemTestHandler(t, char, giftItem)
	loadItemHandlerGiftTemplate(t, handler, models.ItemTemplateTemplate{
		ID:          6050,
		Name:        "Túi Quà Pet Siêu Cấp",
		Type:        550,
		UseType:     1,
		Description: "Chứa 12 pet lam (tự chọn 1 loại) và 1 Nội Đơn Tinh Linh",
	})
	for _, cid := range []int{735, 776} {
		loadItemHandlerCreatureTemplate(t, handler, models.CreatureTemplate{
			ID:       int64(cid),
			Name:     fmt.Sprintf("Pet_%d", cid),
			ShowAble: 1,
			UseLv:    50,
			QLevel:   3,
			IconCode: 3060100100020,
			ResCode:  2060100100020,
			GrowBase: 1.5,
		})
	}
	petSvc := &itemGiftTestPetService{
		pets: []*domainpet.Pet{{
			ID:          9901,
			CharacterID: char.ID,
			TemplateID:  735,
			Name:        "Pet_735",
			Property:    map[string]interface{}{"state": 3},
		}},
	}
	handler.itemService.SetPetService(petSvc)

	if _, err := handler.UseItem(ctx, []interface{}{float64(1), float64(-1), float64(giftItem.ID)}); err != nil {
		t.Fatalf("UseItem() error = %v", err)
	}
	handler.pendingGiftBoxesMu.Lock()
	hasPending := handler.pendingGiftBoxes[char.ID] != nil
	handler.pendingGiftBoxesMu.Unlock()
	if !hasPending {
		t.Fatalf("expected pending gift box to be queued before concurrent SelMultiItemByIdx")
	}

	const workers = 8
	var wg sync.WaitGroup
	results := make([]int, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(slot int) {
			defer wg.Done()
			res, err := handler.SelMultiItemByIdx(ctx, []interface{}{float64(giftItem.ID), float64(0)})
			if err != nil {
				results[slot] = -99
				return
			}
			switch v := res.(type) {
			case int:
				results[slot] = v
			default:
				results[slot] = -99
			}
		}(i)
	}
	wg.Wait()

	successes := 0
	for _, v := range results {
		if v == 0 {
			successes++
		} else if v != -1 {
			t.Fatalf("unexpected SelMultiItemByIdx result %d", v)
		}
	}
	if successes != 1 {
		t.Fatalf("expected exactly 1 winning pick, got %d (results=%v)", successes, results)
	}
}
