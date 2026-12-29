// FIX_88 Part B tests: usage hints for 11 PRS Chân Hồn items and 1540 (even with legacy wrong awards),
// item 1169 granting pet 367, and Platinum Egg 6983 granting 7 items with bag capacity checks.
package item

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/giftseed"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	fix88PRSSoulHint = "Hãy mở bảng Chân Hồn Thần Thú, mục Thần Hóa để kích hoạt hình dạng này. Vật phẩm được giữ nguyên trong túi."
	fix88PasarHint   = "Thu thập đủ 30 Mảnh Pasar rồi mở bảng Chân Hồn Thần Thú, mục Thần Hóa để kích hoạt. Vật phẩm được giữ nguyên trong túi."
	fix88DragonHint  = "Chìa Khóa Long Hồn tạm chưa mở sử dụng, vật phẩm được giữ nguyên trong túi."
)

type fix88RecordingPets struct {
	awardEffectTestPetService
	contracted []int
}

func (p *fix88RecordingPets) ContractPets(_ context.Context, _ int64, templateIDs []int) ([]*domainpet.Pet, error) {
	p.contracted = append(p.contracted, templateIDs...)
	out := make([]*domainpet.Pet, 0, len(templateIDs))
	for _, tid := range templateIDs {
		out = append(out, &domainpet.Pet{ID: int64(100 + len(out)), TemplateID: tid, Name: "Pet"})
	}
	return out, nil
}

func (p *fix88RecordingPets) ContractPetsWithAwardQuality(ctx context.Context, charID int64, templateIDs []int, quality float64) ([]*domainpet.Pet, error) {
	return p.ContractPets(ctx, charID, templateIDs)
}

func loadFix88JSON(t *testing.T, mgr *gamedata.Manager, table string, row interface{}) {
	t.Helper()
	raw, err := json.Marshal(row)
	if err != nil {
		t.Fatalf("marshal %s: %v", table, err)
	}
	if err := mgr.GetCache().LoadTable(table, []json.RawMessage{raw}); err != nil {
		t.Fatalf("load %s: %v", table, err)
	}
}

func TestFix88B_UsageHintItemsNeverConsumedEvenWithLegacyAwards(t *testing.T) {
	cases := []struct {
		itemID   int
		itemType float64
		wantHint string
		awards   []models.ItemAwardTemplate
	}{
		{1540, 509, fix88DragonHint, []models.ItemAwardTemplate{{ID: 160732, ItemID: 1540, AwardID: 496, Type: 12, Count: 1, Rate: 100, Quality: 15, Payload: map[string]interface{}{"guaranteed": true}}}},
		{5303, 550, fix88PRSSoulHint, []models.ItemAwardTemplate{{ID: 161501, ItemID: 5303, AwardID: 797, Type: 12, Count: 1, Rate: 5000}, {ID: 161502, ItemID: 5303, AwardID: 825, Type: 12, Count: 1, Rate: 5000}}},
		{5304, 550, fix88PRSSoulHint, []models.ItemAwardTemplate{{ID: 161503, ItemID: 5304, AwardID: 797, Type: 12, Count: 1, Rate: 100, Quality: 15, Payload: map[string]interface{}{"guaranteed": true}}}},
		{5305, 550, fix88PRSSoulHint, []models.ItemAwardTemplate{{ID: 161504, ItemID: 5305, AwardID: 797, Type: 12, Count: 1, Rate: 5000}, {ID: 161505, ItemID: 5305, AwardID: 1344, Type: 12, Count: 1, Rate: 5000}}},
		{5342, 550, fix88PRSSoulHint, []models.ItemAwardTemplate{{ID: 161507, ItemID: 5342, AwardID: 797, Type: 12, Count: 1, Rate: 100, Quality: 15, Payload: map[string]interface{}{"guaranteed": true}}}},
		{5351, 550, fix88PasarHint, []models.ItemAwardTemplate{{ID: 161508, ItemID: 5351, AwardID: 797, Type: 12, Count: 1, Rate: 100, Quality: 15, Payload: map[string]interface{}{"guaranteed": true}}}},
		{6187, 550, fix88PRSSoulHint, []models.ItemAwardTemplate{{ID: 161778, ItemID: 6187, AwardID: 797, Type: 12, Count: 1, Rate: 100, Quality: 15, Payload: map[string]interface{}{"guaranteed": true}}}},
		{6196, 550, fix88PRSSoulHint, []models.ItemAwardTemplate{{ID: 161779, ItemID: 6196, AwardID: 797, Type: 12, Count: 1, Rate: 100, Quality: 15, Payload: map[string]interface{}{"guaranteed": true}}}},
		{6201, 550, fix88PRSSoulHint, []models.ItemAwardTemplate{{ID: 161780, ItemID: 6201, AwardID: 797, Type: 12, Count: 1, Rate: 100, Quality: 15, Payload: map[string]interface{}{"guaranteed": true}}}},
		{6295, 550, fix88PRSSoulHint, []models.ItemAwardTemplate{{ID: 161806, ItemID: 6295, AwardID: 797, Type: 12, Count: 1, Rate: 100, Quality: 15, Payload: map[string]interface{}{"guaranteed": true}}}},
		{6527, 550, fix88PRSSoulHint, []models.ItemAwardTemplate{{ID: 161841, ItemID: 6527, AwardID: 797, Type: 12, Count: 1, Rate: 100, Quality: 15, Payload: map[string]interface{}{"guaranteed": true}}}},
		{6528, 550, fix88PRSSoulHint, []models.ItemAwardTemplate{{ID: 161842, ItemID: 6528, AwardID: 797, Type: 12, Count: 1, Rate: 100, Quality: 15, Payload: map[string]interface{}{"guaranteed": true}}}},
	}

	for _, tc := range cases {
		mgr := gamedata.NewManager(nil, zap.NewNop())
		loadFix88JSON(t, mgr, models.TableItemTemplate, models.ItemTemplateTemplate{ID: int64(tc.itemID), Name: "Item", Type: tc.itemType, UseType: 1, StackMax: 99})
		for _, a := range tc.awards {
			loadFix88JSON(t, mgr, models.TableItemAward, a)
		}
		repo := newItemServiceTestRepo()
		pets := &fix88RecordingPets{}
		svc := NewService(repo, zap.NewNop())
		svc.SetGameDataManager(mgr)
		svc.SetPetService(pets)
		char := &character.Character{ID: 7, Level: 120, BagSlots: 60}
		repo.items[5000] = &domainitem.Item{ID: 5000, CharacterID: char.ID, TemplateID: tc.itemID, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 1, StackCount: 2}

		_, res, err := svc.UseItem(context.Background(), char, 5000, &UseContext{})
		if err != nil {
			t.Errorf("UseItem(%d) err = %v, want nil", tc.itemID, err)
			continue
		}
		if res["consumed"] != false || res["message"] != tc.wantHint {
			t.Errorf("UseItem(%d) got consumed=%v message=%q, want false / %q", tc.itemID, res["consumed"], res["message"], tc.wantHint)
		}
		if repo.items[5000] == nil || repo.items[5000].StackCount != 2 || len(pets.contracted) != 0 {
			t.Errorf("UseItem(%d) mutated stack=%v pets=%v", tc.itemID, repo.items[5000], pets.contracted)
		}

		multiRes, err := svc.UseMultiItem(context.Background(), char, 5000, 2, 0, 0)
		if err != nil {
			t.Errorf("UseMultiItem(%d) err = %v, want nil", tc.itemID, err)
			continue
		}
		if multiRes["consumed"] != 0 || multiRes["message"] != tc.wantHint || repo.items[5000].StackCount != 2 || len(pets.contracted) != 0 {
			t.Errorf("UseMultiItem(%d) got consumed=%v msg=%q stack=%d pets=%v", tc.itemID, multiRes["consumed"], multiRes["message"], repo.items[5000].StackCount, pets.contracted)
		}

		_, err = svc.UseItemOnTarget(context.Background(), char.ID, 5000)
		if !errors.Is(err, pkgerrors.ErrCannotUseItem) {
			t.Errorf("UseItemOnTarget(%d) err = %v, want ErrCannotUseItem", tc.itemID, err)
		}
		if repo.items[5000] == nil || repo.items[5000].StackCount != 2 {
			t.Errorf("UseItemOnTarget(%d) consumed item: %v", tc.itemID, repo.items[5000])
		}
	}
}

func TestFix88B_Item1169GrantsPet367AndConsumesOneKey(t *testing.T) {
	mgr := gamedata.NewManager(nil, zap.NewNop())
	loadFix88JSON(t, mgr, models.TableItemTemplate, models.ItemTemplateTemplate{ID: 1169, Name: "Chìa Khoá Kim Ngưu", Type: 509, UseType: 1, StackMax: 99})
	loadFix88JSON(t, mgr, models.TableItemAward, models.ItemAwardTemplate{ID: 160577, ItemID: 1169, AwardID: 367, Type: 12, Count: 1, Rate: 100, Quality: 15, Payload: map[string]interface{}{"guaranteed": true}})
	loadFix88JSON(t, mgr, models.TableCreature, models.CreatureTemplate{ID: 367, Name: "Tân Niên Kim Ngưu", UseLv: 10})

	repo := newItemServiceTestRepo()
	pets := &fix88RecordingPets{}
	svc := NewService(repo, zap.NewNop())
	svc.SetGameDataManager(mgr)
	svc.SetPetService(pets)
	char := &character.Character{ID: 7, Level: 50, BagSlots: 60}
	repo.items[5001] = &domainitem.Item{ID: 5001, CharacterID: char.ID, TemplateID: 1169, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 1, StackCount: 2}

	if _, _, err := svc.UseItem(context.Background(), char, 5001, &UseContext{}); err != nil {
		t.Fatalf("UseItem(1169): %v", err)
	}
	if !reflect.DeepEqual(pets.contracted, []int{367}) {
		t.Fatalf("contracted pets = %v, want [367]", pets.contracted)
	}
	if repo.items[5001] == nil || repo.items[5001].StackCount != 1 {
		t.Fatalf("key stack = %v, want 1", repo.items[5001])
	}
}

func TestFix88B_PlatinumEgg6983GrantsSevenItemsAndChecksBagCapacity(t *testing.T) {
	rows := giftseed.Rows(t, giftseed.WrongPetGifts, 6983)
	mgr := gamedata.NewManager(nil, zap.NewNop())
	loadFix88JSON(t, mgr, models.TableItemTemplate, models.ItemTemplateTemplate{ID: 6983, Name: "Trứng Bạch Kim", Type: 550, UseType: 1, StackMax: 99})
	for _, id := range []int64{2335, 4162, 3836, 4595, 6769, 653} {
		loadFix88JSON(t, mgr, models.TableItemTemplate, models.ItemTemplateTemplate{ID: id, Name: "Item", Type: 550, UseType: 1, StackMax: 99999})
	}
	loadFix88JSON(t, mgr, models.TableItemTemplate, models.ItemTemplateTemplate{ID: 6883, Name: "Huy Chương", Type: 550, UseType: 1, StackMax: 1})
	for _, r := range rows {
		loadFix88JSON(t, mgr, models.TableItemAward, r)
	}

	repo := newItemServiceTestRepo()
	pets := &fix88RecordingPets{}
	svc := NewService(repo, zap.NewNop())
	svc.SetGameDataManager(mgr)
	svc.SetPetService(pets)
	char := &character.Character{ID: 7, Level: 50, BagSlots: 30}
	repo.items[5002] = &domainitem.Item{ID: 5002, CharacterID: char.ID, TemplateID: 6983, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 1, StackCount: 1}

	if _, _, err := svc.UseItem(context.Background(), char, 5002, &UseContext{}); err != nil {
		t.Fatalf("UseItem(6983): %v", err)
	}
	if repo.items[5002] != nil || len(pets.contracted) != 0 {
		t.Fatalf("egg left=%v pets=%v, want consumed and no pets", repo.items[5002], pets.contracted)
	}
	got := make(map[int]int)
	for _, it := range repo.items {
		got[it.TemplateID] += it.StackCount
	}
	want := map[int]int{2335: 26, 4162: 1, 3836: 1, 4595: 2, 6769: 16, 653: 4, 6883: 1}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("6983 granted %v, want %v", got, want)
	}

	fullRepo := newItemServiceTestRepo()
	fullPets := &fix88RecordingPets{}
	fullSvc := NewService(fullRepo, zap.NewNop())
	fullSvc.SetGameDataManager(mgr)
	fullSvc.SetPetService(fullPets)
	fullChar := &character.Character{ID: 8, Level: 50, BagSlots: 30}
	fullRepo.items[6000] = &domainitem.Item{ID: 6000, CharacterID: fullChar.ID, TemplateID: 6983, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1}
	for slot := 1; slot <= domainitem.DefaultBagSlots-7; slot++ {
		id := int64(6000 + slot)
		fullRepo.items[id] = &domainitem.Item{ID: id, CharacterID: fullChar.ID, TemplateID: 90000 + slot, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: slot, StackCount: 1}
	}
	wantCount := domainitem.DefaultBagSlots - 6
	if _, _, err := fullSvc.UseItem(context.Background(), fullChar, 6000, &UseContext{}); !errors.Is(err, pkgerrors.ErrInventoryFull) {
		t.Fatalf("expected ErrInventoryFull with only 6 free slots, got %v", err)
	}
	if fullRepo.items[6000] == nil || fullRepo.items[6000].StackCount != 1 || len(fullRepo.items) != wantCount || len(fullPets.contracted) != 0 {
		t.Fatalf("egg or bag mutated on full-bag failure: count=%d want=%d pets=%v", len(fullRepo.items), wantCount, fullPets.contracted)
	}
}
