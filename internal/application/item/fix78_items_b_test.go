// FIX_78 Part B tests (#4-#8, #11a): B4 2480 level-scaled spirituality + 10% single pool item,
// B6 5919 refusal hint without consuming item, B3 5903 group_weight distribution, B7 unchanged items & daily use limit.
package item

import (
	"context"
	"encoding/json"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

func TestFIX78B4_2480ScaledSpiritAndPoolChance(t *testing.T) {
	awards := []*models.ItemAwardTemplate{
		{ID: 356136, ItemID: 2480, AwardID: 241, Type: 35, Count: 500, Rate: 10000, Payload: map[string]interface{}{
			"guaranteed": true, "per_level_min": float64(500), "per_level_max": float64(1500),
		}},
	}
	for i := 0; i < 28; i++ {
		awards = append(awards, &models.ItemAwardTemplate{
			ID: int64(109167 + i), ItemID: 2480, AwardID: float64(7 + i), Type: 29, Count: 6, Rate: 10000,
			Payload: map[string]interface{}{"pool_chance": float64(1000)},
		})
	}
	tpl := models.ItemTemplateTemplate{ID: 2480, Name: "Kết Tinh Thần Tu Cao Cấp", Type: 550, UseType: 1, StackMax: 99}
	itemsData := []string{`{"id":2480,"name":"Kết Tinh","type":550,"use_type":1,"stack_max":99}`}
	for i := 0; i < 28; i++ {
		itemsData = append(itemsData, `{"id":`+itoa(7+i)+`,"name":"NL","kind":6,"stack_max":99}`)
	}
	rawRows := make([]string, 0, len(awards))
	for _, a := range awards {
		rawRows = append(rawRows, mustJSON(a))
	}
	gd := memrepo.GameData(t, map[string][]string{
		"TBL_ITEM_TEMPLATE": itemsData,
		"TBL_ITEM_AWARD":    rawRows,
	})

	for _, lv := range []int{1, 100, 160} {
		box := &domainitem.Item{ID: 1, CharacterID: 1, TemplateID: 2480, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 10}
		ch := &domainchar.Character{ID: 1, Level: lv, BagSlotNum: 1, Spirituality: "0"}
		chars := memrepo.NewCharacters(ch)
		itemRepo := memrepo.NewItems(box)
		svc := NewService(itemRepo, zap.NewNop())
		svc.SetGameDataManager(gd)
		svc.SetCharacterRepository(chars)

		_, res, err := svc.UseItem(context.Background(), ch, box.ID, &UseContext{})
		if err != nil {
			t.Fatalf("lv=%d UseItem(2480) failed: %v", lv, err)
		}
		grants, _ := res["granted_currencies"].([]GrantedCurrencyResult)
		if len(grants) != 1 || grants[0].ClientKey != "spirituality" {
			t.Fatalf("lv=%d expected 1 spirituality grant, got %#v", lv, grants)
		}
		minV, maxV := int64(lv*500), int64(lv*1500)
		if grants[0].Delta < minV || grants[0].Delta > maxV {
			t.Fatalf("lv=%d delta=%d out of [%d,%d]", lv, grants[0].Delta, minV, maxV)
		}
	}

	hits := 0
	const trials = 20000
	box := &domainitem.Item{ID: 1, CharacterID: 1, TemplateID: 2480, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: trials}
	ch := &domainchar.Character{ID: 1, Level: 100, BagSlotNum: 10, Spirituality: "0"}
	svc := NewService(memrepo.NewItems(box), zap.NewNop())
	svc.SetGameDataManager(gd)
	svc.SetCharacterRepository(memrepo.NewCharacters(ch))
	h := &awardEffectHandler{gameData: gd, itemService: svc}
	for i := 0; i < trials; i++ {
		picked := h.resolveAwards(2480, 1, awards)
		poolCount := 0
		for _, p := range picked {
			if p.AwardType != 35 {
				poolCount++
			}
		}
		if poolCount > 1 {
			t.Fatalf("2480 dropped %d pool items (max 1)", poolCount)
		}
		hits += poolCount
	}
	rate := float64(hits) * 100 / float64(trials)
	if rate < 9.0 || rate > 11.0 {
		t.Fatalf("2480 pool drop rate = %.2f%%, want in [9%%, 11%%]", rate)
	}

	fullAwards := make([]*models.ItemAwardTemplate, 0, len(awards))
	for _, a := range awards {
		cp := *a
		if a.Type != 35 {
			cp.Payload = map[string]interface{}{"pool_chance": float64(10000)}
		}
		fullAwards = append(fullAwards, &cp)
	}
	fullRaw := make([]string, 0, len(fullAwards))
	for _, a := range fullAwards {
		fullRaw = append(fullRaw, mustJSON(a))
	}
	fullGD := memrepo.GameData(t, map[string][]string{
		"TBL_ITEM_TEMPLATE": itemsData,
		"TBL_ITEM_AWARD":    fullRaw,
	})
	fullItems := []*domainitem.Item{
		{ID: 1, CharacterID: 1, TemplateID: 2480, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1},
	}
	for slot := 1; slot < 30; slot++ {
		fullItems = append(fullItems, &domainitem.Item{ID: int64(100 + slot), CharacterID: 1, TemplateID: 9999, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: slot, StackCount: 1})
	}
	chFull := &domainchar.Character{ID: 1, Level: 100, BagSlotNum: 1, Spirituality: "0"}
	fullRepo := memrepo.NewItems(fullItems...)
	svcFull := NewService(fullRepo, zap.NewNop())
	svcFull.SetGameDataManager(fullGD)
	svcFull.SetCharacterRepository(memrepo.NewCharacters(chFull))
	if _, _, err := svcFull.UseItem(context.Background(), chFull, 1, &UseContext{}); err == nil {
		t.Fatal("2480 hitting bonus item with full bag must return error")
	}
	if chFull.Spirituality != "0" {
		t.Fatalf("2480 full bag must not grant spirituality, got %q", chFull.Spirituality)
	}
	if left, _ := fullRepo.FindByID(context.Background(), 1); left == nil || left.StackCount != 1 {
		t.Fatalf("2480 full bag must not consume item: %#v", left)
	}
	_ = tpl
}

func TestFIX78B6_5919UsageHintNoConsume(t *testing.T) {
	gd := memrepo.GameData(t, map[string][]string{
		"TBL_ITEM_TEMPLATE": {`{"id":5919,"name":"Huy Chương Kỳ Tài Dị Năng","type":550,"use_type":1,"stack_max":10}`},
	})
	it := &domainitem.Item{ID: 1, CharacterID: 1, TemplateID: 5919, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 3}
	ch := &domainchar.Character{ID: 1, Level: 100, BagSlotNum: 1}
	repo := memrepo.NewItems(it)
	svc := NewService(repo, zap.NewNop())
	svc.SetGameDataManager(gd)
	svc.SetCharacterRepository(memrepo.NewCharacters(ch))

	_, res, err := svc.UseItem(context.Background(), ch, it.ID, &UseContext{})
	if err != nil {
		t.Fatalf("UseItem(5919) unexpected error: %v", err)
	}
	wantMsg := "Danh hiệu Kỳ Tài Dị Năng chưa mở, vật phẩm được giữ nguyên trong túi."
	if res["message"] != wantMsg {
		t.Fatalf("UseItem(5919) message=%#v, want %q", res["message"], wantMsg)
	}
	if consumed, ok := res["consumed"].(bool); !ok || consumed {
		t.Fatalf("UseItem(5919) result[consumed]=%#v, want false", res["consumed"])
	}
	if left, _ := repo.FindByID(context.Background(), 1); left == nil || left.StackCount != 3 {
		t.Fatalf("5919 must remain intact (3), got %#v", left)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [16]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

func mustJSON(v interface{}) string {
	b, _ := json.Marshal(v)
	return string(b)
}
