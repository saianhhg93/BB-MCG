// Where the objects of a floor stand: points of the map template, spread as far apart as possible, portal and chest by the entrance.
package sunken

import (
	"fmt"
	"strings"

	"mcgame-server/internal/application/dungeonrun"
)

const (
	portalPlace = 0
	chestPlace  = 1
	fixedPlaces = 2
	idsPerFloor = 38
)

func parsePoints(raw string) []dungeonrun.Point {
	var out []dungeonrun.Point
	for _, part := range strings.Split(raw, "|") {
		var p dungeonrun.Point
		if n, err := fmt.Sscanf(strings.TrimSpace(part), "%d,%d", &p.X, &p.Y); n == 2 && err == nil {
			out = append(out, p)
		}
	}
	return out
}

func distance(a, b dungeonrun.Point) int {
	return (a.X-b.X)*(a.X-b.X) + (a.Y-b.Y)*(a.Y-b.Y)
}

func takeBest(points *[]dungeonrun.Point, score func(p dungeonrun.Point) int) dungeonrun.Point {
	best := 0
	for i, p := range *points {
		if score(p) > score((*points)[best]) {
			best = i
		}
	}
	picked := (*points)[best]
	*points = append((*points)[:best], (*points)[best+1:]...)
	return picked
}

func spread(points []dungeonrun.Point, entrance dungeonrun.Point) []dungeonrun.Point {
	left := append([]dungeonrun.Point(nil), points...)
	out := make([]dungeonrun.Point, 0, len(left))
	for len(left) > 0 {
		if len(out) < fixedPlaces {
			out = append(out, takeBest(&left, func(p dungeonrun.Point) int { return -distance(p, entrance) }))
			continue
		}
		out = append(out, takeBest(&left, func(p dungeonrun.Point) int {
			nearest := distance(p, out[0])
			for _, q := range out[1:] {
				nearest = min(nearest, distance(p, q))
			}
			return nearest
		}))
	}
	return out
}

func (s *Service) places(mapID int) []dungeonrun.Point {
	s.mu.Lock()
	defer s.mu.Unlock()
	if cached, ok := s.spots[mapID]; ok {
		return cached
	}
	tpl := s.data.GetMap(mapID)
	if tpl == nil {
		return nil
	}
	out := spread(parsePoints(tpl.PlBattle), dungeonrun.Point{X: int(tpl.SafeX), Y: int(tpl.SafeY)})
	s.spots[mapID] = out
	return out
}

func (s *Service) near(mapID int) func(a, b int) int {
	points := s.places(mapID)
	return func(a, b int) int {
		if a+fixedPlaces >= len(points) || b+fixedPlaces >= len(points) {
			return 0
		}
		return distance(points[a+fixedPlaces], points[b+fixedPlaces])
	}
}

func (s *Service) Spawns(run *dungeonrun.Run, p *dungeonrun.Progress, mapID int) []dungeonrun.Spawn {
	c := CityOf(p)
	if c == nil || c.MapID() != mapID {
		return nil
	}
	points := s.places(mapID)
	if len(points) == 0 {
		return nil
	}
	base := dungeonrun.SpawnBase(run.ID) + (c.FloorNo()-1)*idsPerFloor
	put := func(place, slot int, o Obj) dungeonrun.Spawn {
		at := points[place%len(points)]
		return dungeonrun.Spawn{ID: base + place, NPCID: o.NPC, MapID: mapID, Slot: slot, X: at.X, Y: at.Y, Name: o.Name}
	}
	if c.Cleared {
		return []dungeonrun.Spawn{put(portalPlace, AmbushSlot, Obj{NPC: npcPortal}), put(chestPlace, AmbushSlot, Obj{NPC: npcChest})}
	}
	rule := floorRules[c.FloorNo()]
	var out []dungeonrun.Spawn
	for i, o := range rule.layout {
		if rule.visible(&c.Floor, i) {
			out = append(out, put(i+fixedPlaces, i, o))
		}
	}
	return out
}
