// Admin inspection and mutation entry points for Medal (Ấn Chương), sharing the same
// per-character lock and engrave normalization rules as player RPCs.
package medal

import (
	"context"
	"errors"
	"sort"

	domainmedal "mcgame-server/internal/domain/medal"
)

const (
	AdminMinMedalCount = 1
	AdminMaxMedalCount = 999
)

var ErrSlotChanged = errors.New("ô ấn chương đã thay đổi, vui lòng tải lại")

type AdminMedalEntry struct {
	Slot     int     `json:"slot"`
	MedalID  int     `json:"medalId"`
	Count    int     `json:"count"`
	Name     string  `json:"name"`
	Level    int     `json:"level"`
	Sid      int     `json:"sid"`
	Quality  int     `json:"quality"`
	PropType int     `json:"propType"`
	PropVal  float64 `json:"propVal"`
	Preflag  int     `json:"preflag"`
	IconCode int64   `json:"iconCode"`
}

type AdminEngraveInfo struct {
	MedalID  int     `json:"medalId"`
	Name     string  `json:"name"`
	Level    int     `json:"level"`
	PropType int     `json:"propType"`
	PropVal  float64 `json:"propVal"`
	Preflag  int     `json:"preflag"`
	IconCode int64   `json:"iconCode"`
}

type AdminSnapshot struct {
	MedalExp     int               `json:"medalExp"`
	Bag          []AdminMedalEntry `json:"bag"`
	PetEquipped  []AdminMedalEntry `json:"petEquipped"`
	CharEquipped []AdminMedalEntry `json:"charEquipped"`
	PetEngrave   *AdminEngraveInfo `json:"petEngrave"`
	CharEngrave  *AdminEngraveInfo `json:"charEngrave"`
}

type AdminRemoveResult struct {
	Slot        int         `json:"slot"`
	MedalID     int         `json:"medalId"`
	Removed     int         `json:"removed"`
	Remaining   int         `json:"remaining"`
	WasEquipped bool        `json:"wasEquipped"`
	Move        *MoveResult `json:"-"`
}

func (s *Service) GetAdminSnapshot(ctx context.Context, charID int64) (*AdminSnapshot, error) {
	defer s.lockChar(charID)()
	state, changed, err := s.loadNormalizedState(ctx, charID)
	if err != nil {
		return nil, err
	}
	if changed {
		if err := s.saveState(ctx, charID, state); err != nil {
			return nil, err
		}
	}

	snap := &AdminSnapshot{
		MedalExp:     state.Exp,
		Bag:          make([]AdminMedalEntry, 0),
		PetEquipped:  make([]AdminMedalEntry, 0, 5),
		CharEquipped: make([]AdminMedalEntry, 0, 5),
		PetEngrave:   s.engraveInfo(state.PetBuffT),
		CharEngrave:  s.engraveInfo(state.CharBuffT),
	}

	for slot, entry := range state.Bag {
		view := s.adminEntry(slot, entry)
		switch {
		case isPetEquip(slot):
			snap.PetEquipped = append(snap.PetEquipped, view)
		case isCharEquip(slot):
			snap.CharEquipped = append(snap.CharEquipped, view)
		case isInventory(slot):
			snap.Bag = append(snap.Bag, view)
		}
	}

	sort.Slice(snap.Bag, func(i, j int) bool { return snap.Bag[i].Slot < snap.Bag[j].Slot })
	sort.Slice(snap.PetEquipped, func(i, j int) bool { return snap.PetEquipped[i].Slot < snap.PetEquipped[j].Slot })
	sort.Slice(snap.CharEquipped, func(i, j int) bool { return snap.CharEquipped[i].Slot < snap.CharEquipped[j].Slot })
	return snap, nil
}

func (s *Service) AdminAddMedal(ctx context.Context, charID int64, medalID, count int) (int, int, error) {
	if count < AdminMinMedalCount || count > AdminMaxMedalCount {
		return 0, 0, ErrInvalidArgs
	}
	return s.AddMedalToBag(ctx, charID, medalID, count)
}

func (s *Service) AdminRemoveMedal(ctx context.Context, charID int64, slot, medalID, count int) (*AdminRemoveResult, error) {
	if (!isInventory(slot) && !isEquipSlot(slot)) || medalID <= 0 || count < AdminMinMedalCount {
		return nil, ErrInvalidArgs
	}
	defer s.lockChar(charID)()
	state, _, err := s.loadNormalizedState(ctx, charID)
	if err != nil {
		return nil, err
	}
	entry, ok := state.Bag[slot]
	if !ok || entry.T != medalID || count > entry.N {
		return nil, ErrSlotChanged
	}

	wasEquipped := isEquipSlot(slot)
	entry.N -= count
	remaining := entry.N
	if remaining <= 0 {
		delete(state.Bag, slot)
		remaining = 0
	} else {
		state.Bag[slot] = entry
	}

	domainmedal.NormalizeState(state, s.gameData)
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, err
	}

	moveRes := &MoveResult{
		Type:        moveTypeForSlot(slot),
		JoinTid:     state.CharBuffT,
		PetJoinTid:  state.PetBuffT,
		ChangedPA:   map[int]BagEntry{},
		ChangedBA:   map[int]BagEntry{},
		PetChanged:  isPetEquip(slot),
		CharChanged: isCharEquip(slot),
	}
	if remaining == 0 {
		moveRes.Del = slot
		moveRes.HasDel = true
	} else if isInventory(slot) {
		moveRes.ChangedBA[slot] = entry
	} else {
		moveRes.ChangedPA[slot] = entry
	}

	return &AdminRemoveResult{
		Slot:        slot,
		MedalID:     medalID,
		Removed:     count,
		Remaining:   remaining,
		WasEquipped: wasEquipped,
		Move:        moveRes,
	}, nil
}

func (s *Service) adminEntry(slot int, entry BagEntry) AdminMedalEntry {
	out := AdminMedalEntry{
		Slot:    slot,
		MedalID: entry.T,
		Count:   entry.N,
	}
	if s.gameData != nil {
		if tpl := s.gameData.GetMedal(entry.T); tpl != nil {
			out.Name = tpl.Name
			out.Level = int(tpl.Level)
			out.Sid = int(tpl.Sid)
			out.Quality = int(tpl.Q)
			out.PropType = int(tpl.PropType)
			out.PropVal = tpl.PropVal
			out.Preflag = int(tpl.Preflag)
			out.IconCode = int64(tpl.IconCode)
		}
	}
	return out
}

func (s *Service) engraveInfo(tid int) *AdminEngraveInfo {
	if tid <= 0 || s.gameData == nil {
		return nil
	}
	tpl := s.gameData.GetMedal(tid)
	if tpl == nil {
		return nil
	}
	return &AdminEngraveInfo{
		MedalID:  tid,
		Name:     tpl.Name,
		Level:    int(tpl.Level),
		PropType: int(tpl.PropType),
		PropVal:  tpl.PropVal,
		Preflag:  int(tpl.Preflag),
		IconCode: int64(tpl.IconCode),
	}
}
