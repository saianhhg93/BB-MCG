// State of one Sunken City run, kept inside the run's saved progress, and the rules shared by every floor.
package sunken

import (
	"encoding/json"
	"slices"
	"time"

	"mcgame-server/internal/application/dungeonrun"
)

const (
	StageCount = 5
	BossFloor  = 25
	FloorCount = 24
	forkFloor  = 20

	WhyNone  = 0
	WhyBoss  = 1
	WhyLives = 2
	WhyTime  = 3
	WhyLeave = 4

	CurseRounds = 1
	CurseAir    = 2
	CurseAttack = 3
	CurseHealth = 4
)

type City struct {
	Week     string          `json:"week"`
	Route    []int           `json:"route"`
	Stage    int             `json:"stage"`
	Level    int             `json:"level"`
	Lives    int             `json:"lives"`
	LivesMax int             `json:"livesMax"`
	Curse    int             `json:"curse"`
	Cleared  bool            `json:"cleared,omitempty"`
	ClearMs  int64           `json:"clearMs,omitempty"`
	Recorded int             `json:"recorded,omitempty"`
	BossHP   int             `json:"bossHp,omitempty"`
	BossMax  int             `json:"bossMax,omitempty"`
	Paid     map[int][]int64 `json:"paid,omitempty"`
	Bonus    map[int]int     `json:"bonus,omitempty"`
	Floor    Floor           `json:"floor"`
}

func CityOf(p *dungeonrun.Progress) *City {
	if p == nil || len(p.Ext) == 0 {
		return nil
	}
	var c City
	if json.Unmarshal(p.Ext, &c) != nil || c.Stage < 1 || c.Stage > StageCount || len(c.Route) != StageCount {
		return nil
	}
	return &c
}

func (c *City) save(p *dungeonrun.Progress) error {
	raw, err := json.Marshal(c)
	if err == nil {
		p.Ext = raw
	}
	return err
}

func (c *City) FloorNo() int {
	return c.Route[c.Stage-1]
}

func (c *City) MapID() int {
	return MapOfFloor(c.FloorNo())
}

func (c *City) Finished() bool {
	return c.Cleared && c.Stage == StageCount
}

func (c *City) Perfect() bool {
	return c.Lives >= c.LivesMax
}

func (c *City) Beans(stage int) int {
	if stage < 1 || stage > StageCount {
		return 0
	}
	beans := StageBeans[stage-1] + c.Bonus[stage]
	if stage == StageCount && c.Perfect() {
		beans += PerfectBeans
	}
	return beans
}

func (c *City) PaidTo(stage int, charID int64) bool {
	return slices.Contains(c.Paid[stage], charID)
}

func (c *City) setPaid(stage int, charID int64, paid bool) bool {
	if c.PaidTo(stage, charID) == paid {
		return false
	}
	if c.Paid == nil {
		c.Paid = make(map[int][]int64)
	}
	if paid {
		c.Paid[stage] = append(c.Paid[stage], charID)
	} else {
		c.Paid[stage] = slices.DeleteFunc(c.Paid[stage], func(id int64) bool { return id == charID })
	}
	return true
}

func (c *City) openStage(m *move) {
	c.Cleared = false
	c.Floor = Floor{}
	m.city, m.f = c, &c.Floor
	rule := floorRules[c.FloorNo()]
	c.Floor.Max = rule.goal
	if rule.begin != nil {
		rule.begin(m)
	}
}

func (c *City) RoundLimit(rounds int) int {
	if rounds <= 0 {
		rounds = NormalRounds
	}
	if c.Curse == CurseRounds {
		rounds -= CurseRoundsCut
	}
	return rounds
}

func (c *City) usualRounds() int {
	switch {
	case c.FloorNo() == BossFloor:
		return c.RoundLimit(BossRounds)
	case c.FloorNo() == forkFloor && c.Floor.Pick == CurrentSwift:
		return c.RoundLimit(SwiftRounds)
	}
	return c.RoundLimit(0)
}

func (c *City) HUD(now, endAt time.Time) map[string]interface{} {
	route := make([]int, StageCount)
	copy(route, c.Route[:c.Stage])
	route[StageCount-1] = BossFloor
	out := map[string]interface{}{
		"stage":    c.Stage,
		"floor":    c.FloorNo(),
		"route":    route,
		"lives":    c.Lives,
		"livesMax": c.LivesMax,
		"endAt":    float64(endAt.UnixMilli()),
		"curse":    c.Curse,
		"cleared":  c.Cleared,
		"goal":     map[string]interface{}{"cur": c.Floor.Cur, "max": c.Floor.Max},
		"maxRound": c.usualRounds(),
	}
	if c.Floor.Clock > 0 {
		out["clockEnd"] = float64(c.Floor.Clock)
	}
	if hud := floorRules[c.FloorNo()].hud; hud != nil {
		hud(c, now, out)
	}
	return out
}

func MapOfFloor(floor int) int {
	switch {
	case floor == BossFloor:
		return BossMapID
	case floor < BossMapID-FirstMapID+1:
		return FirstMapID - 1 + floor
	}
	return FirstMapID + floor
}
