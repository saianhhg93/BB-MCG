// Viễn Chinh Vô Ưu: the weekly calendar and the war map. 39 areas in three rings around the volcano, 100 forts of five colours and one
// boss in each. All tables are those of the client (GamePredef CROSS_CONTENTION_*). Fort 0 stands for the boss of an area.
// This server fights alone: there is one side, so a fort is either free or already ours.
package expedition

import (
	"hash/fnv"
	"slices"
	"time"

	"mcgame-server/pkg/gametime"
)

const (
	MinLevel   = 50
	Forts      = 100
	BossFort   = 0
	OwnForts   = 60
	Colours    = 5
	Kinds      = 5
	FirstOuter = 16
	LastArea   = 39
	MaxTeam    = 5

	openHour = 12
	openFor  = 36*time.Hour - time.Minute
)

var colourEnds = [Kinds + 1][Colours]int{
	{},
	{30, 60, 80, 90, 100},
	{10, 25, 50, 80, 100},
	{5, 15, 40, 75, 100},
	{5, 10, 30, 70, 100},
	{5, 10, 20, 60, 100},
}

var colourPoints = [Colours + 1]int{0, 1, 2, 3, 4, 6}

var colourLevels = [Colours + 1]int{0, 50, 70, 90, 110, 130}

var links = [LastArea + 1][]int{
	1: {2, 3}, 2: {1, 3, 4, 7}, 3: {1, 2, 5, 6}, 4: {2, 5, 7, 8, 9}, 5: {3, 4, 6, 10, 11}, 6: {3, 5, 7, 12, 13}, 7: {2, 4, 6, 14, 15},
	8: {4, 9, 15, 16, 17, 18}, 9: {4, 8, 10, 19, 20, 21}, 10: {5, 9, 11, 22, 23, 24}, 11: {5, 10, 12, 25, 26, 27},
	12: {6, 11, 13, 28, 29, 30}, 13: {6, 12, 14, 31, 32, 33}, 14: {7, 13, 15, 34, 35, 36}, 15: {7, 8, 14, 37, 38, 39},
	16: {8, 17, 39}, 17: {8, 16, 18}, 18: {8, 17, 19}, 19: {9, 18, 20}, 20: {9, 19, 21}, 21: {9, 20, 22}, 22: {10, 21, 23}, 23: {10, 22, 24},
	24: {10, 23, 25}, 25: {11, 24, 26}, 26: {11, 25, 27}, 27: {11, 26, 28}, 28: {12, 27, 29}, 29: {12, 28, 30}, 30: {12, 29, 31},
	31: {13, 30, 32}, 32: {13, 31, 33}, 33: {13, 32, 34}, 34: {14, 33, 35}, 35: {14, 34, 36}, 36: {14, 35, 37}, 37: {15, 36, 38},
	38: {15, 37, 39}, 39: {15, 38, 16},
}

type Event struct {
	Start time.Time
}

func EventAt(now time.Time) Event {
	return Event{Start: gametime.StartOfWeekAt(now, time.Friday, openHour)}
}

func (e Event) Key() string { return gametime.DayKey(e.Start) }

func (e Event) End() time.Time { return e.Start.Add(openFor) }

func (e Event) Open(now time.Time) bool { return !now.Before(e.Start) && now.Before(e.End()) }

func (e Event) HomeArea() int {
	h := fnv.New32a()
	_, _ = h.Write([]byte("vien_chinh:" + e.Key()))
	return FirstOuter + int(h.Sum32()%uint32(LastArea-FirstOuter+1))
}

func ValidArea(area int) bool { return area >= 1 && area <= LastArea }

func ValidFort(fort int) bool { return fort >= 1 && fort <= Forts }

func Kind(area int) int {
	switch {
	case area == 1:
		return 5
	case area <= 3:
		return 4
	case area <= 7:
		return 3
	case area <= 15:
		return 2
	}
	return 1
}

func Colour(area, fort int) int {
	for i, end := range colourEnds[Kind(area)] {
		if fort <= end {
			return i + 1
		}
	}
	return Colours
}

func ColourPoints(colour int) int { return colourPoints[colour] }

func FortLevel(area, fort int) int { return colourLevels[Colour(area, fort)] }

func GuardNPC(area, fort int) int {
	if fort == BossFort {
		return 2021 + Kind(area)
	}
	return 2027 + (Kind(area)-1)*Colours + Colour(area, fort) - 1
}

func Reachable(area, home int, owned func(area int) bool) bool {
	return area == home || owned(area) || slices.ContainsFunc(links[area], owned)
}
