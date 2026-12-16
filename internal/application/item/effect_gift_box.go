// Gift box effect handler for choose-one pet and item selection boxes.
package item

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"
)

var descriptionQualityPattern = regexp.MustCompile(`phẩm chất\s+(?:[a-zA-ZÀ-ỹ]+\s+)?(\d+(?:[.,]\d+)?)`)

var preferredPetGiftBoxCIDs = []int{903, 776, 876, 735, 488, 721, 953, 902, 921, 1177, 1151, 1088}

func parseDescriptionQuality(description string) int {
	m := descriptionQualityPattern.FindStringSubmatch(description)
	if len(m) < 2 {
		return 0
	}
	s := strings.ReplaceAll(m[1], ",", ".")
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || f <= 0 {
		return 0
	}
	q := int(f*10 + 0.5)
	if q <= 0 || q > 250 {
		return 0
	}
	return q
}

func parsePetTierQuality(normalizedText string, descQuality int) int {
	if descQuality > 0 {
		return descQuality
	}
	if strings.Contains(normalizedText, " pet cam ") {
		return 25
	}
	if strings.Contains(normalizedText, " pet tim ") {
		return 19
	}
	if strings.Contains(normalizedText, " pet lam ") || strings.Contains(normalizedText, " pet xanh duong ") {
		return 15
	}
	if strings.Contains(normalizedText, " pet luc ") || strings.Contains(normalizedText, " pet xanh ") {
		return 12
	}
	return 15
}

type giftBoxEffectHandler struct {
	gameData *gamedata.Manager
}

func (h *giftBoxEffectHandler) CanHandle(tpl *models.ItemTemplateTemplate) bool {
	if tpl == nil || int(tpl.UseType) != 1 {
		return false
	}
	if int(tpl.Type) != 508 && int(tpl.Type) != 509 && int(tpl.Type) != 550 {
		return false
	}
	if int(tpl.ID) == superPetGiftBoxTemplateID {
		return true
	}
	nameNorm := normalizePetSummonText(tpl.Name)
	descNorm := normalizePetSummonText(tpl.Description)
	if strings.Contains(descNorm, " ngau nhien ") ||
		strings.Contains(descNorm, " xac suat ") ||
		strings.Contains(descNorm, " co hoi ") {
		return false
	}
	nameHasChoose := (strings.Contains(nameNorm, " tu chon ") || strings.Contains(nameNorm, " chon ")) &&
		!strings.Contains(nameNorm, " chon loc ")
	if strings.Contains(tpl.Description, "*") && !nameHasChoose {
		if strings.Contains(descNorm, " mo nhan ") ||
			strings.Contains(descNorm, " mo tui nhan ") ||
			strings.Contains(descNorm, " mo co the nhan ") {
			return false
		}
	}
	if nameHasChoose {
		return true
	}
	return strings.Contains(descNorm, " chon nhan ") ||
		strings.Contains(descNorm, " tu chon ") ||
		strings.Contains(descNorm, " 1 trong ") ||
		strings.Contains(descNorm, " mo chon ") ||
		strings.Contains(descNorm, " chon 1 ") ||
		strings.Contains(descNorm, " co the chon ")
}

func (h *giftBoxEffectHandler) Apply(ctx context.Context, uctx *UseContext, char *character.Character, it *domainitem.Item, tpl *models.ItemTemplateTemplate) (*ItemEffectResult, error) {
	result := NewEffectResult()
	result.ConsumeItem = false

	if h.gameData == nil {
		return nil, fmt.Errorf("gamedata manager not available")
	}

	tierQuality := parseGiftBoxQuality(tpl)
	if int(tpl.ID) == superPetGiftBoxTemplateID {
		choices := buildSuperPetChoices(h.gameData, tierQuality)
		if len(choices) == 0 {
			return nil, pkgerrors.ErrCannotUseItem
		}
		result.GiftBox = &GiftBoxData{
			Choices: choices,
			GetNum:  1,
		}
		return result, nil
	}

	combinedText := normalizePetSummonText(tpl.Name + " " + tpl.Description)
	text := normalizePetSummonText(tpl.Description)
	choices := make([]*GiftBoxChoice, 0)

	if !isNonPetBoxTemplate(tpl) && !isExplicitItemChoiceBox(tpl) {
		cat := buildCreatureCatalog(h.gameData)
		seenCreature := make(map[int]bool)
		for _, cid := range resolveDirectTemplateCreatureIDs(tpl, cat) {
			if seenCreature[cid] {
				continue
			}
			seenCreature[cid] = true
			quality := tierQuality
			if quality <= 0 {
				if c := cat.byID[cid]; c != nil {
					quality = int(c.GrowBase * 10)
				}
			}
			choices = append(choices, &GiftBoxChoice{
				TableType: 12,
				ID:        cid,
				StackNum:  1,
				Quality:   quality,
			})
		}
		if len(choices) == 0 {
			for _, cand := range matchCreaturesInText(text, cat) {
				if seenCreature[cand.TemplateID] {
					continue
				}
				seenCreature[cand.TemplateID] = true
				quality := tierQuality
				if quality <= 0 {
					if c := cat.byID[cand.TemplateID]; c != nil {
						quality = int(c.GrowBase * 10)
					}
				}
				choices = append(choices, &GiftBoxChoice{
					TableType: 12,
					ID:        cand.TemplateID,
					StackNum:  1,
					Quality:   quality,
				})
			}
		}
	}

	if len(choices) == 0 {
		seenItem := make(map[int]bool)
		for _, itemTpl := range h.gameData.GetAllItems() {
			if itemTpl == nil || itemTpl.ID <= 0 || itemTpl.ID == tpl.ID {
				continue
			}
			normalizedItem := strings.TrimSpace(normalizePetSummonText(itemTpl.Name))
			if len(normalizedItem) < 6 {
				continue
			}
			if strings.Contains(text, " "+normalizedItem+" ") && !seenItem[int(itemTpl.ID)] {
				seenItem[int(itemTpl.ID)] = true
				choices = append(choices, &GiftBoxChoice{
					TableType: 29,
					ID:        int(itemTpl.ID),
					StackNum:  1,
					Quality:   int(itemTpl.Color),
				})
			}
		}
	}

	isPetBox := !isNonPetBoxTemplate(tpl) && (strings.Contains(combinedText, " pet ") || strings.Contains(combinedText, " than thu "))
	if len(choices) == 0 && isPetBox {
		choices = buildSuperPetChoices(h.gameData, tierQuality)
	}
	if len(choices) == 0 {
		choices = resolveCategoryGiftBoxChoices(h.gameData, tpl)
	}

	if len(choices) == 0 {
		return nil, pkgerrors.ErrCannotUseItem
	}

	result.GiftBox = &GiftBoxData{
		Choices: choices,
		GetNum:  1,
	}

	return result, nil
}

func resolveCategoryGiftBoxChoices(mgr *gamedata.Manager, tpl *models.ItemTemplateTemplate) []*GiftBoxChoice {
	if mgr == nil || tpl == nil {
		return nil
	}
	switch int(tpl.ID) {
	case 3239:
		return buildChoicesFromPlanST(mgr, "3-631", []int{3216, 3217, 3218, 3219, 3220, 3221, 3222, 3223, 3224, 3225, 3226})
	case 6831:
		return buildChoicesFromPlanST(mgr, "3-5417", []int{434, 435, 436, 437, 802, 804})
	}

	combined := normalizePetSummonText(tpl.Name + " " + tpl.Description)
	nameNorm := normalizePetSummonText(tpl.Name)
	allItems := mgr.GetAllItems()
	sort.Slice(allItems, func(i, j int) bool {
		return allItems[i].ID < allItems[j].ID
	})

	switch {
	case strings.Contains(combined, " yeu quyet ") || strings.Contains(combined, " sach ky nang pet "):
		return filterItemChoices(allItems, int(tpl.ID), 36, func(it *models.ItemTemplateTemplate, ln string) bool {
			if int(it.Type) != 506 {
				return false
			}
			if strings.Contains(combined, " sieu cap ") {
				return strings.Contains(ln, " sieu cap ")
			}
			if strings.Contains(combined, " cao cap ") {
				return strings.Contains(ln, " cao cap ")
			}
			if strings.Contains(combined, " so cap ") {
				return strings.Contains(ln, " so cap ")
			}
			return strings.Contains(ln, " yeu quyet ") || strings.Contains(ln, " cao cap ")
		})
	case strings.Contains(combined, " tay tuy dan "):
		return filterItemChoices(allItems, int(tpl.ID), 36, func(it *models.ItemTemplateTemplate, ln string) bool {
			return int(it.Type) != 550 && strings.Contains(ln, " tay tuy dan ")
		})
	case strings.Contains(combined, " da khang "):
		return filterItemChoices(allItems, int(tpl.ID), 36, func(it *models.ItemTemplateTemplate, ln string) bool {
			if int(it.Type) != 503 {
				return false
			}
			return strings.Contains(ln, " nguyet thach ") ||
				strings.Contains(ln, " hon thach ") ||
				strings.Contains(ln, " mong thach ") ||
				strings.Contains(ln, " tinh thach ") ||
				strings.Contains(ln, " dinh thach ")
		})
	case strings.Contains(combined, " bao thach thuong hang ") || strings.Contains(combined, " bao thach "):
		return filterItemChoices(allItems, int(tpl.ID), 36, func(it *models.ItemTemplateTemplate, ln string) bool {
			return int(it.Type) == 503 && strings.Contains(ln, " thuong hang ")
		})
	case strings.Contains(nameNorm, " bi dien "):
		theme := strings.TrimSpace(strings.ReplaceAll(nameNorm, " tui tu chon bi dien ", " "))
		if idx := strings.Index(theme, " ton phi"); idx > 0 {
			theme = strings.TrimSpace(theme[:idx])
		}
		choices := filterItemChoices(allItems, int(tpl.ID), 36, func(it *models.ItemTemplateTemplate, ln string) bool {
			if isContainerChoiceName(ln) || !strings.Contains(ln, " bi dien ") {
				return false
			}
			return theme == "" || strings.Contains(ln, " "+theme+" ")
		})
		if len(choices) > 0 {
			return choices
		}
		return filterItemChoices(allItems, int(tpl.ID), 36, func(it *models.ItemTemplateTemplate, ln string) bool {
			return !isContainerChoiceName(ln) && strings.Contains(ln, " bi dien ")
		})
	case strings.Contains(combined, " ma tam "):
		wantRed := strings.Contains(combined, " do ")
		return filterItemChoices(allItems, int(tpl.ID), 36, func(it *models.ItemTemplateTemplate, ln string) bool {
			if !strings.Contains(ln, " ma tam ") || isContainerChoiceName(ln) {
				return false
			}
			if wantRed {
				return strings.Contains(it.Name, "[Đỏ]")
			}
			return true
		})
	case strings.Contains(combined, " menh hon "):
		return filterItemChoices(allItems, int(tpl.ID), 36, func(it *models.ItemTemplateTemplate, ln string) bool {
			return strings.Contains(ln, " menh hon ") && !isContainerChoiceName(ln)
		})
	case strings.Contains(combined, " thu thach "):
		return filterItemChoices(allItems, int(tpl.ID), 36, func(it *models.ItemTemplateTemplate, ln string) bool {
			return strings.Contains(ln, " thu thach ") && !isContainerChoiceName(ln)
		})
	case strings.Contains(combined, " thien phu "):
		return filterItemChoices(allItems, int(tpl.ID), 36, func(it *models.ItemTemplateTemplate, ln string) bool {
			return (strings.Contains(ln, " thien phu thach ") || strings.Contains(ln, " da thien phu ")) && !isContainerChoiceName(ln)
		})
	case strings.Contains(combined, " phu van "):
		return filterItemChoices(allItems, int(tpl.ID), 36, func(it *models.ItemTemplateTemplate, ln string) bool {
			return strings.Contains(ln, " phu van ") && !isContainerChoiceName(ln)
		})
	case strings.Contains(combined, " hac dieu thach "):
		return filterItemChoices(allItems, int(tpl.ID), 36, func(it *models.ItemTemplateTemplate, ln string) bool {
			return strings.Contains(ln, " hac dieu ") && !isContainerChoiceName(ln)
		})
	case strings.Contains(combined, " tu linh thach "):
		return filterItemChoices(allItems, int(tpl.ID), 36, func(it *models.ItemTemplateTemplate, ln string) bool {
			return strings.Contains(ln, " tu linh thach ") && !isContainerChoiceName(ln)
		})
	case strings.Contains(combined, " long vu "):
		return filterItemChoices(allItems, int(tpl.ID), 36, func(it *models.ItemTemplateTemplate, ln string) bool {
			return strings.Contains(ln, " long vu ") && !isContainerChoiceName(ln)
		})
	case strings.Contains(combined, " canh ") || strings.Contains(combined, " phi hanh ") || strings.Contains(combined, " vat pham bay "):
		choices := filterItemChoices(allItems, int(tpl.ID), 36, func(it *models.ItemTemplateTemplate, ln string) bool {
			t := int(it.Type)
			return t == 1401 || t == 1402 || t == 1403 || t == 1404 || strings.Contains(ln, " canh ") && !isContainerChoiceName(ln)
		})
		if len(choices) > 0 {
			return choices
		}
		return buildEquipmentChoices(mgr, []int{1676, 1677, 1675, 1280, 1281, 1282, 1283, 1284, 1340, 1341, 1342, 1343, 1344})
	case strings.Contains(combined, " thoi trang ") || strings.Contains(combined, " hoang kim thanh y "):
		return filterItemChoices(allItems, int(tpl.ID), 36, func(it *models.ItemTemplateTemplate, ln string) bool {
			return strings.Contains(ln, " thoi trang ") && !isContainerChoiceName(ln)
		})
	case strings.Contains(combined, " cong thuc "):
		return filterItemChoices(allItems, int(tpl.ID), 36, func(it *models.ItemTemplateTemplate, ln string) bool {
			return int(it.Type) == 516
		})
	case strings.Contains(combined, " sach ky nang "):
		return filterItemChoices(allItems, int(tpl.ID), 36, func(it *models.ItemTemplateTemplate, ln string) bool {
			return int(it.Type) == 505 || int(it.Type) == 506
		})
	case strings.Contains(combined, " huy chuong ") || strings.Contains(combined, " danh hieu "):
		return filterItemChoices(allItems, int(tpl.ID), 36, func(it *models.ItemTemplateTemplate, ln string) bool {
			return strings.Contains(ln, " huy chuong ") && !isContainerChoiceName(ln)
		})
	case strings.Contains(combined, " than binh ") || strings.Contains(combined, " trang bi "):
		return buildEquipmentChoices(mgr, []int{76, 83, 95, 642, 677, 716, 1007, 1008, 1009, 1010})
	default:
		return buildChoicesFromPlanST(mgr, "3-35", []int{55, 56, 57, 58, 59, 369, 721, 790, 1330})
	}
}

func isContainerChoiceName(normalizedName string) bool {
	for _, kw := range []string{" tui ", " ruong ", " bao ruong ", " goi ", " hop ", " le bao ", " bo qua "} {
		if strings.Contains(normalizedName, kw) {
			return true
		}
	}
	return false
}

func filterItemChoices(allItems []*models.ItemTemplateTemplate, selfID, limit int, pred func(*models.ItemTemplateTemplate, string) bool) []*GiftBoxChoice {
	choices := make([]*GiftBoxChoice, 0, limit)
	for _, it := range allItems {
		if it == nil || int(it.ID) <= 0 || int(it.ID) == selfID || strings.TrimSpace(it.Name) == "" {
			continue
		}
		ln := normalizePetSummonText(it.Name)
		if !pred(it, ln) {
			continue
		}
		choices = append(choices, &GiftBoxChoice{
			TableType: 29,
			ID:        int(it.ID),
			StackNum:  1,
			Quality:   int(it.Color),
		})
		if limit > 0 && len(choices) >= limit {
			break
		}
	}
	return choices
}

func buildChoicesFromPlanST(mgr *gamedata.Manager, st string, fallbackItemIDs []int) []*GiftBoxChoice {
	seen := make(map[int]bool)
	var choices []*GiftBoxChoice
	for _, p := range mgr.PlansByType(3) {
		if p == nil || p.St != st || int(p.Ti) != 29 || int(p.Ii) <= 0 || seen[int(p.Ii)] {
			continue
		}
		if mgr.GetItem(int(p.Ii)) == nil {
			continue
		}
		seen[int(p.Ii)] = true
		qty := int(p.N)
		if qty <= 0 {
			qty = 1
		}
		choices = append(choices, &GiftBoxChoice{
			TableType: 29,
			ID:        int(p.Ii),
			StackNum:  qty,
		})
	}
	sort.Slice(choices, func(i, j int) bool {
		return choices[i].ID < choices[j].ID
	})
	if len(choices) > 0 {
		return choices
	}
	for _, id := range fallbackItemIDs {
		if mgr.GetItem(id) == nil {
			continue
		}
		choices = append(choices, &GiftBoxChoice{
			TableType: 29,
			ID:        id,
			StackNum:  1,
		})
	}
	return choices
}

func buildEquipmentChoices(mgr *gamedata.Manager, ids []int) []*GiftBoxChoice {
	choices := make([]*GiftBoxChoice, 0, len(ids))
	for _, id := range ids {
		if mgr.GetEquipment(id) == nil {
			continue
		}
		choices = append(choices, &GiftBoxChoice{
			TableType: 19,
			ID:        id,
			StackNum:  1,
		})
	}
	return choices
}
