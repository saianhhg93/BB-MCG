// Optional per-map EXP multiplier applied in EndBattle for dungeons with UseMapExpMulti enabled.
package combat

func (s *Service) SetMapExpMultiEnabled(fn func(int) bool) {
	if s == nil {
		return
	}
	s.mapExpMultiEnabled = fn
}

func (s *Service) mapExpMultiplier(mapID int) float64 {
	if s == nil || s.mapExpMultiEnabled == nil || !s.mapExpMultiEnabled(mapID) {
		return 1.0
	}
	gm := s.getGameDataManager()
	if gm == nil {
		return 1.0
	}
	mt := gm.GetMap(mapID)
	if mt == nil || mt.ExpMulti <= 0 {
		return 1.0
	}
	return mt.ExpMulti
}
