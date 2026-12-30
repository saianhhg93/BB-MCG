// Freezes who belongs to a guild while that guild is on the field of Bang Hội Chiến.
package guild

import (
	"context"
	"errors"
	"fmt"
)

var ErrGuildAtWar = errors.New("Bang hội đang tham gia Bang Hội Chiến, không thể thay đổi thành viên cho đến khi trận chiến kết thúc")

func (s *Service) SetWarGate(atWar func(ctx context.Context, guildID int64) (bool, error)) {
	s.atWar = atWar
}

func (s *Service) frozen(ctx context.Context, guildID int64) error {
	if s.atWar == nil {
		return nil
	}
	busy, err := s.atWar(ctx, guildID)
	if err != nil {
		return fmt.Errorf("failed to check guild war: %w", err)
	}
	if busy {
		return ErrGuildAtWar
	}
	return nil
}
