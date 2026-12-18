// Open-sourced by BaoLT

// PRS chip swap requires 3 distinct chips across excBag slots 1..3.
// swapPRSChip consumes 1 from each slot and draws 1 chip; swapPRSChipTimes consumes min(s1,s2,s3) sets.
package prs

import "context"

func (s *Service) SwapChip(ctx context.Context, charID int64) (*State, []ChipReward, error) {
	return s.swap(ctx, charID, false)
}

func (s *Service) SwapChipTimes(ctx context.Context, charID int64) (*State, []ChipReward, error) {
	return s.swap(ctx, charID, true)
}

func (s *Service) swap(ctx context.Context, charID int64, all bool) (*State, []ChipReward, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, total := s.drawPool(); total <= 0 {
		return nil, nil, ErrNoChipPool
	}
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, nil, err
	}

	times, ok := maxDistinctExcSets(state.ExcBag)
	if !ok {
		return nil, nil, ErrInsufficientChips
	}
	if !all {
		times = 1
	}

	clonedBag := cloneChipBag(state.ChipBag)
	rewards, err := s.applyDrawsToBag(clonedBag, times)
	if err != nil {
		return nil, nil, err
	}

	for pos := 1; pos <= excBagSlots; pos++ {
		slot := state.ExcBag[pos]
		slot.ChipNum -= times
		if slot.ChipNum <= 0 {
			delete(state.ExcBag, pos)
		} else {
			state.ExcBag[pos] = slot
		}
	}
	state.ChipBag = clonedBag

	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, nil, err
	}
	return state, rewards, nil
}

func maxDistinctExcSets(bag map[int]ChipSlot) (int, bool) {
	if len(bag) < excBagSlots {
		return 0, false
	}
	seenIDs := make(map[int]struct{}, excBagSlots)
	minCount := 0
	for pos := 1; pos <= excBagSlots; pos++ {
		slot, ok := bag[pos]
		if !ok || slot.ChipID <= 0 || slot.ChipNum <= 0 {
			return 0, false
		}
		if _, dup := seenIDs[slot.ChipID]; dup {
			return 0, false
		}
		seenIDs[slot.ChipID] = struct{}{}
		if minCount == 0 || slot.ChipNum < minCount {
			minCount = slot.ChipNum
		}
	}
	return minCount, minCount > 0
}
