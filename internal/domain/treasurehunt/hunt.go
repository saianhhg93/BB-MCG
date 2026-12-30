// Đoạt Bảo Kỳ Binh calendar, places and limits. Every Saturday: players enter 19:00-19:15 and are split into Đỏ and Xanh, guardians of the
// other side can be killed until 19:30, the server matches opponents until 20:00, and the winners dig treasure until 20:10. Every moment is
// counted from that Saturday. Sources: node 1403 of the original client help, the activity panel of our client and NPCs 37, 38, 47, 138.
package treasurehunt

import (
	"time"

	"mcgame-server/pkg/gametime"
)

const (
	MapID     = 101
	HomeMapID = 9

	EnvoyNPC    = 47
	RedBeast    = 37
	BlueBeast   = 38
	TreasureNPC = 138
	FatigueBuff = 1179

	Red  = 0
	Blue = 1

	BeastPoints  = 1
	DefeatPoints = 3
	MaxFighters  = 5

	Fatigue   = 50 * time.Second
	AwayGrace = 3 * time.Minute

	enterAt = 19 * time.Hour
	beastAt = 19*time.Hour + 15*time.Minute
	matchAt = 19*time.Hour + 30*time.Minute
	digAt   = 20 * time.Hour
	waveGap = 5 * time.Minute
	closeAt = 20*time.Hour + 10*time.Minute
)

type Bracket struct {
	Min, Max int
	Fee      int64
}

var Brackets = []Bracket{{40, 59, 100_000}, {60, 79, 200_000}, {80, 99, 300_000}, {100, 119, 500_000}, {120, 0, 900_000}}

func BracketOf(level int) int {
	for i, b := range Brackets {
		if level >= b.Min && (b.Max == 0 || level <= b.Max) {
			return i
		}
	}
	return -1
}

func BeastOf(side int) int {
	if side == Red {
		return RedBeast
	}
	return BlueBeast
}

type Hunt struct {
	Saturday time.Time
}

func HuntOf(now time.Time) Hunt {
	return Hunt{Saturday: gametime.StartOfWeekMonday(now).AddDate(0, 0, 5)}
}

func Latest(now time.Time) Hunt {
	h := HuntOf(now)
	if now.Before(h.Saturday.Add(enterAt)) {
		h.Saturday = h.Saturday.AddDate(0, 0, -7)
	}
	return h
}

func (h Hunt) Key() string { return gametime.DayKey(h.Saturday) }

func (h Hunt) between(now time.Time, from, to time.Duration) bool {
	return !now.Before(h.Saturday.Add(from)) && now.Before(h.Saturday.Add(to))
}

func (h Hunt) Entering(now time.Time) bool { return h.between(now, enterAt, beastAt) }

func (h Hunt) Beasts(now time.Time) bool { return h.between(now, beastAt, matchAt) }

func (h Hunt) Matching(now time.Time) bool { return h.between(now, matchAt, digAt) }

func (h Hunt) Locked(now time.Time) bool { return !now.Before(h.Saturday.Add(beastAt)) }

func (h Hunt) Digging(now time.Time) bool { return h.between(now, digAt, closeAt) }

func (h Hunt) Open(now time.Time) bool { return h.between(now, enterAt, closeAt) }

func (h Hunt) Over(now time.Time) bool { return !now.Before(h.Saturday.Add(closeAt)) }

func (h Hunt) Wave(now time.Time) int { return int(now.Sub(h.Saturday.Add(digAt)) / waveGap) }

func Sealed(mapID int) bool { return mapID == MapID }
