// Wing hole drilling and star upgrading operations.
package wing

import (
	"context"
	"math/rand"

	domainchar "mcgame-server/internal/domain/character"
	pkgerrors "mcgame-server/pkg/errors"
)

func (s *Service) AddWingHole(ctx context.Context, charID, wingID, matID int64) (map[string]interface{}, *domainchar.Character, error) {
	wing, _, err := s.resolveWingItem(ctx, charID, wingID)
	if err != nil || !wing.IsBound {
		return map[string]interface{}{"f": false}, nil, nil
	}
	curHole := wingPropInt(wing.Properties, "holeNum")
	if curHole >= maxWingHoleNum(wing.ColorCode) {
		return map[string]interface{}{"f": false}, nil, nil
	}
	charH, petH := decodeWingHoles(curHole)
	tierIdx := charH
	newHole := 0
	if charH > petH {
		tierIdx = petH
		newHole = charH*10 + (petH + 1)
	} else {
		newHole = (charH+1)*10 + petH
	}
	if tierIdx < 0 || tierIdx >= len(wingHoleMatCounts) {
		return map[string]interface{}{"f": false}, nil, nil
	}
	needMat := wingHoleMatCounts[tierIdx]
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, nil, pkgerrors.ErrNotFound
	}
	if err := deductSilverAuto(char, wingHoleSilver); err != nil {
		return map[string]interface{}{"f": false}, nil, nil
	}
	usedID, remStack, err := s.consumeBagItemByTID(ctx, charID, wingHoleMatTID, needMat, matID)
	if err != nil {
		return map[string]interface{}{"f": false}, nil, nil
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return nil, nil, err
	}
	if wing.Properties == nil {
		wing.Properties = make(map[string]interface{})
	}
	wing.Properties["holeNum"] = newHole
	if err := s.itemRepo.Update(ctx, wing); err != nil {
		return nil, nil, err
	}
	if matID <= 0 {
		matID = usedID
	}
	return map[string]interface{}{
		"f":  true,
		"i":  wing.ID,
		"h":  newHole,
		"ii": matID,
		"n":  remStack,
	}, char, nil
}

func (s *Service) AddWingStar(ctx context.Context, charID int64, stonePerTry int, wingID, matID int64, upToNum int) (map[string]interface{}, error) {
	if stonePerTry < 1 || stonePerTry > 5 {
		return map[string]interface{}{"flag": false}, nil
	}
	wing, _, err := s.resolveWingItem(ctx, charID, wingID)
	if err != nil || wing.StarLevel >= wingMaxStar {
		return map[string]interface{}{"flag": false}, nil
	}
	target := wing.StarLevel + 1
	if upToNum > wing.StarLevel {
		target = upToNum
		if target > wingMaxStar {
			target = wingMaxStar
		}
	}
	remStack := s.countBagItemByTID(ctx, charID, wingStarMatTID)
	upgraded := false
	usedMatID := matID
	for wing.StarLevel < target && remStack >= stonePerTry {
		uID, rem, consErr := s.consumeBagItemByTID(ctx, charID, wingStarMatTID, stonePerTry, matID)
		if consErr != nil {
			break
		}
		usedMatID = uID
		remStack = rem
		starRates := wingEquStarSuccess
		if s.rateProvider != nil {
			configured := s.rateProvider.WingStarRates()
			starRates = configured[:]
		}
		idx := wing.StarLevel + 1
		if idx >= len(starRates) {
			idx = len(starRates) - 1
		}
		rate := starRates[idx] * stonePerTry / 5
		if rand.Intn(100) < rate {
			wing.StarLevel++
			upgraded = true
		}
		if upToNum == 0 {
			break
		}
	}
	if upgraded {
		if err := s.itemRepo.Update(ctx, wing); err != nil {
			return nil, err
		}
	}
	if usedMatID <= 0 {
		usedMatID = matID
	}
	return map[string]interface{}{
		"flag":       upgraded,
		"equSlotId":  wing.ID,
		"itemSlotId": usedMatID,
		"num":        remStack,
		"upgradeNum": wing.StarLevel,
	}, nil
}
