// Gift box effect handler for choose-one pet and item selection boxes.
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
	if int(tpl.Type) != 508 && int(tpl.Type) != 550 {
		return false
	}
	if int(tpl.ID) == superPetGiftBoxTemplateID {
		return true
	}
	text := normalizePetSummonText(tpl.Name + " " + tpl.Description)
	return strings.Contains(text, " chon nhan ") ||
		strings.Contains(text, " tu chon ") ||
		strings.Contains(text, " 1 trong ") ||
		strings.Contains(text, " mo chon nhan ") ||
		strings.Contains(text, " chon 1 ")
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
		return nil, pkgerrors.ErrCannotUseItem
	}

	result.GiftBox = &GiftBoxData{
		Choices: choices,
		GetNum:  1,
	}

	return result, nil
}
