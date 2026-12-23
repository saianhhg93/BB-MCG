// Lookup of a single active buff for services that change success rates while it is running.
package buff

import "context"

func (s *Service) HasActiveBuff(ctx context.Context, characterID int64, buffID int) bool {
	active, err := s.ListActive(ctx, characterID)
	if err != nil {
		return false
	}
	for _, b := range active {
		if b != nil && b.BuffID == buffID {
			return true
		}
	}
	return false
}
