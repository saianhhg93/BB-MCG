// Open-sourced by BaoLT

// Pet Talent stone inlay + fuse operations (push-style; service returns the push
// payload, handler emits the named CallBack):
//
//	FillTalentStone     -> onFillOrTakeTalentStone  {bag, pan}  (bag stone -> inTal socket)
//	TakeOffTalentStone  -> onFillOrTakeTalentStone  {bag, pan}  (inTal socket -> bag stone)
//	MoveStoneBagToBag   -> onMoveStoneBagToBag      {a, d}      (bag<->bag move/merge)
//	UpTalentStone       -> onUpTalentStone          {a, d}      (fuse 5 -> 1, lv+1)
//
// Stone sockets are slot indices 10/11. A socket must be upgraded to at least lv 1 through
// upTalentSlotLv first; it takes stones up to its own level and page, and its unlock
// gate is slots 1-4 summing 20 levels (socket 10) or slots 1-9 summing 35 (socket 11).
// Fuse: 5 stones of one page and one level yield one lv+1 stone whose line is a
// uniform draw over the lv+1 pool of that page (see reroll.go). The optional
// direction talisman (item 4181, qty by source lv {1:1,2:3,3:15,4:50}) keeps the line
// of the first stone instead.
package pettalent

import (
	"context"

	appitem "mcgame-server/internal/application/item"
)

func (s *Service) FillTalentStone(ctx context.Context, charID int64, fromBagSid, toSlotSid, giid int) (map[string]interface{}, error) {
	defer s.lockCharacter(charID)()
	idx := slotIndexOf(toSlotSid)
	if idx < minStoneSlot || idx > maxStoneSlot {
		return nil, ErrNotStoneSlot
	}
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	entry, ok := state.Bag[fromBagSid]
	if !ok || entry.T != giid || entry.N < 1 {
		return nil, ErrBagEntryMissing
	}
	if _, occupied := state.InTal[toSlotSid]; occupied {
		return nil, ErrSlotOccupied
	}
	if err := s.checkSocketUnlock(state, toSlotSid); err != nil {
		return nil, err
	}
	if err := s.checkSocketAccepts(state, toSlotSid, giid); err != nil {
		return nil, err
	}

	bag := newDelta()
	s.reduceBag(state, bag, fromBagSid, 1)
	state.InTal[toSlotSid] = giid
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, err
	}
	return fillTakePayload(bag, toSlotSid, giid, true), nil
}

func (s *Service) TakeOffTalentStone(ctx context.Context, charID int64, fromSlotSid, toBagSid, giid int) (map[string]interface{}, error) {
	defer s.lockCharacter(charID)()
	idx := slotIndexOf(fromSlotSid)
	if idx < minStoneSlot || idx > maxStoneSlot {
		return nil, ErrNotStoneSlot
	}
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	stoneTid, ok := state.InTal[fromSlotSid]
	if !ok || stoneTid <= 0 {
		return nil, ErrSlotEmpty
	}
	if giid > 0 && giid != stoneTid {
		return nil, ErrStoneMismatch
	}

	bag := newDelta()
	if toBagSid > 0 && toBagSid <= maxBagSlot {
		if err := s.addStoneAtSlot(state, bag, toBagSid, stoneTid, 1); err != nil {
			return nil, err
		}
	} else if err := s.addStone(state, bag, stoneTid, 1); err != nil {
		return nil, err
	}
	delete(state.InTal, fromSlotSid)
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, err
	}
	return fillTakePayload(bag, fromSlotSid, stoneTid, false), nil
}

func (s *Service) MoveStoneBagToBag(ctx context.Context, charID int64, fromSid, toSid int) (map[string]interface{}, error) {
	defer s.lockCharacter(charID)()
	if fromSid == toSid || toSid < 1 || toSid > maxBagSlot {
		return nil, ErrStoneMismatch
	}
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	src, ok := state.Bag[fromSid]
	if !ok {
		return nil, ErrBagEntryMissing
	}
	d := newDelta()
	dst, occupied := state.Bag[toSid]
	switch {
	case !occupied:
		delete(state.Bag, fromSid)
		state.Bag[toSid] = src
		d.del[fromSid] = 0
		d.add[toSid] = src
	case dst.T == src.T:
		dst.N += src.N
		delete(state.Bag, fromSid)
		state.Bag[toSid] = dst
		d.del[fromSid] = 0
		d.add[toSid] = dst
	default:
		state.Bag[fromSid] = dst
		state.Bag[toSid] = src
		d.add[fromSid] = dst
		d.add[toSid] = src
	}
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, err
	}
	return d.toMap(), nil
}

func (s *Service) UpTalentStone(ctx context.Context, charID int64, csids, giids string, useDirectionItem bool) (map[string]interface{}, []appitem.InventoryChange, error) {
	defer s.lockCharacter(charID)()
	cids := parsePipeInts(csids)
	gids := parsePipeInts(giids)
	if len(cids) != fuseSourceCount || len(gids) != fuseSourceCount {
		return nil, nil, ErrStoneMismatch
	}
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, nil, err
	}

	need := map[int]int{}
	srcLv := -1
	srcPage := -1
	for i, slot := range cids {
		need[slot]++
		rec := s.gameData.GetPetTalent(gids[i])
		if !isStoneRecord(rec) {
			return nil, nil, ErrStoneMismatch
		}
		if entry, ok := state.Bag[slot]; !ok || entry.T != gids[i] {
			return nil, nil, ErrBagEntryMissing
		}
		if srcLv == -1 {
			srcLv = int(rec.Lv)
			srcPage = pageOf(int(rec.Sid))
		} else if int(rec.Lv) != srcLv || pageOf(int(rec.Sid)) != srcPage {
			return nil, nil, ErrStoneMismatch
		}
	}
	if srcLv >= maxSlotLevel {
		return nil, nil, ErrMaxSlotLevel
	}
	for slot, want := range need {
		entry, ok := state.Bag[slot]
		if !ok || entry.N < want {
			return nil, nil, ErrBagEntryMissing
		}
	}

	result := s.pickFuseResult(gids[0], srcLv)
	if useDirectionItem {
		result = s.fuseDeterministic(gids[0], srcLv)
	}
	if result == nil || int(result.Lv) != srcLv+1 {
		return nil, nil, ErrStoneMismatch
	}

	d := newDelta()
	for slot, want := range need {
		s.reduceBag(state, d, slot, want)
	}
	if err := s.addStone(state, d, int(result.ID), 1); err != nil {
		return nil, nil, err
	}
	var used []appitem.InventoryChange
	if useDirectionItem {
		if used, err = s.consumeDirectionItem(ctx, charID, srcLv); err != nil {
			return nil, nil, err
		}
	}
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, nil, err
	}
	return d.toMap(), used, nil
}

func (s *Service) checkSocketUnlock(state *State, socketSid int) error {
	page := pageOf(socketSid)
	if page < 1 {
		return ErrInvalidSlot
	}
	gate, last := 0, 0
	switch slotIndexOf(socketSid) {
	case minStoneSlot:
		gate, last = slot10LevelGate, slot10GateLastSlot
	case maxStoneSlot:
		gate, last = slot11LevelGate, maxFixedSlot
	default:
		return nil
	}
	total := 0
	for i := minSlotIndex; i <= last; i++ {
		total += s.talentLevel(state.Tal[page*sidPageMul+i])
	}
	if total < gate {
		return ErrSlotLocked
	}
	return nil
}

func (s *Service) checkSocketAccepts(state *State, socketSid, stoneTid int) error {
	stone := s.gameData.GetPetTalent(stoneTid)
	if !isStoneRecord(stone) {
		return ErrStoneMismatch
	}
	level := s.talentLevel(state.Tal[socketSid])
	if level < 1 {
		return ErrSlotLocked
	}
	if int(stone.Lv) > level {
		return ErrStoneLevelTooHigh
	}
	if pageOf(int(stone.Sid)) > pageOf(socketSid) {
		return ErrStonePageTooHigh
	}
	return nil
}

func (s *Service) consumeDirectionItem(ctx context.Context, charID int64, srcLv int) ([]appitem.InventoryChange, error) {
	qty := directionItemQty[srcLv]
	if qty <= 0 {
		return nil, ErrMaxSlotLevel
	}
	have, err := s.items.CountCarriedItemsByTemplateID(ctx, charID, directionItemID)
	if err != nil {
		return nil, err
	}
	if have < qty {
		return nil, ErrItemMissing
	}
	return s.items.ConsumeCarriedItemsByTemplateID(ctx, charID, directionItemID, qty)
}

func fillTakePayload(bag *delta, socketSid, tid int, fill bool) map[string]interface{} {
	panAdd := map[string]interface{}{}
	panDel := map[string]interface{}{}
	if fill {
		panAdd[itoa(socketSid)] = map[string]interface{}{"tid": tid}
	} else {
		panDel[itoa(socketSid)] = map[string]interface{}{"t": tid}
	}
	return map[string]interface{}{
		"bag": bag.toMap(),
		"pan": map[string]interface{}{"a": panAdd, "d": panDel},
	}
}
