// State of one visit to the park, kept in the saved progress of its run so a restart continues at the same stage.
package skypark

import (
	"encoding/json"
	"fmt"
	"slices"

	"mcgame-server/internal/application/dungeonrun"
)

type Owner struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Taken bool   `json:"taken,omitempty"`
}

type Quiz struct {
	Questions []int64       `json:"q"`
	Done      map[int64]int `json:"done,omitempty"`
	Right     map[int64]int `json:"right,omitempty"`
	Penalty   bool          `json:"penalty,omitempty"`
}

type Hunt struct {
	Real   int   `json:"real"`
	Opened int64 `json:"opened,omitempty"`
	Finder int64 `json:"finder,omitempty"`
}

type Park struct {
	Week    string      `json:"week"`
	Level   int         `json:"level"`
	Stage   int         `json:"stage"`
	Cleared bool        `json:"cleared,omitempty"`
	Easy    bool        `json:"easy,omitempty"`
	Rounds  map[int]int `json:"rounds,omitempty"`
	Quiz    *Quiz       `json:"quiz,omitempty"`
	Hunt    *Hunt       `json:"hunt,omitempty"`
	Owners  []Owner     `json:"owners,omitempty"`
}

func ParkOf(p *dungeonrun.Progress) *Park {
	if p == nil || len(p.Ext) == 0 {
		return nil
	}
	var park Park
	if json.Unmarshal(p.Ext, &park) != nil || park.Stage < 1 || park.Stage > StageCount {
		return nil
	}
	return &park
}

func (k *Park) save(p *dungeonrun.Progress) error {
	raw, err := json.Marshal(k)
	if err == nil {
		p.Ext = raw
	}
	return err
}

func (k *Park) MapID() int {
	return MapOf(k.Stage)
}

func (k *Park) rule() stageRule {
	return stageRules[k.Stage-1]
}

func (k *Park) open(stage int) {
	week, level := k.Week, k.Level
	*k = Park{Week: week, Level: level, Stage: stage}
}

func (k *Park) HostOf(npcID int) bool {
	return slices.Contains(k.rule().Hosts, npcID)
}

func (k *Park) Host() int {
	return k.rule().Hosts[0]
}

func (k *Park) CanEase() bool {
	return k.rule().Easy && !k.Easy && !k.Cleared && k.Hunt == nil
}

func (k *Park) Unclaimed(ids ...int64) int {
	left := 0
	for _, owner := range k.Owners {
		if !owner.Taken && (len(ids) == 0 || slices.Contains(ids, owner.ID)) {
			left++
		}
	}
	return left
}

func (q *Quiz) Finished(charID int64) bool {
	return q.Done[charID] >= len(q.Questions)
}

func (q *Quiz) Mistakes(ids []int64) int {
	wrong := 0
	for _, id := range ids {
		wrong += len(q.Questions) - q.Right[id]
	}
	return wrong
}

func (h *Hunt) opened(slot int) bool {
	return h.Opened&(1<<slot) != 0
}

func (h *Hunt) Tries() int {
	tries := 0
	for slot := range BoxCount {
		if h.opened(slot) {
			tries++
		}
	}
	return tries
}

func chestShift(slot int) int {
	side := (slot + 1) / 2 * chestGap
	if slot%2 == 0 {
		return -side
	}
	return side
}

func boxPoint(slot int) dungeonrun.Point {
	return dungeonrun.Point{X: boxOrigin.X + boxStep.X*(slot%BoxColumns), Y: boxOrigin.Y + boxStep.Y*(slot/BoxColumns)}
}

func (k *Park) spawns(runID int64, mapID int) []dungeonrun.Spawn {
	if k == nil || mapID != k.MapID() {
		return nil
	}
	base := dungeonrun.SpawnBase(runID) + (k.Stage-1)*(BoxCount+TeamMax)
	var out []dungeonrun.Spawn
	if k.Cleared {
		for slot, owner := range k.Owners {
			if owner.Taken {
				continue
			}
			host := k.rule().Host
			out = append(out, dungeonrun.Spawn{
				ID: base + BoxCount + slot, NPCID: ChestNPC + k.Stage - 1, MapID: mapID, Slot: slot,
				X: host.X + chestShift(slot), Y: host.Y + chestBelow, Name: fmt.Sprintf("Rương của %s", owner.Name),
			})
		}
		return out
	}
	if k.Hunt != nil && k.Hunt.Finder == 0 {
		for slot := range BoxCount {
			at := boxPoint(slot)
			out = append(out, dungeonrun.Spawn{ID: base + slot, NPCID: BoxNPC, MapID: mapID, Slot: slot, X: at.X, Y: at.Y, Name: "Hộp Quà Bí Ẩn"})
		}
	}
	return out
}
