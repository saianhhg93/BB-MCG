// What other players and the battle need to draw a character's Hon Khi, and the rule for showLvl.
//
// showLvl picks one of the three looks of a decoration (resCode1/2, 3/4, 5/6). It is not the hole level: a look opens at
// hole level 1, 30 and 50. The Flash client reads resCode(2*showLvl-1) without a bound, so any other number hides the
// effect. Rows saved with the hole level in showLvl are repaired when they are loaded.
package dress

import (
	"context"

	domainfeature "mcgame-server/internal/domain/statfeature"

	"go.uber.org/zap"
)

const (
	decoSecondLookLevel = 30
	decoThirdLookLevel  = 50
)

func decoLooksOpen(holeLevel int) int {
	switch {
	case holeLevel >= decoThirdLookLevel:
		return 3
	case holeLevel >= decoSecondLookLevel:
		return 2
	default:
		return 1
	}
}

func (s *DecoHoleService) holeLevel(hid int64) int {
	if s.gameDataMgr == nil {
		return 0
	}
	if tpl := s.gameDataMgr.GetDecoHole(int(hid)); tpl != nil {
		return int(tpl.Level)
	}
	return 0
}

func (s *DecoHoleService) repairShowLevels(state *DecoHoleState) *DecoHoleState {
	for _, hole := range state.Positions {
		if hole != nil {
			hole.ShowLvl = min(max(hole.ShowLvl, 1), decoLooksOpen(s.holeLevel(hole.Hid)))
			s.syncRuneSlotFlags(hole)
		}
	}
	return state
}

func showLvlAfterUpgrade(current, oldLevel, newLevel int) int {
	if opened := decoLooksOpen(newLevel); opened > decoLooksOpen(oldLevel) {
		return opened
	}
	return min(max(current, 1), decoLooksOpen(newLevel))
}

func (h *HolePosition) Visible() bool {
	return h != nil && h.Did > 0 && h.IsShow > 0
}

func (s *DecoHoleService) VisualState(ctx context.Context, charID int64) (map[string]interface{}, int) {
	states, err := s.featureRepo.ListCharacterFeatureStates(ctx, charID)
	if err != nil {
		if s.logger != nil {
			s.logger.Warn("deco visual state not loaded", zap.Int64("char_id", charID), zap.Error(err))
		}
		return nil, 0
	}
	deco, prsUseID := bootstrapStateStatic(charID), 0
	for _, st := range states {
		if st == nil {
			continue
		}
		switch st.FeatureKey {
		case domainfeature.FeatureDecoHole:
			deco = decodeDecoHoleState(charID, st.State)
		case domainfeature.FeaturePRS:
			prsUseID, _ = intFromAny(st.State["useId"])
		}
	}
	return DecoHoleStateToWire(charID, s.repairShowLevels(deco)), prsUseID
}
