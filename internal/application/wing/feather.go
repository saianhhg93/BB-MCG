// Feather socketing and removal. Odd holes serve the character and even holes the pet; each side takes one feather
// of types 1401-1403, two of type 1404, and no stat twice. A bound feather binds the wing.
package wing

import (
	"context"
	"fmt"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
)

const (
	featherWildType = 1404
	wingHoleCount   = 10
	noticeBagFull   = "Túi đã đầy, hãy chừa ít nhất 1 ô trống rồi thử lại."
)

var featherDelMoney = []int64{25000, 125000, 700000, 4500000, 40000000}

type FeatherSlotRef struct {
	Idx  int64
	Flag bool
}

func (s *Service) GetFeatherData(ctx context.Context, charID, wingID int64) (map[string]interface{}, error) {
	wing, _, err := s.resolveWingItem(ctx, charID, wingID)
	if err != nil {
		return nil, err
	}
	return s.buildWingDTO(wing), nil
}

func IsFeatherHoleUnlocked(holeNum int, holeIdx int) bool {
	if holeIdx < 1 || holeIdx > wingHoleCount {
		return false
	}
	charH, petH := decodeWingHoles(holeNum)
	if holeIdx%2 == 1 {
		return (holeIdx+1)/2 <= charH
	}
	return holeIdx/2 <= petH
}

func isFeatherHoleUnlocked(holeNum int, holeIdx int) bool {
	return IsFeatherHoleUnlocked(holeNum, holeIdx)
}

func holeKey(holeIdx int) string {
	return fmt.Sprintf("t%d", holeIdx)
}

func featherStats(tpl *models.ItemTemplateTemplate) []int {
	return []int{int(tpl.I1), int(tpl.I2), int(tpl.I3)}
}

func (s *Service) sideFeatherStats(props map[string]interface{}, oddSide bool) (map[int]int, map[int]bool) {
	typeCounts := make(map[int]int)
	statUsed := make(map[int]bool)
	start := 2
	if oddSide {
		start = 1
	}
	for hole := start; hole <= wingHoleCount; hole += 2 {
		tpl := s.gameData.GetItem(wingPropInt(props, holeKey(hole)))
		if tpl == nil {
			continue
		}
		typeCounts[int(tpl.Type)]++
		for _, statID := range featherStats(tpl) {
			if statID > 0 {
				statUsed[statID] = true
			}
		}
	}
	return typeCounts, statUsed
}

func (s *Service) featherFits(wing *domainitem.Item, holeIdx int, tpl *models.ItemTemplateTemplate) bool {
	if !isFeatherTpl(tpl) || int(tpl.Type) == featherFormulaType || int(tpl.Color) > wing.ColorCode ||
		!isFeatherHoleUnlocked(wingPropInt(wing.Properties, "holeNum"), holeIdx) || wingPropInt(wing.Properties, holeKey(holeIdx)) > 0 {
		return false
	}
	typeCounts, statUsed := s.sideFeatherStats(wing.Properties, holeIdx%2 == 1)
	limit := 1
	if int(tpl.Type) == featherWildType {
		limit = 2
	}
	if typeCounts[int(tpl.Type)] >= limit {
		return false
	}
	for _, statID := range featherStats(tpl) {
		if statID > 0 && statUsed[statID] {
			return false
		}
	}
	return true
}

func (s *Service) AddWingFeather(ctx context.Context, charID, wingID int64, sets map[int]FeatherSlotRef) (int, *Outcome, error) {
	defer s.lockCharacter(charID)()
	wing, _, err := s.resolveWingItem(ctx, charID, wingID)
	if err != nil {
		return 0, nil, err
	}
	op := s.begin(charID)
	placed := 0
	petSide := false
	for holeIdx := 1; holeIdx <= wingHoleCount; holeIdx++ {
		ref, ok := sets[holeIdx]
		if !ok || ref.Idx <= 0 {
			continue
		}
		feather, findErr := s.resolveItemRef(ctx, charID, ref.Idx, ref.Flag)
		if findErr != nil || !s.featherFits(wing, holeIdx, s.gameData.GetItem(feather.TemplateID)) {
			continue
		}
		if err := op.take(ctx, feather, 1); err != nil {
			continue
		}
		wing.Properties[holeKey(holeIdx)] = feather.TemplateID
		placed++
		petSide = petSide || holeIdx%2 == 0
	}
	if placed == 0 {
		return 0, &Outcome{}, nil
	}
	if op.usedBound() && !wing.IsBound {
		bindWing(wing)
	}
	if err := s.itemRepo.Update(ctx, wing); err != nil {
		outcome, undoErr := op.undo(ctx, nil, err)
		return 0, outcome, undoErr
	}
	outcome := op.finish(nil, wing)
	outcome.PetFeathers = petSide
	return placed, outcome, nil
}

func (s *Service) FeatherDel(ctx context.Context, charID, wingID int64, holeIdx int) (bool, *Outcome, error) {
	defer s.lockCharacter(charID)()
	if holeIdx < 1 || holeIdx > wingHoleCount {
		return false, &Outcome{}, nil
	}
	wing, _, err := s.resolveWingItem(ctx, charID, wingID)
	if err != nil {
		return false, &Outcome{}, nil
	}
	tid := wingPropInt(wing.Properties, holeKey(holeIdx))
	tpl := s.gameData.GetItem(tid)
	if tid <= 0 || tpl == nil {
		return false, &Outcome{}, nil
	}
	op := s.begin(charID)
	if !op.hasRoom(ctx, tid, 1, true, false) {
		return false, &Outcome{Notice: noticeBagFull}, nil
	}
	before := cloneWing(wing)
	if err := op.pay(ctx, featherDelMoney[min(max(int(tpl.Color), 0), len(featherDelMoney)-1)]); err != nil {
		outcome, undoErr := op.undo(ctx, nil, err)
		return false, outcome, undoErr
	}
	wing.Properties[holeKey(holeIdx)] = 0
	if err := s.itemRepo.Update(ctx, wing); err != nil {
		outcome, undoErr := op.undo(ctx, nil, err)
		return false, outcome, undoErr
	}
	if err := op.grant(ctx, tid, 1, true); err != nil {
		if backErr := s.itemRepo.Update(ctx, before); backErr != nil {
			err = fmt.Errorf("%w; put feather back: %w", err, backErr)
		}
		outcome, undoErr := op.undo(ctx, nil, err)
		return false, outcome, undoErr
	}
	outcome := op.finish(nil, wing)
	outcome.PetFeathers = holeIdx%2 == 0
	return true, outcome, nil
}
