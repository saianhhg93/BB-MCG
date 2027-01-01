// Timed mount skins: gift boxes add time on top of what is left, and an expired skin is no longer owned (FIX_46).
// Every change of the mount state is a load followed by a save, so all of them take the per-character lock.
package mount

import (
	"context"
	"fmt"
	"strconv"
	"sync"
	"time"

	appitem "mcgame-server/internal/application/item"
)

func (s *Service) lockState(charID int64) func() {
	value, _ := s.stateLocks.LoadOrStore(charID, &sync.Mutex{})
	mu := value.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

func (s *Service) dressExpired(expiryMs int64) bool {
	now := time.Now()
	if s != nil && s.nowFunc != nil {
		now = s.nowFunc()
	}
	return expiryMs > permanentExpiry && expiryMs <= now.UnixMilli()
}

func (s *Service) extendExpiry(currentMs int64, added time.Duration) int64 {
	base := s.nowFunc()
	if currentMs > base.UnixMilli() {
		base = time.UnixMilli(currentMs)
	}
	return base.Add(added).UnixMilli()
}

func (s *Service) wornDress(state *MountState) int {
	if _, owned := s.ownedDresses(state)[state.UseDress]; !owned {
		return noDress
	}
	return state.UseDress
}

func (s *Service) AddDressTime(ctx context.Context, charID int64, dressID, minutes int) (int64, error) {
	if !dressIDInRange(dressID) || s.gameData == nil || s.gameData.GetMountDress(dressID) == nil {
		return 0, fmt.Errorf("mount: unknown dress %d", dressID)
	}
	defer s.lockState(charID)()
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return 0, err
	}
	current, owned := s.ownedDresses(state)[dressID]
	if owned && current <= permanentExpiry {
		return 0, appitem.ErrMountPermanent
	}
	expiry := permanentExpiry
	if minutes > 0 {
		expiry = s.extendExpiry(current, time.Duration(minutes)*time.Minute)
	}
	state.ExtraDresses[strconv.Itoa(dressID)] = expiry
	if err := s.saveState(ctx, charID, state); err != nil {
		return 0, err
	}
	return expiry, nil
}

func (s *Service) PurgeExpiredDresses(ctx context.Context, charID int64) (bool, error) {
	if s == nil || s.featureRepo == nil || charID <= 0 {
		return false, nil
	}
	defer s.lockState(charID)()
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return false, err
	}
	removed := false
	for id, expiry := range state.ExtraDresses {
		if s.dressExpired(expiry) {
			delete(state.ExtraDresses, id)
			removed = true
		}
	}
	if !removed {
		return false, nil
	}
	if state.UseDress > 0 {
		if _, owned := s.ownedDresses(state)[state.UseDress]; !owned {
			state.UseDress = noDress
		}
	}
	if err := s.saveState(ctx, charID, state); err != nil {
		return false, err
	}
	return true, nil
}
