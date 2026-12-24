// Adds the four Hon Khi (decoration) slots and the Chan Hon pet form to the row every client gets for a character on
// the map. Both clients build the character from that row alone, so an empty decoInfo hides the effects of the player
// and of everyone nearby after a login or a map change.
package scene

import "context"

type VisualStateProvider interface {
	VisualState(ctx context.Context, charID int64) (decoInfo map[string]interface{}, prsUseID int)
}

func (s *Service) SetVisualStateProvider(provider VisualStateProvider) {
	s.visualStates = provider
}

func (s *Service) visualState(charID int64) (map[string]interface{}, int) {
	if s.visualStates == nil {
		return map[string]interface{}{}, 0
	}
	decoInfo, prsUseID := s.visualStates.VisualState(context.Background(), charID)
	if decoInfo == nil {
		decoInfo = map[string]interface{}{}
	}
	return decoInfo, prsUseID
}
