// Wing hole drilling and star upgrading. Holes alternate character, pet, character... up to the limit of the wing
// colour. Star stones that are bound bind the wing, as the clients announce before the try.
package wing

import (
	"context"

	domainitem "mcgame-server/internal/domain/item"
)

func nextWingHole(current int) (int, int, bool) {
	charHoles, petHoles := decodeWingHoles(current)
	tier := charHoles
	next := (charHoles+1)*10 + petHoles
	if charHoles > petHoles {
		tier = petHoles
		next = charHoles*10 + petHoles + 1
	}
	if tier < 0 || tier >= len(wingHoleMatCounts) {
		return 0, 0, false
	}
	return next, wingHoleMatCounts[tier], true
}

func bindWing(wing *domainitem.Item) {
	wing.IsBound = true
	wing.Properties["binded"] = "1"
}

func (s *Service) AddWingHole(ctx context.Context, charID, wingID, matID int64) (*Outcome, error) {
	defer s.lockCharacter(charID)()
	wing, _, err := s.resolveWingItem(ctx, charID, wingID)
	if err != nil || !wing.IsBound {
		return rejected(failedStep(), "")
	}
	next, need, ok := nextWingHole(wingPropInt(wing.Properties, "holeNum"))
	if !ok || next > maxWingHoleNum(wing.ColorCode) {
		return rejected(failedStep(), "")
	}
	op := s.begin(charID)
	if err := op.takeTemplate(ctx, wingHoleMatTID, need, matID); err != nil {
		return op.undo(ctx, failedStep(), err)
	}
	if err := op.pay(ctx, wingHoleSilver); err != nil {
		return op.undo(ctx, failedStep(), err)
	}
	wing.Properties["holeNum"] = next
	if err := s.itemRepo.Update(ctx, wing); err != nil {
		return op.undo(ctx, failedStep(), err)
	}
	usedID, left := op.materialRef(matID)
	return op.finish(map[string]interface{}{
		"f":  true,
		"i":  wing.ID,
		"h":  next,
		"ii": usedID,
		"n":  left,
	}, wing), nil
}

func (s *Service) starRate(star, stones int) int {
	rates := wingEquStarSuccess
	if s.rateProvider != nil {
		configured := s.rateProvider.WingStarRates()
		rates = configured[:]
	}
	return rates[min(star+1, len(rates)-1)] * stones / 5
}

func (s *Service) AddWingStar(ctx context.Context, charID int64, stonePerTry int, wingID, matID int64, upToNum int) (*Outcome, error) {
	defer s.lockCharacter(charID)()
	wing, _, err := s.resolveWingItem(ctx, charID, wingID)
	if err != nil {
		return rejected(map[string]interface{}{"flag": false}, "")
	}
	startStar := wing.StarLevel
	starResult := func(flag bool, usedID int64, left int) map[string]interface{} {
		return map[string]interface{}{"flag": flag, "equSlotId": wingID, "itemSlotId": usedID, "num": left, "upgradeNum": wing.StarLevel}
	}
	stones := s.countBagItemByTID(ctx, charID, wingStarMatTID)
	if stonePerTry < 1 || stonePerTry > 5 || startStar >= wingMaxStar || stones < stonePerTry {
		return rejected(map[string]interface{}{"flag": false, "equSlotId": wingID, "upgradeNum": startStar}, "")
	}
	target := startStar + 1
	if upToNum > 0 {
		target = min(max(upToNum, target), wingMaxStar)
	}
	used := 0
	for wing.StarLevel < target && used+stonePerTry <= stones {
		used += stonePerTry
		if s.rollPercent() < s.starRate(wing.StarLevel, stonePerTry) {
			wing.StarLevel++
		}
		if upToNum <= 0 {
			break
		}
	}
	op := s.begin(charID)
	if err := op.takeTemplate(ctx, wingStarMatTID, used, matID); err != nil {
		wing.StarLevel = startStar
		return op.undo(ctx, starResult(false, matID, stones), err)
	}
	if op.usedBound() && !wing.IsBound {
		bindWing(wing)
	}
	if err := s.itemRepo.Update(ctx, wing); err != nil {
		wing.StarLevel = startStar
		return op.undo(ctx, starResult(false, matID, stones), err)
	}
	usedID, left := op.materialRef(matID)
	return op.finish(starResult(wing.StarLevel > startStar, usedID, left), wing), nil
}
