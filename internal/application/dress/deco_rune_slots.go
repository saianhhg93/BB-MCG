// Open-sourced by BaoLT

// Rune socketing writers for the deco-hole panel. runeSet/runeRemove (rune package)
// drive these to place or clear a rune in a decoPosition's R[16] slot array and
// re-echo the decoInfo blob via the same holeToWire shape the login snapshot emits,
// so socketed runes persist and reappear at next login. The rune layer converts the
// client's 1-based holePos to a 0-based slot index before calling here, so holePos N
// maps to R[N-1], which holeToWire emits as wire key "r"+N (r1..r16) — consistent at
// both write and login-read.
//
// A closed hole refuses a rune. SetRuneSlot reports the rune that was in the hole, so the caller can put it back in the
// bag instead of losing it. RestoreRuneSlot undoes a removal, so it also writes to a closed hole: older characters can have
// a rune in a hole their level does not open.
package dress

import (
	"context"
	"fmt"
)

func (s *DecoHoleService) ensureHolePosition(state *DecoHoleState, decoPosition int) *HolePosition {
	hole := state.Positions[decoPosition]
	if hole == nil {
		hole = &HolePosition{Position: decoPosition}
		state.Positions[decoPosition] = hole
	}
	return hole
}

func (s *DecoHoleService) SetRuneSlot(ctx context.Context, charID int64, decoPosition, slotIdx, runeID int) (map[string]interface{}, int, error) {
	return s.writeRuneSlot(ctx, charID, decoPosition, slotIdx, runeID, false)
}

func (s *DecoHoleService) RestoreRuneSlot(ctx context.Context, charID int64, decoPosition, slotIdx, runeID int) error {
	_, _, err := s.writeRuneSlot(ctx, charID, decoPosition, slotIdx, runeID, true)
	return err
}

func (s *DecoHoleService) writeRuneSlot(ctx context.Context, charID int64, decoPosition, slotIdx, runeID int, allowClosed bool) (map[string]interface{}, int, error) {
	if decoPosition < decoHolePositionMin || decoPosition > decoHolePositionMax {
		return nil, 0, fmt.Errorf("deco_hole: invalid deco position %d", decoPosition)
	}
	if slotIdx < 0 || slotIdx >= 16 {
		return nil, 0, fmt.Errorf("deco_hole: invalid rune slot index %d", slotIdx)
	}
	defer s.lockChar(charID)()
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, 0, err
	}
	hole := s.ensureHolePosition(state, decoPosition)
	if !allowClosed && !s.runeSlotOpen(hole, slotIdx) {
		return nil, 0, ErrRuneSlotLocked
	}
	old := hole.R[slotIdx]
	if old == 0 && runeID != 0 {
		hole.N++
	}
	hole.R[slotIdx] = runeID
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, 0, err
	}
	return DecoHoleStateToWire(charID, state), old, nil
}

func (s *DecoHoleService) ClearRuneSlot(ctx context.Context, charID int64, decoPosition, slotIdx int) (map[string]interface{}, int, error) {
	if decoPosition < decoHolePositionMin || decoPosition > decoHolePositionMax {
		return nil, 0, fmt.Errorf("deco_hole: invalid deco position %d", decoPosition)
	}
	if slotIdx < 0 || slotIdx >= 16 {
		return nil, 0, fmt.Errorf("deco_hole: invalid rune slot index %d", slotIdx)
	}
	defer s.lockChar(charID)()
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, 0, err
	}
	hole := s.ensureHolePosition(state, decoPosition)
	old := hole.R[slotIdx]
	if old != 0 {
		hole.R[slotIdx] = 0
		if hole.N > 0 {
			hole.N--
		}
	}
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, 0, err
	}
	return DecoHoleStateToWire(charID, state), old, nil
}

func (s *DecoHoleService) DecoInfoWire(ctx context.Context, charID int64) (map[string]interface{}, error) {
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	return DecoHoleStateToWire(charID, state), nil
}
