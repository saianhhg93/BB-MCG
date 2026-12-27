// Which NPCs of a dungeon map a run hides, derived from its progress, and change notices for connected members.
package dungeonrun

import "maps"

type VisibilityCallback func(run *Run, mapID int, revealed map[int]struct{})

func (s *Service) SetVisibilityCallback(fn VisibilityCallback) {
	s.mu.Lock()
	s.onVisibility = fn
	s.mu.Unlock()
}

func (spec DungeonSpec) hiddenNPCs(p *Progress, mapID int) map[int]struct{} {
	hidden := make(map[int]struct{})
	for npcID, rule := range spec.HiddenUntil {
		if rule.MapID == mapID && !p.AllDone(rule.Needs) {
			hidden[npcID] = struct{}{}
		}
	}
	for npcID, rule := range spec.Battles {
		if rule.MapID == mapID && rule.HideWhenDone && p.Done(npcID) && len(p.Owed[npcID]) == 0 {
			hidden[npcID] = struct{}{}
		}
	}
	return hidden
}

func (s *Service) HiddenNPCs(charID int64, mapID int) map[int]struct{} {
	run, ok := s.ActiveRunForChar(charID)
	if !ok {
		return nil
	}
	spec, ok := SpecByKey(run.Dungeon)
	if !ok || !spec.HasMap(mapID) {
		return nil
	}
	return spec.hiddenNPCs(&run.Progress, mapID)
}

func (s *Service) notifyVisibility(before *Progress, after *Run) {
	s.mu.RLock()
	fn := s.onVisibility
	s.mu.RUnlock()
	if before == nil || after == nil {
		return
	}
	spec, ok := SpecByKey(after.Dungeon)
	if !ok {
		return
	}
	s.notifySpawns(spec, before, after)
	if fn == nil {
		return
	}
	for _, mapID := range spec.Maps {
		old := spec.hiddenNPCs(before, mapID)
		now := spec.hiddenNPCs(&after.Progress, mapID)
		if maps.Equal(old, now) {
			continue
		}
		revealed := make(map[int]struct{})
		for id := range old {
			if _, still := now[id]; !still {
				revealed[id] = struct{}{}
			}
		}
		fn(after, mapID, revealed)
	}
}
