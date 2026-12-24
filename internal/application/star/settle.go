// Settles expired star upgrade slots so completed upgrades advance their level and tid consistently across call sites.
package star

import (
	"context"

	"mcgame-server/internal/gamedata"
)

func SettleExpiredSlots(state StarsState, mgr *gamedata.Manager, nowMs int64) bool {
	dirty := false
	for _, slot := range state {
		if slot == nil || slot.FinishDate <= 0 || slot.FinishDate > nowMs {
			continue
		}
		slot.Level++
		slot.FinishDate = 0
		if tid := templateIDForLevel(mgr, slot.Type, slot.Level); tid > 0 {
			slot.Tid = tid
		}
		dirty = true
	}
	return dirty
}

func (s *Service) SettleExpired(ctx context.Context, charID int64) (StarsState, error) {
	state, err := s.Load(ctx, charID)
	if err != nil {
		return nil, err
	}
	if SettleExpiredSlots(state, s.gameDataManager, s.now().UnixMilli()) {
		if err := s.save(ctx, charID, state); err != nil {
			return nil, err
		}
	}
	return state, nil
}
