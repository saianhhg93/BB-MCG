// What a cast brings up. The sources only say that bait 1 may bring a better fish, that baits 2-5 mostly bring their own level,
// that the lamp brings prizes only, and that the golden school and the chest bring high fish; the weights are a server choice.
package fishing

import (
	"time"

	domain "mcgame-server/internal/domain/fishing"
)

type odds struct {
	templateID int
	weight     int
}

const (
	nothing        = 0
	specialCatch   = -1
	goldenCastTime = 15 * time.Second
)

var poolOdds = [domain.PoolLevels][]odds{
	{{2972, 70}, {2973, 12}, {2974, 3}, {specialCatch, 6}, {nothing, 9}},
	{{2973, 75}, {2972, 10}, {2974, 4}, {specialCatch, 6}, {nothing, 5}},
	{{2974, 75}, {2973, 10}, {2975, 4}, {specialCatch, 6}, {nothing, 5}},
	{{2975, 75}, {2974, 10}, {2976, 4}, {specialCatch, 6}, {nothing, 5}},
	{{2976, 79}, {2975, 10}, {specialCatch, 6}, {nothing, 5}},
}

var goldenOdds = []odds{{2975, 40}, {2976, 60}}

var chestOdds = []odds{{2974, 50}, {2975, 30}, {2976, 20}}

var specialOdds = []odds{
	{domain.SharkID, 35}, {domain.PiranhaID, 35}, {domain.TurtleID, 9}, {domain.MermaidID, 8}, {domain.CrabID, 8}, {domain.LampID, 5},
}

var lampOdds = specialOdds[:len(specialOdds)-1]

func castTime(level int) time.Duration {
	return time.Duration(17+level) * time.Second
}

func draw(table []odds, roll func(int) int) int {
	total := 0
	for _, o := range table {
		total += o.weight
	}
	at := roll(total)
	for _, o := range table {
		if at < o.weight {
			return o.templateID
		}
		at -= o.weight
	}
	return nothing
}

func drawCatch(cast Cast, roll func(int) int) int {
	switch {
	case cast.Lamp:
		return draw(lampOdds, roll)
	case cast.Golden:
		return draw(goldenOdds, roll)
	}
	got := draw(poolOdds[cast.Level-1], roll)
	if got == specialCatch {
		return draw(specialOdds, roll)
	}
	return got
}
