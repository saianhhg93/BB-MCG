// Open-sourced by BaoLT

// PRS divine-form operations: activate forms, equip/cancel active form, and prune expired forms.
package prs

import (
	"context"
	"errors"
	"time"
)

var ErrInsufficientItems = errors.New("prs: không đủ vật phẩm")

var ErrNotActivated = errors.New("prs: hình dạng chưa kích hoạt")

func (s *Service) ActiveShow(ctx context.Context, charID int64, showID int) (map[string]interface{}, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.gameData == nil {
		return nil, ErrUnknownShow
	}
	tpl := s.gameData.GetPrsShow(showID)
	if tpl == nil {
		return nil, ErrUnknownShow
	}
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	if state.hasActivated(showID) {
		return nil, ErrAlreadyActivated
	}

	needChipID := int(tpl.NeedChipID)
	needNum := int(tpl.NeedNum)
	if needNum > 0 {
		if !consumeChips(state.ChipBag, needChipID, needNum) {
			return nil, ErrInsufficientChips
		}
	}

	if tpl.LimitType > 0 && tpl.LimitTime > 0 {
		state.ActLimitObj[showID] = time.Now().UnixMilli() + int64(tpl.LimitTime)*60000
	} else {
		state.ActArr[state.nextActArrIndex()] = showID
	}

	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, err
	}
	return state.toWire(), nil
}

func (s *Service) ActiveShowSpe(ctx context.Context, charID int64, showID int) (map[string]interface{}, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.gameData == nil {
		return nil, ErrUnknownShow
	}
	tpl := s.gameData.GetPrsShow(showID)
	if tpl == nil {
		return nil, ErrUnknownShow
	}
	if int(tpl.Tab) != 1 {
		return nil, ErrUnknownShow
	}
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	if state.hasActivated(showID) {
		return nil, ErrAlreadyActivated
	}
	if s.itemConsumer != nil {
		ok, err := s.itemConsumer.ConsumeItemsByTemplateID(ctx, charID, int(tpl.NeedChipID), int(tpl.NeedNum))
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, ErrInsufficientItems
		}
	}
	nowMs := time.Now().UnixMilli()
	state.ActLimitObj[showID] = nowMs + int64(tpl.LimitTime)*60000
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, err
	}
	return state.toWire(), nil
}

func (s *Service) ReplaceShow(ctx context.Context, charID int64, showID int) (*State, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, 0, err
	}
	if !state.hasActivated(showID) {
		return nil, 0, ErrNotActivated
	}
	state.UseSid = showID
	state.UseID = showID
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, 0, err
	}
	return state, showID, nil
}

func (s *Service) CancelShow(ctx context.Context, charID int64) (*State, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, 0, err
	}
	state.UseSid = 0
	state.UseID = 0
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, 0, err
	}
	return state, 0, nil
}

func (s *Service) UpdateActiveShow(ctx context.Context, charID int64, expiredShowIDs []int) (*State, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(expiredShowIDs) == 0 {
		return nil, false, nil
	}
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, false, err
	}
	changed := false
	for _, showID := range expiredShowIDs {
		if _, ok := state.ActLimitObj[showID]; ok {
			delete(state.ActLimitObj, showID)
			changed = true
		}
		if state.UseSid == showID {
			state.UseSid = 0
			state.UseID = 0
			changed = true
		}
	}
	if !changed {
		return state, false, nil
	}
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, false, err
	}
	return state, true, nil
}
