// Dungeons whose members may step out and come back while the run lasts, and dungeons that place their NPCs by code.
//
// Such a dungeon keeps its own state in Progress.Ext, tells where the team stands, and ends its runs by itself.
package dungeonrun

type SpawnSource func(run *Run, p *Progress, mapID int) []Spawn

type HomeSource func(run *Run) int

func (s *Service) SetSpawnSource(key string, fn SpawnSource) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.spawnSources == nil {
		s.spawnSources = make(map[string]SpawnSource)
	}
	s.spawnSources[key] = fn
}

func (s *Service) SetHomeSource(key string, fn HomeSource) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.homeSources == nil {
		s.homeSources = make(map[string]HomeSource)
	}
	s.homeSources[key] = fn
}

func (s *Service) spawnSource(key string) SpawnSource {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.spawnSources[key]
}

func (s *Service) StandsAtHome(run *Run, mapID int) bool {
	if run == nil {
		return false
	}
	s.mu.RLock()
	fn := s.homeSources[run.Dungeon]
	s.mu.RUnlock()
	return fn == nil || fn(run) == mapID
}

func (s *Service) spawnsAt(spec DungeonSpec, run *Run, p *Progress, mapID int) []Spawn {
	if fn := s.spawnSource(spec.Key); fn != nil {
		return fn(run, p, mapID)
	}
	return spec.spawnsOn(run.ID, p, mapID)
}

func SpawnBase(runID int64) int {
	return spawnIDBase + int(runID%spawnRunModulo)*spawnPerRun
}

func (r *Run) Rejoinable() bool {
	if r == nil {
		return false
	}
	spec, ok := SpecByKey(r.Dungeon)
	return ok && spec.Rejoin
}

func ExitMapOf(mapID int, run *Run) int {
	spec, ok := SpecByMap(mapID)
	if run != nil {
		spec, ok = SpecByKey(run.Dungeon)
	}
	if ok && (spec.Rejoin || spec.FixedLeader) {
		return spec.ExitMap
	}
	return SafeReturnMapID
}
