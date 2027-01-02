// Medal (Ấn Chương) upgrade and break operations: upMedal and breakMedal.
// Enforces next-level character level requirement (clevel) and recomputes active
// engraves whenever an equipped slot is modified.
package medal

import (
	"context"

	domainmedal "mcgame-server/internal/domain/medal"
)

const rareBreakQuality = 4

type OpResult struct {
	MedalExp  int
	Del       int
	HasDel    bool
	BA        map[int]BagEntry
	EquipMove *MoveResult
}

type medalView struct {
	basicTid float64
	sid      float64
	clevel   float64
	level    float64
	upExp    float64
	exp      float64
	q        float64
}

func (s *Service) medal(tid int) *medalView {
	if s.gameData == nil || tid <= 0 {
		return nil
	}
	tpl := s.gameData.GetMedal(tid)
	if tpl == nil {
		return nil
	}
	return &medalView{
		basicTid: tpl.BasicTid,
		sid:      tpl.Sid,
		clevel:   tpl.Clevel,
		level:    tpl.Level,
		upExp:    tpl.UpExp,
		exp:      tpl.Exp,
		q:        tpl.Q,
	}
}

func (s *Service) nextLevelID(tid int) (int, *medalView, bool) {
	cur := s.medal(tid)
	if cur == nil {
		return 0, nil, false
	}
	next := s.medal(tid + 1)
	if next == nil {
		return 0, nil, false
	}
	if next.basicTid == cur.basicTid && int(next.sid) == int(cur.sid) && int(next.level) == int(cur.level)+1 {
		return tid + 1, next, true
	}
	return 0, nil, false
}

func (s *Service) UpMedal(ctx context.Context, charID int64, index int) (*OpResult, error) {
	if !isInventory(index) && !isEquipSlot(index) {
		return nil, ErrInvalidArgs
	}
	defer s.lockChar(charID)()
	state, _, err := s.loadNormalizedState(ctx, charID)
	if err != nil {
		return nil, err
	}
	entry, ok := state.Bag[index]
	if !ok {
		return nil, ErrSlotEmpty
	}
	tpl := s.medal(entry.T)
	if tpl == nil {
		return nil, ErrUnknownMedal
	}
	nextID, nextTpl, ok := s.nextLevelID(entry.T)
	if !ok {
		return nil, ErrMaxLevel
	}
	charLevel, err := s.characterLevel(ctx, charID)
	if err != nil {
		return nil, err
	}
	if charLevel >= 0 && charLevel < int(nextTpl.clevel) {
		return nil, ErrUpLevelTooLow
	}
	upExp := int(tpl.upExp)
	if state.Exp < upExp {
		return nil, ErrInsufficient
	}

	if isEquipSlot(index) {
		state.Exp -= upExp
		entry.T = nextID
		state.Bag[index] = entry
		domainmedal.NormalizeState(state, s.gameData)
		equipMove := &MoveResult{
			Type:        moveTypeForSlot(index),
			JoinTid:     state.CharBuffT,
			PetJoinTid:  state.PetBuffT,
			ChangedPA:   map[int]BagEntry{index: entry},
			ChangedBA:   map[int]BagEntry{},
			PetChanged:  isPetEquip(index),
			CharChanged: isCharEquip(index),
		}
		if err := s.saveState(ctx, charID, state); err != nil {
			return nil, err
		}
		return &OpResult{
			MedalExp:  state.Exp,
			BA:        map[int]BagEntry{index: entry},
			EquipMove: equipMove,
		}, nil
	}

	res := &OpResult{BA: map[int]BagEntry{}}
	stackSlot := state.FindInventoryStackSlot(nextID)
	if entry.N > 1 {
		targetSlot := stackSlot
		if targetSlot == 0 {
			targetSlot = state.FirstFreeInventorySlot()
			if targetSlot == 0 {
				return nil, ErrBagFull
			}
		}
		state.Exp -= upExp
		entry.N--
		state.Bag[index] = entry
		res.BA[index] = entry
		if stackSlot > 0 {
			dst := state.Bag[targetSlot]
			dst.N++
			state.Bag[targetSlot] = dst
			res.BA[targetSlot] = dst
		} else {
			created := BagEntry{I: targetSlot, T: nextID, N: 1}
			state.Bag[targetSlot] = created
			res.BA[targetSlot] = created
		}
	} else {
		state.Exp -= upExp
		if stackSlot > 0 {
			delete(state.Bag, index)
			dst := state.Bag[stackSlot]
			dst.N++
			state.Bag[stackSlot] = dst
			res.BA[stackSlot] = dst
			res.Del = index
			res.HasDel = true
		} else {
			entry.T = nextID
			state.Bag[index] = entry
			res.BA[index] = entry
		}
	}

	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, err
	}
	res.MedalExp = state.Exp
	return res, nil
}

func (s *Service) BreakMedal(ctx context.Context, charID int64, index, count, breakType int) (*OpResult, error) {
	if index <= 0 || count <= 0 {
		return nil, ErrInvalidArgs
	}
	defer s.lockChar(charID)()
	state, _, err := s.loadNormalizedState(ctx, charID)
	if err != nil {
		return nil, err
	}
	entry, ok := state.Bag[index]
	if !ok {
		return nil, ErrSlotEmpty
	}
	tpl := s.medal(entry.T)
	if tpl == nil {
		return nil, ErrUnknownMedal
	}
	if int(tpl.q) >= rareBreakQuality {
		return nil, ErrRareProtected
	}
	if count > entry.N {
		count = entry.N
	}
	state.Exp += int(tpl.exp) * count

	res := &OpResult{BA: map[int]BagEntry{}}
	entry.N -= count
	if entry.N <= 0 {
		delete(state.Bag, index)
		res.Del = index
		res.HasDel = true
	} else {
		state.Bag[index] = entry
		res.BA[index] = entry
	}

	if isEquipSlot(index) {
		domainmedal.NormalizeState(state, s.gameData)
		em := &MoveResult{
			Type:        moveTypeForSlot(index),
			JoinTid:     state.CharBuffT,
			PetJoinTid:  state.PetBuffT,
			ChangedPA:   map[int]BagEntry{},
			ChangedBA:   map[int]BagEntry{},
			PetChanged:  isPetEquip(index),
			CharChanged: isCharEquip(index),
		}
		if res.HasDel {
			em.Del = index
			em.HasDel = true
		} else {
			em.ChangedPA[index] = entry
		}
		res.EquipMove = em
	}

	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, err
	}
	res.MedalExp = state.Exp
	return res, nil
}
