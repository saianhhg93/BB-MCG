// Đại Tiệc Pháp Thuật: three puzzles that everybody may play once a day (Nông Dân Chính Hiệu, Cân Lượng Đại Sư, Siêu Trí Tuệ). The rules, the
// free turns and the gold prices are those of ANNIVERSARY_LANG[5..26] in the client, the packs those of AnniversaryPanel.as. How a result
// becomes points, and the points a place on the ranking needs, have no source: they are server choices, tune them in this package only.
package magicparty

import (
	"time"

	"mcgame-server/pkg/gametime"
)

const (
	Farm  = "farm"
	Scale = "scale"
	Cube  = "cube"

	EnvoyNPC = 1944
	EnvoyMap = 9

	BoardSize  = 10
	DayPoints  = 60
	WeekPoints = 300

	dayPack  = 5739
	weekPack = 5754
)

type Roll func(n int) int

type Board struct {
	Name   string
	From   string
	To     string
	Needed int
	pack   int
}

func Daily(now time.Time) Board {
	day := gametime.DayKey(now)
	return Board{Name: "day", From: day, To: day, Needed: DayPoints, pack: dayPack}
}

func Weekly(now time.Time) Board {
	monday := gametime.StartOfWeekMonday(now)
	return Board{Name: "week", From: gametime.DayKey(monday), To: gametime.DayKey(monday.AddDate(0, 0, 6)), Needed: WeekPoints, pack: weekPack}
}

func LastDaily(now time.Time) Board { return Daily(gametime.StartOfDay(now).AddDate(0, 0, -1)) }

func LastWeekly(now time.Time) Board {
	return Weekly(gametime.StartOfWeekMonday(now).AddDate(0, 0, -7))
}

func (b Board) Pack(place, points int) int {
	switch {
	case points < b.Needed || place < 1 || place > BoardSize:
		return 0
	case place <= 3:
		return b.pack + place - 1
	case place <= 5:
		return b.pack + 3
	}
	return b.pack + 4
}

type Turns struct {
	Left  int `json:"left"`
	Total int `json:"total"`
}

func (t *Turns) More() { t.Left, t.Total = t.Left+1, t.Total+1 }

func (t *Turns) use() bool {
	if t.Left <= 0 {
		return false
	}
	t.Left--
	return true
}
