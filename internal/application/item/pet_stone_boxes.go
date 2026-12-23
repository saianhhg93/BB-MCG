// Bags that hold pet talent stones and pet gear stones (Thú Thạch). Those stones live in the feature bags of
// pettalent and petstone, not in the item bag, and the award table only carries filler rows for these templates,
// so the bag's own name or description decides what it holds.
package item

import (
	"context"
	"regexp"
	"strconv"

	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"
)

type PetTalentStoneGranter interface {
	GrantStone(ctx context.Context, charID int64, page, level, propType int) (name string, delta map[string]interface{}, err error)
}

type PetGearStoneGranter interface {
	GrantStone(ctx context.Context, charID int64, level, propType int) (name string, bag []interface{}, err error)
}

const (
	petGearStoneChoiceBoxID   = 6028
	petTalentStoneChoiceBoxID = 4597
	petGearStoneBagFirstID    = 6006
	petGearStoneBagLastID     = 6027
	petGearStoneOrangeLevel   = 5
)

var (
	talentStoneBagPattern    = regexp.MustCompile(`^Túi Thiên Phú Thạch (.+) (Lục|Lam|Tím|Cam) Cấp ([1-5])$`)
	talentStoneRandomPattern = regexp.MustCompile(`^Mở nhận ngẫu nhiên 1 Thiên Phú Thạch (Lục|Lam|Tím|Cam) cấp ([1-5])$`)
	gearStoneBagPattern      = regexp.MustCompile(`^Túi Quà (.+) Thú Thạch Cam$`)
	gearStoneRandomPattern   = regexp.MustCompile(`^Mở nhận ngẫu nhiên 1 Thú Thạch (Trắng|Lục|Lam|Tím|Cam)$`)

	talentStonePages = map[string]int{"Lục": 1, "Lam": 2, "Tím": 3, "Cam": 4}
	gearStoneLevels  = map[string]int{"Trắng": 1, "Lục": 2, "Lam": 3, "Tím": 4, "Cam": 5}

	talentStoneProps = map[string]int{
		"Sinh Mệnh": 1, "Ma Pháp": 2, "Công VL": 4, "Công MP": 5, "Phòng VL": 6, "Phòng MP": 7,
		"Chính Xác": 8, "Né Tránh": 9, "Phản Kích": 10, "Tốc Độ": 11, "Bạo Kích": 13, "Kháng Bạo": 31,
		"Debuff Chính Xác": 32, "Kháng Debuff": 58, "Giảm Sát Thương VL": 59, "Giảm Sát Thương MP": 60,
		"Kháng Xuyên": 61, "Tăng Sát Thương VL": 62, "Tăng Sát Thương MP": 63,
	}
	gearStoneProps = map[string]int{
		"Mệnh": 1, "Pháp": 2, "Công": 4, "Pháp Công": 5, "Phòng": 6, "Pháp Phòng": 7, "Chính Xác": 8, "Né": 9,
		"Phản Kích": 10, "Tốc": 11, "Bạo": 13, "Kháng Bạo": 31, "Miễn Tử": 34, "Kháng Choáng": 43,
		"Kháng Loạn": 44, "Kháng Mê": 45, "Kháng Độc": 46, "Loạn Xác": 52, "Choáng Xác": 53, "Độc Xác": 54,
		"Kháng Xuyên": 61, "Phá Kích": 72,
	}
	talentChoiceBagIDs = []int{4454, 4519, 4499, 4524, 4529, 4534}
)

func (s *Service) SetPetStoneGranters(talent PetTalentStoneGranter, gear PetGearStoneGranter) {
	s.petTalentStoneGranter = talent
	s.petGearStoneGranter = gear
}

func parseTalentStoneBag(tpl *models.ItemTemplateTemplate) (page, level, propType int, ok bool) {
	if m := talentStoneBagPattern.FindStringSubmatch(tpl.Name); m != nil {
		propType, ok = talentStoneProps[m[1]]
		level, _ = strconv.Atoi(m[3])
		return talentStonePages[m[2]], level, propType, ok
	}
	if m := talentStoneRandomPattern.FindStringSubmatch(tpl.Description); m != nil {
		level, _ = strconv.Atoi(m[2])
		return talentStonePages[m[1]], level, 0, true
	}
	return 0, 0, 0, false
}

func parseGearStoneBag(tpl *models.ItemTemplateTemplate) (level, propType int, ok bool) {
	if m := gearStoneBagPattern.FindStringSubmatch(tpl.Name); m != nil {
		propType, ok = gearStoneProps[m[1]]
		return petGearStoneOrangeLevel, propType, ok
	}
	if m := gearStoneRandomPattern.FindStringSubmatch(tpl.Description); m != nil {
		return gearStoneLevels[m[1]], 0, true
	}
	return 0, 0, false
}

func petStoneChoiceBagIDs(boxID int) []int {
	switch boxID {
	case petTalentStoneChoiceBoxID:
		return talentChoiceBagIDs
	case petGearStoneChoiceBoxID:
		ids := make([]int, 0, petGearStoneBagLastID-petGearStoneBagFirstID+1)
		for id := petGearStoneBagFirstID; id <= petGearStoneBagLastID; id++ {
			ids = append(ids, id)
		}
		return ids
	}
	return nil
}

func (h *questItemEffectHandler) tryOpenPetStoneBag(ctx context.Context, char *character.Character, tpl *models.ItemTemplateTemplate) (*ItemEffectResult, bool, error) {
	if h.service == nil || char == nil || tpl == nil {
		return nil, false, nil
	}
	if ids := petStoneChoiceBagIDs(int(tpl.ID)); len(ids) > 0 && h.gameData != nil {
		choices := exactItemChoices(h.gameData.GetAllItems(), ids)
		if len(choices) == 0 {
			return nil, false, nil
		}
		res := NewEffectResult()
		res.ConsumeItem = false
		res.GiftBox = &GiftBoxData{Choices: choices, GetNum: 1}
		return res, true, nil
	}
	if page, level, propType, ok := parseTalentStoneBag(tpl); ok && h.service.petTalentStoneGranter != nil {
		name, delta, err := h.service.petTalentStoneGranter.GrantStone(ctx, char.ID, page, level, propType)
		if err != nil {
			return nil, true, err
		}
		res := NewEffectResult()
		res.ConsumeItem = true
		res.TalentStoneDelta = delta
		res.Message = "Nhận được " + name + " (xem tại Túi Thiên Phú Thạch)."
		return res, true, nil
	}
	if level, propType, ok := parseGearStoneBag(tpl); ok && h.service.petGearStoneGranter != nil {
		name, bag, err := h.service.petGearStoneGranter.GrantStone(ctx, char.ID, level, propType)
		if err != nil {
			return nil, true, err
		}
		res := NewEffectResult()
		res.ConsumeItem = true
		res.PetStoneBag = bag
		res.Message = "Nhận được " + name + " (xem tại Tụ Linh Bảo Thạch)."
		return res, true, nil
	}
	return nil, false, nil
}
