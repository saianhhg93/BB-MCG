// DXD registration (300,000 silver) and entry; HMT rooms live in hmt_rooms.go, Đấu Trường Tu La in application/asura.
package instance

import (
	"context"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/pkg/gametime"
)

const (
	DXDRegisterSilver = 300000
	DXDMapID          = 59
	DXDEnterX         = 600
	DXDEnterY         = 600
)

func (s *Service) RegisterDXD(ctx context.Context, charID int64, accept bool) (*domainchar.Character, bool, string) {
	if !accept {
		return nil, true, ""
	}
	if s.charRepo == nil || charID <= 0 {
		return nil, false, "Không tìm thấy nhân vật."
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, false, "Không tìm thấy nhân vật."
	}
	st := s.loadFeatureMap(ctx, charID, domainfeature.FeatureDXD)
	today := gametime.DayKey(s.nowFn())
	if day, _ := st["registeredDay"].(string); day == today {
		return char, false, "Bạn đã đăng ký Đông Huyền Đạo hôm nay rồi."
	}
	if !deductSilverAuto(char, DXDRegisterSilver) {
		return char, false, "Cần 300.000 Bạc để đăng ký Đông Huyền Đạo."
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return char, false, "Không thể lưu dữ liệu đăng ký."
	}
	st["registeredDay"] = today
	s.saveFeatureMap(ctx, charID, domainfeature.FeatureDXD, st)
	return char, true, "Đăng ký Đông Huyền Đạo thành công."
}

func (s *Service) EnterDXD(ctx context.Context, charID int64) (bool, string) {
	if charID <= 0 {
		return false, "Không tìm thấy nhân vật."
	}
	st := s.loadFeatureMap(ctx, charID, domainfeature.FeatureDXD)
	today := gametime.DayKey(s.nowFn())
	if day, _ := st["registeredDay"].(string); day != today {
		return false, "Bạn chưa đăng ký Võ Đài Đông Huyền hôm nay."
	}
	s.MoveCharacterMap(ctx, charID, DXDMapID, DXDEnterX, DXDEnterY)
	return true, ""
}
