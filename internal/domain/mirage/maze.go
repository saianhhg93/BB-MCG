// Ảo Cảnh Tầm Bảo calendar, floors and keys. Every second Sunday, counted from 28/06/2015: waiting rooms from 15:00, climbing from 15:30,
// chests from 15:35, closed at 17:00. Sources: VPT article 5353, NPCs 2066-2079, maps 535-557 and items 4612-4624 of the game data.
package mirage

import (
	"time"

	"mcgame-server/internal/domain/activitytime"
	"mcgame-server/pkg/gametime"
)

const (
	HomeMapID = 9
	FirstRoom = 535
	Rooms     = 3
	Floors    = 20
	MinLevel  = 50

	CityEnvoy  = 2071
	RoomEnvoy  = 2070
	UpEnvoy    = 2066
	DownEnvoy  = 2067
	TopEnvoy   = 2075
	ImpNPC     = 2072
	GuardNPC   = 2073
	EliteNPC   = 2074
	ChestNPC   = 2076
	ChestKinds = 4

	Bronze  = 0
	Silver  = 1
	Gold    = 2
	Mystery = 3

	BronzeKey = 4617
	SilverKey = 4618
	GoldKey   = 4619

	ExpCharm    = 4620
	LureCharm   = 4621
	PowerCharm  = 4622
	VigourCharm = 4623
	JumpCharm   = 4624

	PowerBuff  = 2859
	ExpBuff    = 2860
	VigourBuff = 2861

	JumpFloors = 12

	WinnerAchievement  = 6195
	TopAchievement     = 6196
	AbyssAchievement   = 6197
	HeavenAchievement  = 6198
	GoldAchievement    = 6199
	MysteryAchievement = 6200
	TrustAchievement   = 6201

	enterAt   = 15 * time.Hour
	startAt   = 15*time.Hour + 30*time.Minute
	chestAt   = 15*time.Hour + 35*time.Minute
	closeAt   = 17 * time.Hour
	ChestWave = 10 * time.Minute

	cycle = 14
)

var firstSunday = time.Date(2015, 6, 28, 0, 0, 0, 0, gametime.ICT)

type Event struct {
	Sunday time.Time
}

func Latest(now time.Time) Event {
	day := gametime.StartOfWeekMonday(now).AddDate(0, 0, 6)
	for now.Before(Event{Sunday: day}.at(enterAt)) || int(day.Sub(firstSunday).Hours()/24+0.5)%cycle != 0 {
		day = day.AddDate(0, 0, -7)
	}
	return Event{Sunday: day}
}

func (e Event) at(offset time.Duration) time.Time {
	return e.Sunday.Add(offset + activitytime.Shift(activitytime.Mirage))
}

func (e Event) Key() string { return gametime.DayKey(e.Sunday) }

func (e Event) Next() time.Time { return e.Sunday.AddDate(0, 0, cycle) }

func (e Event) between(now time.Time, from, to time.Duration) bool {
	return activitytime.Enabled(activitytime.Mirage) && !now.Before(e.at(from)) && now.Before(e.at(to))
}

func (e Event) Entering(now time.Time) bool { return e.between(now, enterAt, startAt) }

func (e Event) Climbing(now time.Time) bool { return e.between(now, startAt, closeAt) }

func (e Event) Open(now time.Time) bool { return e.between(now, enterAt, closeAt) }

func (e Event) Closed(now time.Time) bool { return !now.Before(e.at(closeAt)) }

func (e Event) Wave(now time.Time) (int, bool) {
	if !e.between(now, chestAt, closeAt) {
		return 0, false
	}
	return int(now.Sub(e.at(chestAt)) / ChestWave), true
}

func MapOf(floor int) int { return FirstRoom + Rooms - 1 + floor }

func FloorOf(mapID int) int {
	if floor := mapID - MapOf(0); floor >= 1 && floor <= Floors {
		return floor
	}
	return 0
}

func IsRoom(mapID int) bool { return mapID >= FirstRoom && mapID < FirstRoom+Rooms }

func Sealed(mapID int) bool { return IsRoom(mapID) || FloorOf(mapID) > 0 }

func Opens(keyID, chest int) bool {
	switch keyID {
	case GoldKey:
		return true
	case SilverKey:
		return chest <= Silver
	case BronzeKey:
		return chest == Bronze
	}
	return false
}

func PrizeBag(rank int) int {
	switch {
	case rank < 1:
		return 0
	case rank <= 3:
		return 4611 + rank
	case rank <= 10:
		return 4615
	}
	return 4616
}
