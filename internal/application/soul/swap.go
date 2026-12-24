// Open-sourced by BaoLT

// Soul drag-swap (MoveSoul): both clients send moveSoul(sid, newSid, petId) and apply onUpdateSoulSlot{f, sid,
// newSid, type}; f=0 shows their "Mệnh Hồn cùng loại" notice, so it is only used for that rule and for a call
// without a pet.
//
// Slot ids > petSoulWireOffset address the selected pet's slots. Type derives from the two endpoints:
//
//	type1 char↔char   (both ids ≤ offset)
//	type2 pet↔pet      (both ids > offset)
//	type3 pet→char-bag (sid is pet, newSid is char)
//	type4 char-bag→pet (sid is char, newSid is pet)
//
// The slot that is moved to must be open, and a pet cannot hold two gems of the same property.
package soul

import (
	"context"
	"sort"
)

func sortedTempIndexes(bag map[int]int) []int {
	idxs := make([]int, 0, len(bag))
	for idx := range bag {
		idxs = append(idxs, idx)
	}
	sort.Ints(idxs)
	return idxs
}

func isPetWire(id int) bool { return id > petSoulWireOffset }

func stripPetWire(id int) int {
	if id > petSoulWireOffset {
		return id - petSoulWireOffset
	}
	return id
}

func swapResult(sid, newSid, swapType int) map[string]any {
	return map[string]any{"f": 1, "sid": sid, "newSid": newSid, "type": swapType}
}

func (s *Service) MoveSoul(ctx context.Context, charID, petID int64, sid, newSid int) (map[string]any, error) {
	from, to := stripPetWire(sid), stripPetWire(newSid)
	if (isPetWire(sid) || isPetWire(newSid)) && petID <= 0 {
		return swapFail(), nil
	}
	switch {
	case !isPetWire(sid) && !isPetWire(newSid):
		return s.swapInBag(ctx, charID, from, to)
	case isPetWire(sid) && isPetWire(newSid):
		return s.swapInPet(ctx, charID, petID, from, to)
	default:
		return s.swapBagAndPet(ctx, charID, petID, sid, newSid)
	}
}

func (s *Service) swapInBag(ctx context.Context, charID int64, from, to int) (map[string]any, error) {
	state, err := s.loadCharState(ctx, charID)
	if err != nil {
		return nil, err
	}
	if _, ok := state.Slots[from]; !ok {
		return nil, ErrSlotEmpty
	}
	if !state.slotOpen(to) {
		return nil, ErrBagSlotLocked
	}
	swapSlots(state.Slots, from, to)
	if err := s.saveCharState(ctx, charID, state); err != nil {
		return nil, err
	}
	return swapResult(from, to, 1), nil
}

func (s *Service) swapInPet(ctx context.Context, charID, petID int64, from, to int) (map[string]any, error) {
	state, err := s.ownedPetState(ctx, charID, petID)
	if err != nil {
		return nil, err
	}
	if _, ok := state.Slots[from]; !ok {
		return nil, ErrSlotEmpty
	}
	if !state.slotOpen(to) {
		return nil, ErrPetSlotLocked
	}
	swapSlots(state.Slots, from, to)
	if err := s.savePetState(ctx, petID, state); err != nil {
		return nil, err
	}
	return swapResult(from+petSoulWireOffset, to+petSoulWireOffset, 2), nil
}

func (s *Service) swapBagAndPet(ctx context.Context, charID, petID int64, sid, newSid int) (map[string]any, error) {
	petState, err := s.ownedPetState(ctx, charID, petID)
	if err != nil {
		return nil, err
	}
	charState, err := s.loadCharState(ctx, charID)
	if err != nil {
		return nil, err
	}
	swapType, petSlot, bagSlot := 4, stripPetWire(newSid), sid
	source, target := charState.Slots[bagSlot], petState.slotOpen(petSlot)
	closed := ErrPetSlotLocked
	if isPetWire(sid) {
		swapType, petSlot, bagSlot = 3, stripPetWire(sid), newSid
		source, target = petState.Slots[petSlot], charState.slotOpen(bagSlot)
		closed = ErrBagSlotLocked
	}
	if source.Sid <= 0 {
		return nil, ErrSlotEmpty
	}
	if !target {
		return nil, closed
	}
	swapAcross(petState.Slots, petSlot, charState.Slots, bagSlot)
	if s.sameKindInlaid(petState.Slots, petSlot) {
		return swapFail(), nil
	}
	if err := s.savePetState(ctx, petID, petState); err != nil {
		return nil, err
	}
	if err := s.saveCharState(ctx, charID, charState); err != nil {
		return nil, err
	}
	return swapResult(sid, newSid, swapType), nil
}

func swapFail() map[string]any { return map[string]any{"f": 0} }

func swapSlots(slots map[int]SoulSlot, a, b int) {
	swapAcross(slots, a, slots, b)
}

func swapAcross(left map[int]SoulSlot, a int, right map[int]SoulSlot, b int) {
	av, aok := left[a]
	bv, bok := right[b]
	if bok {
		left[a] = bv
	} else {
		delete(left, a)
	}
	if aok {
		right[b] = av
	} else {
		delete(right, b)
	}
}
