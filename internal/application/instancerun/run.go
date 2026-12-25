// Progress of one trip through an instance whose NPCs come and go: Thám Hiểm Di Tích (maps 582..588) and Mê Huyễn Động
// (maps 2003 and 2004). The original scripts keep flags on the instance (jinbaoshi.., bossLINGHUN, jumojia, jumoyi,
// MIHUAN, script_bjone, script_bjtwo) and add or delete NPCs with them; here the flags are kept per character.
//
//	582   five elementals each drop one stone, each stele takes one stone, five filled steles open Di Chi 2
//	2003  Vong Hon guards the portal to floor 4
//	2004  both Cu Ma Chien Tuong are beaten before Cu Ma Me Huyen appears, and it before the exit NPC
//	588   both fire bosses are beaten before the exit NPC appears
//
// The steles carry no script in the data. Their names are the trigrams of the five elements (Can metal, Chan wood, Kham
// water, Ly fire, Can earth), which gives the stone of each one. Progress lives in memory and starts over at the door.
package instancerun

import "sync"

type Portal struct {
	FromMap int
	ToMap   int
}

var (
	ElementalGems = map[int]int{2481: 6099, 2482: 6100, 2483: 6101, 2484: 6102, 2485: 6103}
	SteleGems     = map[int]int{2476: 6099, 2477: 6100, 2478: 6101, 2479: 6102, 2480: 6103}

	Portals = map[int]Portal{
		2487: {FromMap: 582, ToMap: 583},
		2492: {FromMap: 583, ToMap: 584},
		2493: {FromMap: 584, ToMap: 585},
		2496: {FromMap: 585, ToMap: 586},
		2499: {FromMap: 586, ToMap: 587},
		2507: {FromMap: 587, ToMap: 588},
		1620: {FromMap: 2003, ToMap: 2004},
	}

	monsterMaps = map[int]int{
		2481: 582, 2482: 582, 2483: 582, 2484: 582, 2485: 582,
		2508: 588, 2509: 588,
		1619: 2003,
		1621: 2004, 1622: 2004, 1624: 2004,
	}

	unlocks = map[int]struct {
		mapID int
		needs []int
	}{
		2487: {582, []int{2476, 2477, 2478, 2479, 2480}},
		2512: {588, []int{2508, 2509}},
		1620: {2003, []int{1619}},
		1624: {2004, []int{1621, 1622}},
		1626: {2004, []int{1624}},
	}

	entryMaps = map[int][]int{
		582:  {582, 583, 584, 585, 586, 587, 588},
		2003: {2003, 2004},
	}
)

type Service struct {
	mu   sync.Mutex
	done map[int64]map[int]bool
}

func NewService() *Service {
	return &Service{done: make(map[int64]map[int]bool)}
}

func MonsterMap(npcID int) (int, bool) {
	mapID, ok := monsterMaps[npcID]
	return mapID, ok
}

func (s *Service) Begin(charID int64, entryMap int) {
	if _, ok := entryMaps[entryMap]; !ok {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.done, charID)
}

func (s *Service) Mark(charID int64, npcID int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.done[charID] == nil {
		s.done[charID] = make(map[int]bool)
	}
	s.done[charID][npcID] = true
}

func (s *Service) Done(charID int64, npcID int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.done[charID][npcID]
}

func (s *Service) Locked(charID int64, npcID int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.locked(charID, npcID)
}

func (s *Service) locked(charID int64, npcID int) bool {
	for _, need := range unlocks[npcID].needs {
		if !s.done[charID][need] {
			return true
		}
	}
	return false
}

func (s *Service) HiddenNPCs(charID int64, mapID int) map[int]struct{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	hidden := make(map[int]struct{})
	for npcID, rule := range unlocks {
		if rule.mapID == mapID && s.locked(charID, npcID) {
			hidden[npcID] = struct{}{}
		}
	}
	for npcID, home := range monsterMaps {
		if home == mapID && s.done[charID][npcID] {
			hidden[npcID] = struct{}{}
		}
	}
	return hidden
}
