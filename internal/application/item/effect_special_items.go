package item

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
)

var courageAmountPattern = regexp.MustCompile(`(\d+)\s*(?:dũng khí thạch|điểm dũng khí)`)

func (h *questItemEffectHandler) tryApplySpecialItem(
	ctx context.Context,
	char *character.Character,
	tpl *models.ItemTemplateTemplate,
) (*ItemEffectResult, bool, error) {
	if tpl == nil {
		return nil, false, nil
	}
	if res, handled, err := h.tryUseContestCatch(ctx, char, tpl); handled || err != nil {
		return res, handled, err
	}
	if res, handled := tryHandleFestivalFragment(tpl); handled {
		return res, true, nil
	}
	if res, handled := tryHandleClassPromotionCertItem(tpl); handled {
		return res, true, nil
	}
	if res, handled := tryHandleSpouseTeleportItem(tpl); handled {
		return res, true, nil
	}
	if res, handled, err := h.tryHandleMonsterHeartItem(ctx, char, tpl); handled || err != nil {
		return res, handled, err
	}
	if res, handled, err := tryHandleCourageShardItem(char, tpl); handled || err != nil {
		return res, handled, err
	}
	if res, handled, err := h.tryHandleTitleMedalItem(ctx, char, tpl); handled || err != nil {
		return res, handled, err
	}
	if res, handled, err := h.tryHandleTimedFashionItem(ctx, char, tpl); handled || err != nil {
		return res, handled, err
	}
	return nil, false, nil
}

func tryHandleFestivalFragment(tpl *models.ItemTemplateTemplate) (*ItemEffectResult, bool) {
	ln := strings.ToLower(tpl.Name)
	ld := strings.ToLower(tpl.Description)
	if !strings.Contains(ln, "mảnh vỡ") {
		return nil, false
	}
	if !strings.Contains(ln, "festival") && !strings.Contains(ld, "đổi lấy danh hiệu") && !strings.Contains(ld, "mảnh vỡ đổi") {
		return nil, false
	}
	msg := "Hãy mang đủ mảnh vỡ đến gặp Phúc Lợi Viên tại Đông Huyền Thành để đổi danh hiệu."
	res := NewEffectResult()
	res.ConsumeItem = false
	res.SystemSay = msg
	res.Message = msg
	return res, true
}

func tryHandleClassPromotionCertItem(tpl *models.ItemTemplateTemplate) (*ItemEffectResult, bool) {
	ln := strings.ToLower(tpl.Name)
	ld := strings.ToLower(tpl.Description)
	if !strings.Contains(ln, "chứng nhận") {
		return nil, false
	}
	if !strings.Contains(ld, "chứng nhận thăng cấp") &&
		!strings.Contains(ld, "chứng nhận phổ cập") &&
		!strings.Contains(ld, "tư cách thăng") &&
		!strings.Contains(ld, "giấy chứng nhận") {
		return nil, false
	}
	msg := "Đây là vật phẩm chứng nhận thăng cấp nghề, hãy mang theo trong túi đồ và đến gặp NPC chuyển chức để thăng cấp."
	res := NewEffectResult()
	res.ConsumeItem = false
	res.SystemSay = msg
	res.Message = msg
	return res, true
}

func tryHandleSpouseTeleportItem(tpl *models.ItemTemplateTemplate) (*ItemEffectResult, bool) {
	ln := strings.ToLower(tpl.Name)
	if !strings.Contains(ln, "hình ảnh bất ly") {
		return nil, false
	}
	msg := "Bạn chưa kết hôn hoặc bạn đời hiện không trực tuyến, không thể dịch chuyển bằng Hình Ảnh Bất Ly."
	res := NewEffectResult()
	res.ConsumeItem = false
	res.SystemSay = msg
	res.Message = msg
	return res, true
}

func (h *questItemEffectHandler) tryHandleMonsterHeartItem(
	ctx context.Context,
	char *character.Character,
	tpl *models.ItemTemplateTemplate,
) (*ItemEffectResult, bool, error) {
	ln := strings.ToLower(tpl.Name)
	ld := strings.ToLower(tpl.Description)
	if !strings.HasPrefix(ln, "ma tâm (") && !strings.Contains(ld, "túi ma tâm") {
		return nil, false, nil
	}
	if h.gameData == nil || h.service == nil || h.service.monsterHeartGranter == nil || char == nil {
		return nil, false, nil
	}
	baseName := extractParenHeartName(tpl.Name)
	wantColor := parseMonsterHeartColor(tpl)
	hearts := h.gameData.GetAllCreatureHearts()
	matched := findBestCreatureHeart(hearts, baseName, wantColor)
	if matched == nil {
		return nil, false, nil
	}
	wire, err := h.service.monsterHeartGranter.AddHeartToBag(ctx, char.ID, int(matched.Type), int(matched.ID), 1)
	if err != nil {
		return nil, true, err
	}
	res := NewEffectResult()
	res.ConsumeItem = true
	res.MonsterHeartWire = wire
	res.Message = fmt.Sprintf("Nhận được Ma Tâm %s (xem tại Túi Ma Tâm).", matched.Name)
	return res, true, nil
}

func extractParenHeartName(name string) string {
	start := strings.Index(name, "(")
	end := strings.Index(name, ")")
	if start >= 0 && end > start+1 {
		return strings.TrimSpace(name[start+1 : end])
	}
	return strings.TrimSpace(strings.TrimPrefix(name, "Ma Tâm"))
}

func parseMonsterHeartColor(tpl *models.ItemTemplateTemplate) int {
	combined := tpl.Name + " " + tpl.Description
	switch {
	case strings.Contains(combined, "[Đỏ]") || strings.Contains(strings.ToLower(combined), "đỏ"):
		return 5
	case strings.Contains(combined, "[Cam]") || strings.Contains(strings.ToLower(combined), "cam"):
		return 4
	case strings.Contains(combined, "[Tím]") || strings.Contains(strings.ToLower(combined), "tím"):
		return 3
	case strings.Contains(combined, "[Lam]") || strings.Contains(strings.ToLower(combined), "lam"):
		return 2
	case strings.Contains(combined, "[Lục]") || strings.Contains(strings.ToLower(combined), "lục"):
		return 1
	}
	if int(tpl.Color) > 0 {
		return int(tpl.Color)
	}
	return 3
}

func findBestCreatureHeart(hearts []*models.CreaturehHeartTemplate, baseName string, wantColor int) *models.CreaturehHeartTemplate {
	normBase := strings.TrimSpace(normalizePetSummonText(baseName))
	if normBase == "" {
		return nil
	}
	var fallback *models.CreaturehHeartTemplate
	for _, h := range hearts {
		if h == nil {
			continue
		}
		hn := normalizePetSummonText(h.Name)
		if !strings.Contains(hn, normBase) {
			continue
		}
		if int(h.Color) == wantColor {
			return h
		}
		if fallback == nil {
			fallback = h
		}
	}
	return fallback
}

func tryHandleCourageShardItem(char *character.Character, tpl *models.ItemTemplateTemplate) (*ItemEffectResult, bool, error) {
	if char == nil {
		return nil, false, nil
	}
	ln := strings.ToLower(tpl.Name)
	ld := strings.ToLower(tpl.Description)
	if tpl.ID != 5353 && !strings.Contains(ld, "dũng khí thạch") && !strings.Contains(ln, "dũng khí") {
		return nil, false, nil
	}
	if strings.Contains(ln, "chìa khóa") || strings.Contains(ln, "hộ thân phù") {
		return nil, false, nil
	}
	amount := 50
	if m := courageAmountPattern.FindStringSubmatch(ld); len(m) >= 2 {
		if parsed, err := strconv.Atoi(m[1]); err == nil && parsed > 0 {
			amount = parsed
		}
	}
	if err := char.AddCurrency(character.CurrencyWarSprite, amount); err != nil {
		return nil, true, err
	}
	desc, _ := character.GameCurrencyDescriptor(character.CurrencyWarSprite)
	newTotal, _ := char.GetGameCurrencyTotal(character.CurrencyWarSprite)
	res := NewEffectResult()
	res.ConsumeItem = true
	res.RefreshCharacterView = true
	res.GrantedCurrencies = append(res.GrantedCurrencies, GrantedCurrencyResult{
		ClientKey: desc.ClientKey,
		Delta:     int64(amount),
		Total:     float64(newTotal),
		Label:     desc.Label,
	})
	res.Message = fmt.Sprintf("Nhận được %d %s.", amount, desc.Label)
	return res, true, nil
}

func (h *questItemEffectHandler) tryHandleTitleMedalItem(
	ctx context.Context,
	char *character.Character,
	tpl *models.ItemTemplateTemplate,
) (*ItemEffectResult, bool, error) {
	if h.gameData == nil || h.service == nil || h.service.titleService == nil || char == nil {
		return nil, false, nil
	}
	ln := strings.ToLower(tpl.Name)
	ld := strings.ToLower(tpl.Description)
	li := strings.ToLower(tpl.Info)
	isMedalLike := strings.Contains(ln, "huy chương") ||
		strings.Contains(ln, "danh hiệu") ||
		strings.Contains(ln, "cúp thủy tinh") ||
		strings.Contains(ln, "nhẫn kết hôn")
	if !isMedalLike || strings.Contains(ln, "mảnh vỡ") {
		return nil, false, nil
	}
	if !strings.Contains(ld, "danh hiệu") && !strings.Contains(li, "danh hiệu") &&
		!strings.Contains(ln, "danh hiệu") && !strings.Contains(ln, "huy chương") &&
		!strings.Contains(ln, "cúp thủy tinh") && !strings.Contains(ln, "nhẫn kết hôn") {
		return nil, false, nil
	}
	matchedTitle := findMatchingTitleTemplate(h.gameData, tpl)
	if matchedTitle == nil {
		return nil, false, nil
	}
	grant, err := h.service.titleService.GrantTitle(ctx, char.ID, int(matchedTitle.ID))
	if err != nil {
		return nil, true, err
	}
	res := NewEffectResult()
	res.ConsumeItem = true
	res.GrantedTitles = append(res.GrantedTitles, GrantedTitleResult{
		TitleID:       grant.TitleID,
		Titles:        grant.Titles,
		SpecialTitles: grant.SpecialTitles,
		IsSpecial:     grant.IsSpecial,
		Added:         grant.Added,
	})
	res.Message = fmt.Sprintf("Nhận được danh hiệu %s!", matchedTitle.N)
	return res, true, nil
}

func findMatchingTitleTemplate(mgr *gamedata.Manager, tpl *models.ItemTemplateTemplate) *models.TitleTemplate {
	if mgr == nil || tpl == nil {
		return nil
	}
	combined := normalizePetSummonText(tpl.Name + " " + tpl.Info + " " + tpl.Description)
	var best *models.TitleTemplate
	bestLen := 0
	for _, t := range mgr.GetAllTitles() {
		if t == nil || strings.TrimSpace(t.N) == "" {
			continue
		}
		tn := strings.TrimSpace(normalizePetSummonText(t.N))
		if len([]rune(tn)) < 4 {
			continue
		}
		if strings.Contains(combined, " "+tn+" ") && len([]rune(tn)) > bestLen {
			best = t
			bestLen = len([]rune(tn))
		}
	}
	return best
}

func (h *questItemEffectHandler) tryHandleTimedFashionItem(
	ctx context.Context,
	char *character.Character,
	tpl *models.ItemTemplateTemplate,
) (*ItemEffectResult, bool, error) {
	if h.gameData == nil || h.service == nil || char == nil {
		return nil, false, nil
	}
	ln := strings.ToLower(tpl.Name)
	if !strings.HasPrefix(ln, "thời trang ") {
		return nil, false, nil
	}
	normItem := strings.TrimSpace(normalizePetSummonText(tpl.Name))
	var exact *models.EquiptTemplateTemplate
	for _, eq := range h.gameData.GetAllEquipment() {
		if eq == nil || int(eq.Type) != 1100 {
			continue
		}
		if strings.TrimSpace(normalizePetSummonText(eq.Name)) == normItem {
			exact = eq
			break
		}
	}
	if exact == nil {
		return nil, false, nil
	}
	granted, err := h.service.AddItem(ctx, char.ID, int(exact.ID), domainitem.ItemTypeEquipment, 1)
	if err != nil {
		return nil, true, err
	}
	res := NewEffectResult()
	res.ConsumeItem = true
	res.GrantedItems = append(res.GrantedItems, &GrantedItemResult{
		TemplateID: int(exact.ID),
		Count:      1,
		Item:       granted,
	})
	res.Message = fmt.Sprintf("Nhận được %s.", exact.Name)
	return res, true, nil
}
