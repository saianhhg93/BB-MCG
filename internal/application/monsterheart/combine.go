// Monster Heart combination recalculation and upgrade helper functions.
package monsterheart

import (
	"context"
	"errors"
	"strconv"
	"strings"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
)

const (
	monsterHeartDiamondTID = 16
	jingshiGoldPrice       = 800
	maxMonsterHeartBoxLev  = 6
)

var (
	ErrCharMissing          = errors.New("monsterheart: character not found")
	ErrInsufficientGold     = errors.New("monsterheart: insufficient gold")
	ErrInsufficientHeartExp = errors.New("monsterheart: insufficient monster heart exp")
	ErrInsufficientMaterial = errors.New("monsterheart: insufficient material")
	ErrMaxBoxLevel          = errors.New("monsterheart: box already at max level")
	ErrInvalidHeartTemplate = errors.New("monsterheart: invalid heart template")
	ErrInvalidBatchSize     = errors.New("monsterheart: invalid batch size")
)

var qualityToDiamondColor = map[int]int{
	0:  0,
	1:  1,
	6:  2,
	11: 3,
	16: 4,
}

type OpenHoleResult struct {
	State    *State
	Char     *domainchar.Character
	Consumed []appitem.MaterialDelta
}

type ResolveResult struct {
	State     *State
	Char      *domainchar.Character
	HeartType int
}

type UpgradeBoxResult struct {
	State           *State
	Char            *domainchar.Character
	HeartBoxLevWire map[string]interface{}
}

type UpgradeItemResult struct {
	State      *State
	Char       *domainchar.Character
	HeartType  int
	SuccessNum int
}

func ensureBoxHoleOpen(state *State, box, holePos int) {
	if state.HadActHole[box] == nil {
		state.HadActHole[box] = make(map[int]int, HoleCount)
	}
	if state.HadActHole[box][holePos] <= 0 {
		state.HadActHole[box][holePos] = EmptySlot
	}
}

func consumeStateBagHeart(state *State, cat string, heartTplID, count int) {
	entry := state.Bag[cat][heartTplID]
	entry.N -= count
	if entry.N <= 0 {
		delete(state.Bag[cat], heartTplID)
	} else {
		state.Bag[cat][heartTplID] = entry
	}
}

func (s *Service) holeDiamondCost(box, holePos int) (reqTID int, reqColor int, reqNum int) {
	reqTID = monsterHeartDiamondTID
	reqColor = -1
	reqNum = 1
	if s.gameData == nil {
		return reqTID, reqColor, reqNum
	}
	pt := s.gameData.GetCreaturehPoint(box*10 + holePos)
	if pt == nil {
		return reqTID, reqColor, reqNum
	}
	if pt.ItemID > 0 {
		reqTID = int(pt.ItemID)
	}
	if pt.Num > 0 {
		reqNum = int(pt.Num)
	}
	if c, ok := qualityToDiamondColor[int(pt.Quality)]; ok {
		reqColor = c
	}
	return reqTID, reqColor, reqNum
}

func (s *Service) consumeBagItemsByTIDAndColor(ctx context.Context, charID int64, reqTID, reqColor, reqNum int, hintItemID int64) ([]appitem.MaterialDelta, error) {
	bagItems, err := s.itemService.GetAllItems(ctx, charID)
	if err != nil {
		return nil, err
	}
	var matching []*domainitem.Item
	total := 0
	for _, it := range bagItems {
		if it == nil || it.SlotType != domainitem.SlotTypeBag || it.TemplateID != reqTID || it.StackCount <= 0 {
			continue
		}
		if reqColor >= 0 && it.ColorCode > 0 && it.ColorCode != reqColor && s.gameData != nil {
			if tpl := s.gameData.GetItem(it.TemplateID); tpl != nil && int(tpl.Color) != reqColor {
				continue
			}
		}
		if it.ID == hintItemID {
			matching = append([]*domainitem.Item{it}, matching...)
		} else {
			matching = append(matching, it)
		}
		total += it.StackCount
	}
	if total < reqNum {
		return nil, ErrInsufficientMaterial
	}

	var deltas []appitem.MaterialDelta
	left := reqNum
	for _, it := range matching {
		if left <= 0 {
			break
		}
		take := left
		if it.StackCount < take {
			take = it.StackCount
		}
		updated, deleted, consErr := s.itemService.ConsumeItemStackByID(ctx, charID, it.ID, take)
		if consErr != nil {
			return nil, consErr
		}
		rem := 0
		if !deleted && updated != nil {
			rem = updated.StackCount
		}
		deltas = append(deltas, appitem.MaterialDelta{Item: it, Deleted: deleted, Remaining: rem})
		left -= take
	}
	return deltas, nil
}

func (s *Service) boxUpgradeCost(box, curLev int) (int, int64) {
	needExp := 15400
	needGold := int64(2400)
	if s.gameData != nil {
		if c := s.gameData.GetCreaturehContain(box*10 + curLev); c != nil {
			if c.Exp > 0 {
				needExp = int(c.Exp)
			}
			if c.GoldNum > 0 {
				needGold = int64(c.GoldNum)
			}
		}
	}
	return needExp, needGold
}

func (s *Service) validateHeartUpgradeTarget(heartTplID int) (int, bool) {
	heartType := 7
	if s.gameData == nil {
		return heartType, true
	}
	tpl := s.gameData.GetCreaturehHeart(heartTplID)
	nextTpl := s.gameData.GetCreaturehHeart(heartTplID + 1)
	if tpl == nil || nextTpl == nil || int(tpl.Color) >= 5 {
		return 0, false
	}
	if tpl.Type > 0 {
		heartType = int(tpl.Type)
	}
	return heartType, true
}

func (s *Service) recomputeCombines(state *State, box int) {
	if s.gameData == nil || state == nil || !IsValidBox(box) {
		return
	}
	state.HadActCombine[box] = make(map[int]CombineEntry)
	holes := state.HadActHole[box]
	if len(holes) == 0 {
		return
	}

	heartByHole := make(map[int]*models.CreaturehHeartTemplate, HoleCount)
	for h := 1; h <= HoleCount; h++ {
		if hid := holes[h]; hid > 0 {
			if tpl := s.gameData.GetCreaturehHeart(hid); tpl != nil {
				heartByHole[h] = tpl
			}
		}
	}

	seenBase := make(map[int]bool)
	for _, comb := range s.gameData.GetAllCreaturehCombines() {
		if comb == nil || comb.ID <= 0 {
			continue
		}
		baseID := int(comb.ID) / 10
		if baseID/1000 != box || seenBase[baseID] {
			continue
		}
		pidParts := strings.Split(comb.PidCombine, "|")
		typeParts := strings.Split(comb.TypeCombine, "|")
		if len(pidParts) == 0 || len(pidParts) != len(typeParts) {
			continue
		}
		matched := true
		minColor := 99
		talentSum := 0
		for i := range pidParts {
			hIdx, errH := strconv.Atoi(strings.TrimSpace(pidParts[i]))
			reqType, errT := strconv.Atoi(strings.TrimSpace(typeParts[i]))
			tpl := heartByHole[hIdx]
			if errH != nil || errT != nil || tpl == nil || int(tpl.Type) != reqType {
				matched = false
				break
			}
			c := int(tpl.Color) + 1
			if c < minColor {
				minColor = c
			}
			if tpl.HeartTalent > 0 {
				talentSum += int(tpl.HeartTalent)
			} else {
				talentSum += 10000
			}
		}
		if matched {
			seenBase[baseID] = true
			if minColor < 1 || minColor > 6 {
				minColor = 1
			}
			state.HadActCombine[box][baseID] = CombineEntry{
				Color:  minColor,
				Talent: talentSum / len(pidParts),
			}
		}
	}
}
