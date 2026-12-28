// The state of one visit to the tower, kept in the saved progress of the run.
package tower

import (
	"encoding/json"

	"mcgame-server/internal/application/dungeonrun"
)

type Climb struct {
	Floor   int   `json:"floor"`
	Beaten  bool  `json:"beaten,omitempty"`
	Unsaved bool  `json:"unsaved,omitempty"`
	Level   int   `json:"level"`
	Goal    int   `json:"goal,omitempty"`
	Wins    int   `json:"wins,omitempty"`
	Owed    int64 `json:"owed,omitempty"`
}

func ClimbOf(p *dungeonrun.Progress) *Climb {
	if p == nil || len(p.Ext) == 0 {
		return nil
	}
	var c Climb
	if json.Unmarshal(p.Ext, &c) != nil || c.Floor < 1 {
		return nil
	}
	return &c
}

func (c *Climb) save(p *dungeonrun.Progress) error {
	raw, err := json.Marshal(c)
	if err != nil {
		return err
	}
	p.Ext = raw
	return nil
}

func (c *Climb) Challenging() bool {
	return c.Goal > 0 && c.Wins < c.Goal
}

func (c *Climb) win() {
	c.Beaten, c.Unsaved = true, true
	c.Wins++
	each := FloorExp(c.Level)
	switch {
	case c.Wins < c.Goal:
	case c.Wins == c.Goal:
		c.Owed += each * int64(c.Goal) * M43ChallengeExpMult
	default:
		c.Owed += each
	}
}

func GoalFor(level int) int {
	return max(level-ChallengeOffset, 1)
}
