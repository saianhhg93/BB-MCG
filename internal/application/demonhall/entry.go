// Entries of Chu Ma Điện: five teams a day, one entry a day for each character, and no way back after leaving.
package demonhall

import (
	"context"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/activitytime"
	domain "mcgame-server/internal/domain/demonhall"

	"go.uber.org/zap"
)

const noteFailed = "Không thể xử lý yêu cầu, vui lòng thử lại."

func (s *Service) fail(what string, charID int64, err error) error {
	s.Logger.Error("demon hall: "+what, zap.Int64("char_id", charID), zap.Error(err))
	return appitem.Refusal(noteFailed)
}

func (s *Service) dayKey() string { return domain.DayAt(s.Now()).Key() }

func (s *Service) RegistrationRefusal() string {
	now := s.Now()
	if !domain.DayAt(now).Registering(now) {
		return activitytime.Text(activitytime.DemonHall, "Chu Ma Điện chỉ nhận đăng ký từ 13:00 đến 13:05 mỗi ngày.")
	}
	return ""
}

func (s *Service) Enter(ctx context.Context, charIDs []int64) (int, error) {
	if refusal := s.RegistrationRefusal(); refusal != "" {
		return 0, appitem.Refusal(refusal)
	}
	if len(charIDs) == 0 {
		return 0, appitem.Refusal(noteFailed)
	}
	team, err := s.Store.Enter(ctx, s.dayKey(), charIDs, domain.MaxTeams)
	switch {
	case err != nil:
		return 0, s.fail("team not entered", charIDs[0], err)
	case team == 0:
		return 0, appitem.Refusal("Hôm nay Chu Ma Điện đã đủ 5 nhóm, hãy quay lại vào ngày mai.")
	case team < 0:
		return 0, appitem.Refusal("Trong nhóm có người đã vào Chu Ma Điện hôm nay, mỗi người chỉ được vào 1 lần mỗi ngày.")
	}
	return team, nil
}

func (s *Service) Cancel(ctx context.Context, charID int64) {
	if err := s.Store.Cancel(context.WithoutCancel(ctx), s.dayKey(), charID); err != nil {
		s.Logger.Error("demon hall entry not taken back", zap.Int64("char_id", charID), zap.Error(err))
	}
}

func (s *Service) Leave(ctx context.Context, charID int64) error {
	return s.Store.Leave(ctx, s.dayKey(), charID)
}

func (s *Service) Entrants(ctx context.Context) (map[int64]Entrant, error) {
	rows, err := s.Store.Entrants(ctx, s.dayKey())
	if err != nil {
		return nil, err
	}
	out := make(map[int64]Entrant, len(rows))
	for _, row := range rows {
		out[row.CharacterID] = row
	}
	return out, nil
}
