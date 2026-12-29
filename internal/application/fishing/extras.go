// Golden schools and magic chests. The sources give no timetable, so both follow the clock of the contest hour: a golden school
// at minutes 10, 20, 30, 40 and 50 for four minutes, and five chests at minutes 5, 15, 25, 35, 45 and 55 until the next batch.
package fishing

import (
	"sync"
	"time"

	domain "mcgame-server/internal/domain/fishing"
)

const (
	waveMinutes     = 10
	goldenMinutes   = 4
	goldenStock     = 20
	goldenPerPerson = 3
	chestsPerWave   = 5
	chestIDBase     = 900000000
)

type Spawn struct {
	ID    int
	NPCID int
	X, Y  int
}

var schools = []Spawn{
	{1573, 1573, 2962, 3880}, {1574, 1574, 3080, 4260}, {1575, 1575, 2900, 2210}, {1576, 1576, 2470, 1290}, {1577, 1577, 1730, 860},
}

var goldenSchool = Spawn{domain.GoldenNPC, domain.GoldenNPC, 5000, 2000}

var chestSpots = [][2]int{
	{540, 2290}, {850, 2250}, {1180, 2280}, {1360, 2210}, {1150, 1860}, {1850, 1870}, {2160, 1880}, {2400, 1790}, {2690, 1520}, {2530, 1230},
	{3310, 2090}, {3590, 2340}, {4140, 2510}, {2110, 3340}, {2470, 3280}, {2850, 3220}, {3180, 2900}, {2980, 2610}, {2290, 2430}, {2030, 2500}, {990, 2590},
}

type extras struct {
	mu         sync.Mutex
	goldenKey  string
	goldenLeft int
	goldenBy   map[int64]int
	chestKey   string
	chests     map[int]Spawn
}

func waveKey(season domain.Season, wave int) string {
	return season.Key() + "#" + string(rune('0'+wave))
}

func (e *extras) refresh(now time.Time, roll func(int) int) (goldenOn bool) {
	season := domain.SeasonAt(now)
	if !season.Open(now) {
		e.goldenKey, e.goldenLeft, e.chestKey, e.chests = "", 0, "", nil
		return false
	}
	minute := int(now.Sub(season.Start) / time.Minute)
	if wave := minute / waveMinutes; wave > 0 && minute%waveMinutes < goldenMinutes {
		goldenOn = true
		if key := waveKey(season, wave); key != e.goldenKey {
			e.goldenKey, e.goldenLeft, e.goldenBy = key, goldenStock, map[int64]int{}
		}
	}
	if minute < waveMinutes/2 {
		return goldenOn
	}
	wave := (minute - waveMinutes/2) / waveMinutes
	if key := waveKey(season, wave); key != e.chestKey {
		e.chestKey, e.chests = key, make(map[int]Spawn, chestsPerWave)
		spots := append([][2]int(nil), chestSpots...)
		for i := 0; i < chestsPerWave; i++ {
			at := i + roll(len(spots)-i)
			spots[i], spots[at] = spots[at], spots[i]
			id := chestIDBase + wave*waveMinutes + i
			e.chests[id] = Spawn{ID: id, NPCID: domain.ChestNPC, X: spots[i][0], Y: spots[i][1]}
		}
	}
	return goldenOn
}

func (e *extras) list(now time.Time, roll func(int) int) []Spawn {
	e.mu.Lock()
	defer e.mu.Unlock()
	golden := e.refresh(now, roll) && e.goldenLeft > 0
	if !domain.SeasonAt(now).Open(now) {
		return nil
	}
	out := append([]Spawn(nil), schools...)
	if golden {
		out = append(out, goldenSchool)
	}
	for _, chest := range e.chests {
		out = append(out, chest)
	}
	return out
}

func (e *extras) goldenRefusal(charID int64, now time.Time, roll func(int) int) string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.goldenRefusalLocked(charID, now, roll)
}

func (e *extras) goldenRefusalLocked(charID int64, now time.Time, roll func(int) int) string {
	switch {
	case !e.refresh(now, roll) || e.goldenLeft <= 0:
		return "Đàn Cá Hoàng Kim đã bơi đi mất rồi."
	case e.goldenBy[charID] >= goldenPerPerson:
		return "Bạn đã câu đủ số cá cho phép của Đàn Cá Hoàng Kim lần này."
	}
	return ""
}

func (e *extras) takeGolden(charID int64, now time.Time, roll func(int) int) (undo func(), refusal string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if refusal = e.goldenRefusalLocked(charID, now, roll); refusal != "" {
		return nil, refusal
	}
	e.goldenLeft--
	e.goldenBy[charID]++
	key := e.goldenKey
	return func() {
		e.mu.Lock()
		defer e.mu.Unlock()
		if e.goldenKey == key {
			e.goldenLeft++
			e.goldenBy[charID]--
		}
	}, ""
}

func (e *extras) takeChest(id int, now time.Time, roll func(int) int) (undo func(), ok bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.refresh(now, roll)
	chest, ok := e.chests[id]
	if !ok {
		return nil, false
	}
	delete(e.chests, id)
	key := e.chestKey
	return func() {
		e.mu.Lock()
		defer e.mu.Unlock()
		if e.chestKey == key {
			e.chests[id] = chest
		}
	}, true
}

func IsChest(id int) bool { return id >= chestIDBase && id < chestIDBase+100 }
