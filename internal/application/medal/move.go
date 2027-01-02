// Medal (Ấn Chương) slot movement rules: equip, unequip, swap, bag stack/swap, and auto-engrave recomputation.
package medal

import (
	"context"

	domainmedal "mcgame-server/internal/domain/medal"
)

type MoveResult struct {
	Type        int
	JoinTid     int
	PetJoinTid  int
	Del         int
	HasDel      bool
	ChangedPA   map[int]BagEntry
	ChangedBA   map[int]BagEntry
	PetChanged  bool
	CharChanged bool
}

func (s *Service) MoveMedal(ctx context.Context, charID int64, fromSid, toSid int) (*MoveResult, error) {
	if fromSid <= 0 || toSid <= 0 || fromSid == toSid {
		return nil, ErrInvalidArgs
	}
	if domainmedal.IsEngraveSlot(fromSid) || domainmedal.IsEngraveSlot(toSid) {
		return nil, ErrWrongSlot
	}
	if (!isInventory(fromSid) && !isEquipSlot(fromSid)) || (!isInventory(toSid) && !isEquipSlot(toSid)) {
		return nil, ErrInvalidArgs
	}
	defer s.lockChar(charID)()
	state, _, err := s.loadNormalizedState(ctx, charID)
	if err != nil {
		return nil, err
	}
	src, ok := state.Bag[fromSid]
	if !ok {
		return nil, ErrSlotEmpty
	}

	res := &MoveResult{
		Type:      moveTypeForPair(fromSid, toSid),
		ChangedPA: map[int]BagEntry{},
		ChangedBA: map[int]BagEntry{},
	}

	switch {
	case isEquipSlot(fromSid) && isEquipSlot(toSid):
		return nil, ErrWrongSlot
	case isInventory(fromSid) && isEquipSlot(toSid):
		if err := s.equipFromBag(ctx, charID, state, fromSid, toSid, src, res); err != nil {
			return nil, err
		}
	case isEquipSlot(fromSid) && isInventory(toSid):
		if err := s.unequipToBag(ctx, charID, state, fromSid, toSid, src, res); err != nil {
			return nil, err
		}
	case isInventory(fromSid) && isInventory(toSid):
		moveWithinBag(state, fromSid, toSid, src, res)
	}

	domainmedal.NormalizeState(state, s.gameData)
	res.JoinTid = state.CharBuffT
	res.PetJoinTid = state.PetBuffT
	res.PetChanged = isPetEquip(fromSid) || isPetEquip(toSid)
	res.CharChanged = isCharEquip(fromSid) || isCharEquip(toSid)

	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, err
	}
	return res, nil
}

func (s *Service) equipFromBag(ctx context.Context, charID int64, state *State, fromSid, toSid int, src BagEntry, res *MoveResult) error {
	if s.gameData == nil {
		return ErrUnknownMedal
	}
	srcTpl := s.gameData.GetMedal(src.T)
	if srcTpl == nil {
		return ErrUnknownMedal
	}
	if int(srcTpl.Sid) != toSid {
		return ErrWrongSlot
	}
	charLevel, err := s.characterLevel(ctx, charID)
	if err != nil {
		return err
	}
	if charLevel >= 0 && charLevel < int(srcTpl.Clevel) {
		return ErrLevelTooLow
	}

	dst, hasDst := state.Bag[toSid]
	if hasDst && dst.T == src.T {
		res.ChangedPA[toSid] = dst
		res.ChangedBA[fromSid] = src
		return nil
	}
	if hasDst && src.N > 1 && state.FindInventoryStackSlot(dst.T) == 0 && state.FirstFreeInventorySlot() == 0 {
		return ErrBagFull
	}

	if src.N == 1 {
		delete(state.Bag, fromSid)
	} else {
		src.N--
		state.Bag[fromSid] = src
	}

	equipped := BagEntry{I: toSid, T: src.T, N: 1}
	state.Bag[toSid] = equipped
	res.ChangedPA[toSid] = equipped

	if hasDst {
		placeReturnedEquip(state, fromSid, dst, res)
	}

	if rem, ok := state.Bag[fromSid]; ok {
		res.ChangedBA[fromSid] = rem
	} else {
		res.Del = fromSid
		res.HasDel = true
	}
	return nil
}

func (s *Service) unequipToBag(ctx context.Context, charID int64, state *State, fromSid, toSid int, src BagEntry, res *MoveResult) error {
	dst, hasDst := state.Bag[toSid]
	if !hasDst {
		delete(state.Bag, fromSid)
		src.I = toSid
		state.Bag[toSid] = src
		res.Del = fromSid
		res.HasDel = true
		res.ChangedBA[toSid] = src
		return nil
	}
	if dst.T == src.T {
		delete(state.Bag, fromSid)
		dst.N += src.N
		state.Bag[toSid] = dst
		res.Del = fromSid
		res.HasDel = true
		res.ChangedBA[toSid] = dst
		return nil
	}

	canSwap := false
	if s.gameData != nil {
		if dstTpl := s.gameData.GetMedal(dst.T); dstTpl != nil && int(dstTpl.Sid) == fromSid {
			charLevel, err := s.characterLevel(ctx, charID)
			if err != nil {
				return err
			}
			if charLevel < 0 || charLevel >= int(dstTpl.Clevel) {
				canSwap = true
			}
		}
	}

	if canSwap {
		if dst.N > 1 && state.FindInventoryStackSlot(src.T) == 0 && state.FirstFreeInventorySlot() == 0 {
			return ErrBagFull
		}
		if dst.N == 1 {
			delete(state.Bag, toSid)
		} else {
			dst.N--
			state.Bag[toSid] = dst
		}
		equipped := BagEntry{I: fromSid, T: dst.T, N: 1}
		state.Bag[fromSid] = equipped
		res.ChangedPA[fromSid] = equipped

		placeReturnedEquip(state, toSid, src, res)

		if rem, ok := state.Bag[toSid]; ok {
			res.ChangedBA[toSid] = rem
		} else {
			res.Del = toSid
			res.HasDel = true
		}
		return nil
	}

	freeSlot := state.FirstFreeInventorySlot()
	if freeSlot == 0 {
		return ErrBagFull
	}
	delete(state.Bag, fromSid)
	src.I = freeSlot
	state.Bag[freeSlot] = src
	res.Del = fromSid
	res.HasDel = true
	res.ChangedBA[freeSlot] = src
	return nil
}

func placeReturnedEquip(state *State, preferredSlot int, returned BagEntry, res *MoveResult) {
	if stackSlot := state.FindInventoryStackSlot(returned.T); stackSlot > 0 {
		e := state.Bag[stackSlot]
		e.N += returned.N
		state.Bag[stackSlot] = e
		res.ChangedBA[stackSlot] = e
		return
	}
	if _, occupied := state.Bag[preferredSlot]; !occupied {
		returned.I = preferredSlot
		state.Bag[preferredSlot] = returned
		res.ChangedBA[preferredSlot] = returned
		return
	}
	freeSlot := state.FirstFreeInventorySlot()
	returned.I = freeSlot
	state.Bag[freeSlot] = returned
	res.ChangedBA[freeSlot] = returned
}

func moveWithinBag(state *State, fromSid, toSid int, src BagEntry, res *MoveResult) {
	dst, hasDst := state.Bag[toSid]
	if !hasDst {
		delete(state.Bag, fromSid)
		src.I = toSid
		state.Bag[toSid] = src
		res.Del = fromSid
		res.HasDel = true
		res.ChangedBA[toSid] = src
		return
	}
	if dst.T == src.T {
		delete(state.Bag, fromSid)
		dst.N += src.N
		state.Bag[toSid] = dst
		res.Del = fromSid
		res.HasDel = true
		res.ChangedBA[toSid] = dst
		return
	}
	src.I = toSid
	dst.I = fromSid
	state.Bag[toSid] = src
	state.Bag[fromSid] = dst
	res.ChangedBA[fromSid] = dst
	res.ChangedBA[toSid] = src
}

func moveTypeForPair(fromSid, toSid int) int {
	if isPetEquip(fromSid) || isPetEquip(toSid) {
		return moveTypePet
	}
	return moveTypeChar
}

func moveTypeForSlot(sid int) int {
	if isPetEquip(sid) {
		return moveTypePet
	}
	return moveTypeChar
}
