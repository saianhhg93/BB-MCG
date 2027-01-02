// Monster Heart upgrade operations: hole unlocking (gold/diamond), heart dissolving, box leveling, and heart fusion.
package monsterheart

import (
	"context"
	"math/rand"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
)

func (s *Service) OpenHoleByGold(ctx context.Context, charID int64, box, holePos int) (*OpenHoleResult, error) {
	if !IsValidBox(box) {
		return nil, ErrInvalidBox
	}
	if !IsValidHole(holePos) {
		return nil, ErrInvalidHole
	}
	if s.charRepo == nil {
		return nil, ErrCharMissing
	}
	unlock := s.lockCharacter(charID)
	defer unlock()

	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, ErrCharMissing
	}

	goldCost := int64(50)
	if s.gameData != nil {
		if pt := s.gameData.GetCreaturehPoint(box*10 + holePos); pt != nil && pt.Goldnum > 0 {
			goldCost = int64(pt.Goldnum)
		}
	}
	if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyGold, goldCost); err != nil {
		return nil, ErrInsufficientGold
	}

	state, err := s.Load(ctx, charID)
	if err != nil {
		return nil, err
	}
	ensureBoxHoleOpen(state, box, holePos)
	if err := s.charRepo.Update(ctx, char); err != nil {
		return nil, err
	}
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, err
	}
	return &OpenHoleResult{State: state, Char: char}, nil
}

func (s *Service) OpenHoleByDiamond(ctx context.Context, charID int64, box, holePos int, hintItemID int64) (*OpenHoleResult, error) {
	if !IsValidBox(box) {
		return nil, ErrInvalidBox
	}
	if !IsValidHole(holePos) {
		return nil, ErrInvalidHole
	}
	if s.itemService == nil {
		return nil, ErrInsufficientMaterial
	}
	unlockItems := s.itemService.LockCharacter(charID)
	defer unlockItems()
	unlock := s.lockCharacter(charID)
	defer unlock()

	reqTID, reqColor, reqNum := s.holeDiamondCost(box, holePos)
	deltas, err := s.consumeBagItemsByTIDAndColor(ctx, charID, reqTID, reqColor, reqNum, hintItemID)
	if err != nil {
		return nil, err
	}

	state, err := s.Load(ctx, charID)
	if err != nil {
		return nil, err
	}
	ensureBoxHoleOpen(state, box, holePos)
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, err
	}
	return &OpenHoleResult{State: state, Consumed: deltas}, nil
}

func (s *Service) ResolveHeart(ctx context.Context, charID int64, heartTplID, count int) (*ResolveResult, error) {
	if heartTplID <= 0 || count <= 0 || s.charRepo == nil {
		return nil, ErrInvalidHeartTemplate
	}
	unlock := s.lockCharacter(charID)
	defer unlock()

	state, err := s.Load(ctx, charID)
	if err != nil {
		return nil, err
	}
	cat, found := state.CategoryOf(heartTplID)
	if !found || state.Bag[cat][heartTplID].N < count {
		return nil, ErrItemNotInBag
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, ErrCharMissing
	}

	heartType := 7
	expPer := 10
	if s.gameData != nil {
		if tpl := s.gameData.GetCreaturehHeart(heartTplID); tpl != nil {
			if tpl.Type > 0 {
				heartType = int(tpl.Type)
			}
			if tpl.Exp > 0 {
				expPer = int(tpl.Exp)
			}
		}
	}

	consumeStateBagHeart(state, cat, heartTplID, count)
	_ = char.AddCurrency(domainchar.CurrencyMonsterHeart, expPer*count)
	if err := s.charRepo.Update(ctx, char); err != nil {
		return nil, err
	}
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, err
	}
	return &ResolveResult{State: state, Char: char, HeartType: heartType}, nil
}

func (s *Service) UpgradeBox(ctx context.Context, charID int64, box int) (*UpgradeBoxResult, error) {
	if !IsValidBox(box) {
		return nil, ErrInvalidBox
	}
	if s.charRepo == nil {
		return nil, ErrCharMissing
	}
	unlock := s.lockCharacter(charID)
	defer unlock()

	state, err := s.Load(ctx, charID)
	if err != nil {
		return nil, err
	}
	curLev := normalizeBoxLevel(state.HeartBoxLev[box])
	if curLev >= maxMonsterHeartBoxLev {
		return nil, ErrMaxBoxLevel
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, ErrCharMissing
	}

	needExp, needGold := s.boxUpgradeCost(box, curLev)
	if char.MonsterHeart >= needExp {
		if err := char.DeductCurrency(domainchar.CurrencyMonsterHeart, needExp); err != nil {
			return nil, ErrInsufficientHeartExp
		}
	} else {
		if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyGold, needGold); err != nil {
			return nil, ErrInsufficientGold
		}
	}

	state.HeartBoxLev[box] = curLev + 1
	if err := s.charRepo.Update(ctx, char); err != nil {
		return nil, err
	}
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, err
	}
	levWire := state.Encode()["data"].(map[string]interface{})["heartBoxLev"].(map[string]interface{})
	return &UpgradeBoxResult{State: state, Char: char, HeartBoxLevWire: levWire}, nil
}

func (s *Service) UpgradeHeartItem(
	ctx context.Context,
	charID int64,
	isAll bool,
	heartTplID int,
	batchSize int,
	useJingshi bool,
	useByGold bool,
) (*UpgradeItemResult, error) {
	if batchSize < 2 || batchSize > 5 {
		return nil, ErrInvalidBatchSize
	}
	if s.charRepo == nil {
		return nil, ErrCharMissing
	}
	unlock := s.lockCharacter(charID)
	defer unlock()

	state, err := s.Load(ctx, charID)
	if err != nil {
		return nil, err
	}
	cat, found := state.CategoryOf(heartTplID)
	if !found || state.Bag[cat][heartTplID].N < batchSize {
		return nil, ErrItemNotInBag
	}
	heartType, okTpl := s.validateHeartUpgradeTarget(heartTplID)
	if !okTpl {
		return nil, ErrInvalidHeartTemplate
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, ErrCharMissing
	}

	basePerHeart, jingshiBonus := 20, 20
	if s.rateProvider != nil {
		b, j := s.rateProvider.MonsterHeartRates()
		if b > 0 {
			basePerHeart = b
		}
		if j >= 0 {
			jingshiBonus = j
		}
	}
	attempts := 1
	if isAll {
		attempts = state.Bag[cat][heartTplID].N / batchSize
	}
	successNum := 0
	for i := 0; i < attempts; i++ {
		if state.Bag[cat][heartTplID].N < batchSize {
			break
		}
		rate := batchSize * basePerHeart
		if useJingshi {
			if char.MhJingshi >= 1 {
				_ = char.DeductCurrency(domainchar.CurrencyMhJingshi, 1)
				rate += jingshiBonus
			} else if useByGold {
				if _, gErr := char.DeductBasicCurrency(domainchar.BasicCurrencyGold, jingshiGoldPrice); gErr != nil {
					break
				}
				rate += jingshiBonus
			}
		}
		consumeStateBagHeart(state, cat, heartTplID, batchSize)
		if rate > 100 {
			rate = 100
		}
		if rand.Intn(100) < rate {
			successNum++
			state.AddBagItem(cat, heartTplID+1, 1)
		}
	}

	if err := s.charRepo.Update(ctx, char); err != nil {
		return nil, err
	}
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, err
	}
	return &UpgradeItemResult{
		State:      state,
		Char:       char,
		HeartType:  heartType,
		SuccessNum: successNum,
	}, nil
}

var _ = []appitem.MaterialDelta(nil)
