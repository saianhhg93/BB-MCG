// Open-sourced by BaoLT

// Hoán đổi: the look of the guarding fairy, under feature_key='fairy_skin'.
//
//	getFairyResAndList    -> {actFairy, actFairyList}
//	setFairyRes(tid,type) type 2 wears the look, type 1 takes it off -> {type, tid}
//	setFairyResList(tid)  unlocks a look for 550 gold or for its item -> {actFairy, actFairyList}
//
// Both clients let a player wear the look of every fairy in the roster as well as the unlocked ones, and so does the
// server. The exchange only changes the model: it never touches the level, growth or skills of a fairy.
package fairy

import (
	"context"

	domainitem "mcgame-server/internal/domain/item"
)

type SetResResult struct {
	Type int
	Tid  int
}

type SkinUnlock struct {
	State    map[string]interface{}
	Gold     int64
	GoldLeft int64
	Changed  []*domainitem.Item
}

func (s *Service) GetResAndList(ctx context.Context, charID int64) (map[string]interface{}, error) {
	skin, err := s.loadSkinState(ctx, charID)
	if err != nil {
		return nil, err
	}
	return skin.toWire(), nil
}

func (s *Service) ownsLook(ctx context.Context, charID int64, skin *SkinState, tid int) (bool, error) {
	if skin.has(tid) {
		return true, nil
	}
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return false, err
	}
	for _, f := range state.Fairies {
		if f != nil && f.Tid == tid {
			return true, nil
		}
	}
	return false, nil
}

func (s *Service) SetRes(ctx context.Context, charID int64, tid, resType int) (*SetResResult, error) {
	defer s.lock(charID)()
	skin, err := s.loadSkinState(ctx, charID)
	if err != nil {
		return nil, err
	}
	owned, err := s.ownsLook(ctx, charID, skin, tid)
	if err != nil {
		return nil, err
	}
	if resType == SetFairyResShow {
		if !owned {
			return nil, ErrSkinNotOwned
		}
		skin.ActFairy = tid
	} else {
		resType = SetFairyResHide
		if skin.ActFairy != tid {
			return nil, ErrSkinNotOwned
		}
		skin.ActFairy = 0
	}
	if err := s.saveSkinState(ctx, charID, skin); err != nil {
		return nil, err
	}
	return &SetResResult{Type: resType, Tid: tid}, nil
}

func (s *Service) SetResList(ctx context.Context, charID int64, tid int) (*SkinUnlock, error) {
	defer s.lock(charID)()
	if skinNotOnSale[tid] || s.gameData == nil || s.gameData.GetFairyTempalte(tid) == nil {
		return nil, ErrSkinNotOnSale
	}
	skin, err := s.loadSkinState(ctx, charID)
	if err != nil {
		return nil, err
	}
	if owned, err := s.ownsLook(ctx, charID, skin, tid); err != nil || owned {
		if err == nil {
			err = ErrSkinOwned
		}
		return nil, err
	}
	unlock := &SkinUnlock{}
	if itemID := skinItemCost[tid]; itemID > 0 {
		changes, err := s.items.ConsumeCarriedItemsByTemplateID(ctx, charID, itemID, 1)
		if err != nil {
			return nil, ErrItemNotFound
		}
		unlock.Changed = changedItems(changes)
	} else {
		char, err := s.loadChar(ctx, charID)
		if err != nil {
			return nil, err
		}
		if err := deductGold(char, SkinUnlockGoldCost); err != nil {
			return nil, err
		}
		if err := s.charRepo.Update(ctx, char); err != nil {
			return nil, err
		}
		unlock.Gold, unlock.GoldLeft = SkinUnlockGoldCost, char.Gold
	}
	skin.add(tid)
	if err := s.saveSkinState(ctx, charID, skin); err != nil {
		return nil, err
	}
	unlock.State = skin.toWire()
	return unlock, nil
}
