// Event-window shop gates (FIX_102 K6): block purchases at the service layer when an event shop is closed.
package shop

func (s *shopService) AddShopGate(shopID int, isOpen func() bool) {
	if shopID <= 0 || isOpen == nil {
		return
	}
	if s.eventGates == nil {
		s.eventGates = make(map[int]func() bool)
	}
	s.eventGates[shopID] = isOpen
}

func (s *shopService) isEventShopOpen(shopID int) bool {
	if s == nil || shopID <= 0 || s.eventGates == nil {
		return true
	}
	check, ok := s.eventGates[shopID]
	if !ok || check == nil {
		return true
	}
	return check()
}
