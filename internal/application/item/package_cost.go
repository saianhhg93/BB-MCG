// Opening price and opening mode of gift packages. No template column carries the price (i1..i3 are 0 on every
// box), so the price is read from the box description. "giá gốc" is the crossed-out price and is never charged.
package item

import (
	"context"
	"regexp"
	"strconv"
	"strings"

	appmystre "mcgame-server/internal/application/mysterytreasure"
	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"
)

var packageCostPattern = regexp.MustCompile(`(?i)(?:cần|tiêu hao|tiêu phí|tốn)(?:\s+(?:dùng|tiêu phí|tiêu hao|tốn))?\s+(\d[\d.,]*)\s*vàng`)

func IsPackageTemplate(tpl *models.ItemTemplateTemplate) bool {
	if tpl == nil {
		return false
	}
	t := int(tpl.Type)
	return t == 508 || t == 509 || t == 550
}

func PackageOpenCost(tpl *models.ItemTemplateTemplate) int64 {
	if tpl == nil || hasUsageHint(int(tpl.ID)) || (!IsPackageTemplate(tpl) && !appmystre.IsBiDien(int(tpl.ID))) {
		return 0
	}
	text := strings.Join(strings.Fields(tpl.Description), " ")
	if !strings.Contains(strings.ToLower(text), "mở") {
		return 0
	}
	m := packageCostPattern.FindStringSubmatch(text)
	if m == nil {
		return 0
	}
	digits := strings.NewReplacer(".", "", ",", "").Replace(m[1])
	cost, err := strconv.ParseInt(digits, 10, 64)
	if err != nil || cost < 0 {
		return 0
	}
	return cost
}

func (s *Service) IsChoicePackage(tpl *models.ItemTemplateTemplate) bool {
	if tpl == nil || hasUsageHint(int(tpl.ID)) || !IsPackageTemplate(tpl) || s.gameDataRec == nil {
		return false
	}
	if len(petStoneChoiceBagIDs(int(tpl.ID))) > 0 {
		return true
	}
	if awards := bagAwards(s.gameDataRec, int(tpl.ID)); len(awards) > 0 {
		return hasChooseAward(awards)
	}
	return (&giftBoxEffectHandler{gameData: s.gameDataRec}).CanHandle(tpl)
}

func (s *Service) CheckPackageCapacity(ctx context.Context, char *character.Character, tpl *models.ItemTemplateTemplate) error {
	if char == nil || tpl == nil || s.gameDataRec == nil {
		return pkgerrors.ErrCannotUseItem
	}
	if char.Level < int(tpl.ReqLevel) {
		return pkgerrors.ErrInsufficientLevel
	}
	h := &awardEffectHandler{gameData: s.gameDataRec, itemService: s}
	var always, pool []resolvedItemAward
	for _, a := range filterAwardsByClass(bagAwards(s.gameDataRec, int(tpl.ID)), char.ClassID) {
		if a == nil {
			continue
		}
		_, high := awardCountRange(a)
		row := resolveAwardRow(a, high)
		if _, isBonus := awardChance(a); isBonus || a.IsGuaranteed() {
			always = append(always, row)
		} else {
			pool = append(pool, row)
		}
	}
	if len(pool) == 0 {
		return h.ensureAwardCapacity(ctx, char.ID, always)
	}
	for _, row := range pool {
		need := append(append([]resolvedItemAward(nil), always...), row)
		if err := h.ensureAwardCapacity(ctx, char.ID, need); err != nil {
			return err
		}
	}
	return nil
}
