// Weekly tower reset: 999 gold sends the climb back to floor 1. Gold and the reset are taken together or not at all.
//
// The highest floor ever reached is kept by the tower record, so cultivation rewards are not lost.
package instance

import (
	"context"
	"errors"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
)

const hmtResetGoldCost = int64(999)

type TowerRecords interface {
	BestFloor(ctx context.Context, charID int64) (int, error)
	Climbing(charID int64) bool
	Reset(ctx context.Context, charID int64) (undo func(context.Context) error, ok bool, err error)
}

func (s *Service) SetTowerRecords(t TowerRecords) {
	s.tower = t
}

type HMTResetResult struct {
	OK      bool
	Gold    int64
	Message string
}

func refuseReset(message string) HMTResetResult {
	return HMTResetResult{Message: message}
}

func (s *Service) hmtState(ctx context.Context, charID int64) (map[string]interface{}, error) {
	if s.featureRepo == nil {
		return nil, errors.New("feature store is missing")
	}
	states, err := s.featureRepo.ListCharacterFeatureStates(ctx, charID)
	if err != nil {
		return nil, err
	}
	for _, st := range states {
		if st != nil && st.FeatureKey == domainfeature.FeatureHMTXLS {
			return st.State, nil
		}
	}
	return map[string]interface{}{}, nil
}

func (s *Service) ResetHMTProgress(ctx context.Context, charID int64) (HMTResetResult, error) {
	if !HMTResetOpen() || s.tower == nil || s.charRepo == nil || charID <= 0 {
		return refuseReset(FeatureNotOpenMessage), nil
	}
	if s.itemSvc != nil {
		defer s.itemSvc.LockCharacter(charID)()
	}
	st, err := s.hmtState(ctx, charID)
	if err != nil {
		return refuseReset("Không thể kiểm tra phòng tu luyện, vui lòng thử lại."), err
	}
	switch {
	case s.tower.Climbing(charID):
		return refuseReset("Hãy rời Ảo Ma Tháp trước khi tái thiết lập."), nil
	case readIntFromMap(st, "roomType", hmtRoomNone) != hmtRoomNone:
		return refuseReset("Hãy rời Phòng Tu Luyện trước khi tái thiết lập."), nil
	case readBoolFromMap(st, "hasAward"):
		return refuseReset("Hãy nhận phần thưởng tu luyện trước khi tái thiết lập."), nil
	}
	found, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || found == nil {
		return refuseReset("Không tìm thấy nhân vật."), err
	}
	char := found.Clone()
	if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyGold, hmtResetGoldCost); err != nil {
		return refuseReset("Không đủ vàng, cần 999 vàng."), nil
	}
	undo, ok, err := s.tower.Reset(ctx, charID)
	if err != nil {
		return refuseReset("Không thể tái thiết lập, vui lòng thử lại."), err
	}
	if !ok {
		return refuseReset("Tuần này bạn đã tái thiết lập, hoặc chưa vượt tầng nào."), nil
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return refuseReset("Không thể trừ vàng, tiến độ được giữ nguyên."), errors.Join(err, undo(ctx))
	}
	return HMTResetResult{OK: true, Gold: char.Gold, Message: "Đã đặt lại tiến độ Ảo Ma Tháp. Lần vào tới bắt đầu từ tầng 1."}, nil
}
