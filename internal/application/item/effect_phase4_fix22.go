// Phase 4 special item effect handlers for types 515 (fishing), 517 (bag expand), and 525 (chaos crystal).
package item

import (
	"context"
	"fmt"
	"math/rand"

	"mcgame-server/internal/domain/character"
	domainfishing "mcgame-server/internal/domain/fishing"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
)

type phase4FishingHandler struct {
	itemService *Service
}

func (h *phase4FishingHandler) CanHandle(tpl *models.ItemTemplateTemplate) bool {
	return tpl != nil && int(tpl.Type) == 515
}

func (h *phase4FishingHandler) Apply(ctx context.Context, _ *UseContext, char *character.Character, it *domainitem.Item, tpl *models.ItemTemplateTemplate) (*ItemEffectResult, error) {
	if tpl != nil && domainfishing.IsContestItem(int(tpl.ID), false) {
		return h.itemService.useContestBait(ctx, char, it, tpl)
	}
	if char == nil {
		return nil, fmt.Errorf("invalid fishing item")
	}
	silverGain := int64(500 + rand.Intn(1500))
	expGain := int64(200 + rand.Intn(800))
	_, _ = char.AddBasicCurrency(character.BasicCurrencyMoneyBind, silverGain)
	char.Experience += expGain

	return &ItemEffectResult{
		ConsumeItem: true,
		SystemSay:   fmt.Sprintf("Câu cá thu được %d bạc khóa và %d kinh nghiệm.", silverGain, expGain),
		GrantedCurrencies: []GrantedCurrencyResult{
			{ClientKey: "moneyBind", Delta: silverGain, Total: float64(char.MoneyBind), Label: "Bạc khóa"},
			{ClientKey: "exp", Delta: expGain, Total: float64(char.Experience), Label: "Kinh nghiệm"},
		},
	}, nil
}

type phase4BagExpanderHandler struct {
	itemService *Service
}

func (h *phase4BagExpanderHandler) CanHandle(tpl *models.ItemTemplateTemplate) bool {
	return tpl != nil && int(tpl.Type) == 517
}

func (h *phase4BagExpanderHandler) Apply(_ context.Context, _ *UseContext, char *character.Character, _ *domainitem.Item, _ *models.ItemTemplateTemplate) (*ItemEffectResult, error) {
	if char == nil {
		return nil, fmt.Errorf("invalid bag expander item")
	}
	if char.BagSlotNum >= 100 {
		return nil, fmt.Errorf("túi đồ đã đạt giới hạn tối đa (100 ô)")
	}
	nextSlots := char.BagSlotNum + 6
	if nextSlots > 100 {
		nextSlots = 100
	}
	char.BagSlotNum = nextSlots

	return &ItemEffectResult{
		ConsumeItem:          true,
		RefreshCharacterView: true,
		SystemSay:            fmt.Sprintf("Đã mở rộng túi đồ lên %d ô.", nextSlots),
	}, nil
}

type phase4ChaosCrystalHandler struct {
	itemService *Service
}

func (h *phase4ChaosCrystalHandler) CanHandle(tpl *models.ItemTemplateTemplate) bool {
	return tpl != nil && int(tpl.Type) == 525
}

func (h *phase4ChaosCrystalHandler) Apply(_ context.Context, _ *UseContext, char *character.Character, _ *domainitem.Item, _ *models.ItemTemplateTemplate) (*ItemEffectResult, error) {
	if char == nil {
		return nil, fmt.Errorf("invalid crystal item")
	}
	const crystalGain = 100
	if err := char.AddCurrency(character.CurrencyMysteryCrystal, crystalGain); err != nil {
		return nil, err
	}
	return &ItemEffectResult{
		ConsumeItem: true,
		SystemSay:   fmt.Sprintf("Đã nhận %d Mảnh Mật Bảo.", crystalGain),
		GrantedCurrencies: []GrantedCurrencyResult{
			{ClientKey: "mysteryCrystal", Delta: crystalGain, Total: float64(char.MysteryCrystal), Label: "Mảnh Mật Bảo"},
		},
	}, nil
}
