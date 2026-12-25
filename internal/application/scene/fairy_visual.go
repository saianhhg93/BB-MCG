// Adds the guarding fairy to the row every client gets for a character on the map, so the follower is still there after a
// map change and nearby players see it.
package scene

import "context"

type FairyVisualProvider interface {
	GuardVisual(ctx context.Context, charID int64) map[string]interface{}
}

func (s *Service) SetFairyVisualProvider(provider FairyVisualProvider) {
	s.fairyVisuals = provider
}

func (s *Service) fairyVisual(charID int64) interface{} {
	if s.fairyVisuals == nil {
		return nil
	}
	if visual := s.fairyVisuals.GuardVisual(context.Background(), charID); visual != nil {
		return visual
	}
	return nil
}
