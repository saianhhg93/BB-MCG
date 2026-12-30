// Thi Câu Cá calendar, places and items. The contest runs every Sunday 14:00-15:00 on channel 1 in map 102. The item, NPC and
// buff ids come from the game tables; every number marked "server choice" in docs/memory/fishing-contest.md has no source.
package fishing

import (
	"time"

	"mcgame-server/internal/domain/activitytime"
	"mcgame-server/pkg/gametime"
)

const (
	MapID       = 102
	HomeMapID   = 9
	ChannelID   = 1
	RegisterNPC = 1572
	DeskNPC     = 1595
	GoldenNPC   = 1635
	ChestNPC    = 1605
	ShopID      = 90
	MinLevel    = 50

	RodID     = 1697
	FirstFish = 2972
	LastFish  = 2976
	MermaidID = 2977
	CrabID    = 2978
	TurtleID  = 2979
	PiranhaID = 2980
	SharkID   = 2981
	FirstBait = 2982
	LastBait  = 2986
	LampID    = 2987

	FirstBaitBuff = 2087
	LampBuff      = 2092
	TurtleBuff    = 2401

	PoolLevels   = 5
	ClaimPeriod  = 7 * 24 * time.Hour
	contestStart = 14
	contestSpan  = time.Hour
)

var fishPoints = [PoolLevels]int{1, 5, 10, 18, 28}

var poolLevelByNPC = map[int]int{1573: 1, 1574: 2, 1575: 3, 1576: 4, 1577: 5}

type Season struct {
	Start time.Time
}

func SeasonAt(now time.Time) Season {
	sunday := activitytime.DayOfWeek(gametime.StartOfWeekMonday(now), activitytime.Fishing)
	start := sunday.Add(contestStart*time.Hour + activitytime.Shift(activitytime.Fishing))
	if start.After(now) {
		start = start.AddDate(0, 0, -7)
	}
	return Season{Start: start}
}

func (s Season) Key() string { return gametime.DayKey(s.Start) }

func (s Season) End() time.Time { return s.Start.Add(contestSpan) }

func (s Season) Open(now time.Time) bool {
	return activitytime.Enabled(activitytime.Fishing) && !now.Before(s.Start) && now.Before(s.End())
}

func ClaimableSince(now time.Time) string {
	current := SeasonAt(now)
	previous := Season{Start: current.Start.AddDate(0, 0, -7)}
	if now.Before(previous.End().Add(ClaimPeriod)) {
		return previous.Key()
	}
	return current.Key()
}

func FishID(level int) int { return FirstFish + level - 1 }

func FishPoints(templateID int) int {
	if templateID < FirstFish || templateID > LastFish {
		return 0
	}
	return fishPoints[templateID-FirstFish]
}

func IsBait(templateID int) bool { return templateID >= FirstBait && templateID <= LastBait }

func BaitBuff(templateID int) int { return FirstBaitBuff + templateID - FirstBait }

func PoolLevel(npcID int) int {
	if npcID == GoldenNPC {
		return PoolLevels
	}
	return poolLevelByNPC[npcID]
}

func IsContestItem(templateID int, equipment bool) bool {
	if equipment {
		return templateID == RodID
	}
	return templateID >= FirstFish && templateID <= LampID
}
