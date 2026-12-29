// NPCs that exist only inside one run: where they stand, when they appear, and when each copy is gone.
//
// Everything is derived from the declaration and the saved progress, so a restart shows the same NPCs again. The id sent
// to clients carries the run, so an id taken from another run never matches one of ours.
package dungeonrun

import "slices"

const (
	spawnIDBase    = 1_000_000_000
	spawnRunModulo = 1_000_000
	spawnPerRun    = 1000
	spawnMaxCopies = 63
)

type Point struct {
	X int
	Y int
}

type SpawnRule struct {
	NPCID    int
	MapID    int
	Points   []Point
	Needs    []int
	GoneWith []int
	Initial  int
	PerWin   int
	MaxExtra int
	Name     string
	Standing int
}

type Spawn struct {
	ID    int
	NPCID int
	MapID int
	Slot  int
	X     int
	Y     int
	Name  string
}

type SpawnCallback func(run *Run, mapID int, before, after []Spawn)

var spawnToSpec = map[int]string{}

func at(x, y int) []Point {
	return []Point{{X: x, Y: y}}
}

func registerSpawns(spec DungeonSpec) {
	for _, rule := range spec.Spawns {
		spawnToSpec[rule.NPCID] = spec.Key
	}
}

func IsSpawnTemplate(npcID int) bool {
	_, ok := spawnToSpec[npcID]
	return ok
}

func IsSpawnID(id int) bool {
	return id >= spawnIDBase
}

func (s DungeonSpec) spawnRule(npcID int) (SpawnRule, bool) {
	i := slices.IndexFunc(s.Spawns, func(r SpawnRule) bool { return r.NPCID == npcID })
	if i < 0 {
		return SpawnRule{}, false
	}
	return s.Spawns[i], true
}

func (r SpawnRule) liveCopies(p *Progress) int {
	if r.Initial <= 0 {
		return len(r.Points)
	}
	return min(r.Initial+min(r.PerWin*p.Wins[r.NPCID], r.MaxExtra), len(r.Points))
}

func (r SpawnRule) visible(p *Progress, slot int) bool {
	if slot < 0 || !r.renews() && slot >= r.liveCopies(p) || !p.AllDone(r.Needs) || p.Done(r.NPCID) || r.taken(p, slot) {
		return false
	}
	if _, down := p.DownAt[r.NPCID]; down {
		return false
	}
	return len(r.GoneWith) == 0 || !p.AllDone(r.GoneWith)
}

func (p *Progress) gone(npcID, slot int) bool {
	return p != nil && p.Gone[npcID]&(1<<slot) != 0
}

func (p *Progress) setGone(npcID, slot int) {
	if p.Gone == nil {
		p.Gone = make(map[int]int64)
	}
	p.Gone[npcID] |= 1 << slot
}

func (s DungeonSpec) spawnsOn(runID int64, p *Progress, mapID int) []Spawn {
	var out []Spawn
	base := SpawnBase(runID)
	index := 0
	for _, rule := range s.Spawns {
		if rule.MapID == mapID {
			for _, slot := range rule.slots(p) {
				if !rule.visible(p, slot) {
					continue
				}
				point := rule.Points[slot%len(rule.Points)]
				out = append(out, Spawn{
					ID: base + index + slot%rule.idWidth(), NPCID: rule.NPCID, MapID: mapID, Slot: slot, X: point.X, Y: point.Y, Name: rule.Name,
				})
			}
		}
		index += rule.idWidth()
	}
	return out
}

func (s *Service) SetSpawnCallback(fn SpawnCallback) {
	s.mu.Lock()
	s.onSpawns = fn
	s.mu.Unlock()
}

func (s *Service) SpawnsFor(charID int64, mapID int) []Spawn {
	run, ok := s.ActiveRunForChar(charID)
	if !ok {
		return nil
	}
	spec, ok := SpecByKey(run.Dungeon)
	if !ok || !spec.HasMap(mapID) {
		return nil
	}
	return s.spawnsAt(spec, run, &run.Progress, mapID)
}

func (s *Service) FindSpawn(charID int64, mapID, id int) (Spawn, bool) {
	spawns := s.SpawnsFor(charID, mapID)
	i := slices.IndexFunc(spawns, func(sp Spawn) bool { return sp.ID == id })
	if i < 0 {
		return Spawn{}, false
	}
	return spawns[i], true
}

func (s *Service) notifySpawns(spec DungeonSpec, before *Progress, after *Run) {
	if len(spec.Spawns) == 0 && s.spawnSource(spec.Key) == nil {
		return
	}
	s.mu.RLock()
	fn := s.onSpawns
	s.mu.RUnlock()
	if fn == nil {
		return
	}
	for _, mapID := range spec.Maps {
		old := s.spawnsAt(spec, after, before, mapID)
		now := s.spawnsAt(spec, after, &after.Progress, mapID)
		if !slices.Equal(old, now) {
			fn(after, mapID, old, now)
		}
	}
}
