// One walk through the maze: position, actions, the open cell, and what each cell does. Kept in the saved progress of the run.
//
// A cell opens when the player steps on it and must be settled (or skipped) before the next step. Nothing is paid twice:
// every change checks the cell and the phase it belongs to.
package maze

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"

	"mcgame-server/internal/application/dungeonrun"
)

const (
	PhaseAsk     = ""
	PhaseShop    = "shop"
	PhaseLottery = "lottery"
	PhaseQuiz    = "quiz"
	PhaseFight   = "fight"

	EndWon  = "won"
	EndLost = "lost"
)

type Vitals struct {
	HP    int   `json:"hp,omitempty"`
	PetID int64 `json:"petId,omitempty"`
	PetHP int   `json:"petHp,omitempty"`
}

type Walk struct {
	Level    int    `json:"level"`
	Colour   int    `json:"colour"`
	Pos      int    `json:"pos"`
	Step     int    `json:"step"`
	Seen     []int  `json:"seen,omitempty"`
	Acts     int    `json:"acts"`
	Skips    int    `json:"skips"`
	Recovers int    `json:"recovers"`
	Cell     int    `json:"cell,omitempty"`
	Phase    string `json:"phase,omitempty"`
	Lucky    bool   `json:"lucky,omitempty"`
	Bought   []int  `json:"bought,omitempty"`
	Seats    []int  `json:"seats,omitempty"`
	Dropped  []int  `json:"dropped,omitempty"`
	Asked    int    `json:"asked,omitempty"`
	Right    int    `json:"right,omitempty"`
	Before   Vitals `json:"before"`
	Owed     int64  `json:"owed,omitempty"`
	End      string `json:"end,omitempty"`
}

type dice func(n int) int

func WalkOf(p *dungeonrun.Progress) *Walk {
	if p == nil || len(p.Ext) == 0 {
		return nil
	}
	var w Walk
	if json.Unmarshal(p.Ext, &w) != nil || w.Level < 1 {
		return nil
	}
	return &w
}

func (w *Walk) save(p *dungeonrun.Progress) error {
	raw, err := json.Marshal(w)
	if err != nil {
		return err
	}
	p.Ext = raw
	return nil
}

func newWalk(level, colour int) *Walk {
	return &Walk{Level: level, Colour: max(1, min(colour, MaxColour)), Seen: []int{0}, Acts: StartActs, Skips: StartSkips, Recovers: StartRecovers}
}

func (w *Walk) moveTo(pos int) {
	w.Pos = max(0, min(pos, End))
	if !slices.Contains(w.Seen, w.Pos) {
		w.Seen = append(w.Seen, w.Pos)
	}
	if w.Pos == End {
		w.End = EndWon
	}
}

func (w *Walk) next(roll dice, weights map[int]int) {
	w.Cell, w.Phase = 0, PhaseAsk
	w.Bought, w.Seats, w.Dropped, w.Asked, w.Right = nil, nil, nil, 0, 0
	if w.End != "" {
		return
	}
	if w.Acts <= 0 {
		w.End = EndLost
		return
	}
	w.Acts--
	w.Step++
	w.moveTo(w.Pos + 1)
	if w.End == "" {
		w.Cell = pickCell(roll, weights)
	}
}

func pickCell(roll dice, weights map[int]int) int {
	total := 0
	for kind := CellHop; kind <= CellBoss; kind++ {
		total += max(weights[kind], 0)
	}
	if total <= 0 {
		return CellRest
	}
	at := roll(total)
	for kind := CellHop; kind < CellBoss; kind++ {
		if at -= max(weights[kind], 0); at < 0 {
			return kind
		}
	}
	return CellBoss
}

func (w *Walk) IsFight() bool {
	_, ok := cellFights[w.Cell]
	return ok
}

func (w *Walk) confirm(roll dice) (news string, vitalsPct int, settled bool) {
	switch w.Cell {
	case CellHop:
		far := 1 + roll(2)
		if roll(2) == 0 {
			far = -far
		}
		w.moveTo(w.Pos + far)
		return fmt.Sprintf("Bạn được chuyển đến ô %d.", Route[w.Pos]), 0, true
	case CellWarp:
		if roll(2) == 0 {
			w.moveTo(0)
			return "Bạn bị đưa về Điểm Đầu.", 0, true
		}
		w.moveTo(End)
		return "Bạn được đưa đến Điểm Cuối!", 0, true
	case CellTire:
		n := 1 + roll(3)
		w.Acts = max(w.Acts-n, 0)
		return fmt.Sprintf("Mất %d Lực Hành Động.", n), 0, true
	case CellRest:
		n := 1 + roll(3)
		w.Acts += n
		return fmt.Sprintf("Thêm %d Lực Hành Động.", n), 0, true
	case CellSpring:
		return "Nhân vật và pet hồi phục 20% HP.", VitalsPct, true
	case CellTrap:
		return "Nhân vật và pet mất 20% HP.", -VitalsPct, true
	case CellLuck:
		w.Lucky = true
		return "Nữ Thần May Mắn tăng 20% sức mạnh cho các trận còn lại.", 0, true
	case CellShop:
		w.Phase = PhaseShop
	case CellLottery:
		w.Phase = PhaseLottery
		w.Seats = drawSeats(roll)
	case CellQuiz:
		w.Phase = PhaseQuiz
	}
	return "", 0, false
}

func drawSeats(roll dice) []int {
	pool := make([]int, 0, len(prizes))
	for _, p := range prizes {
		pool = append(pool, p.PlanID)
	}
	for i := range mazeSeats {
		j := i + roll(len(pool)-i)
		pool[i], pool[j] = pool[j], pool[i]
	}
	return pool[:mazeSeats]
}

func (w *Walk) DrawSeat(roll func(n int) int) (Prize, bool) {
	open, total := w.OpenPrizes(), 0
	for _, p := range open {
		total += p.Weight
	}
	if w.Phase != PhaseLottery || total <= 0 {
		return Prize{}, false
	}
	at := roll(total)
	for _, p := range open {
		if at -= p.Weight; at < 0 {
			return p, true
		}
	}
	return Prize{}, false
}

func (w *Walk) OpenPrizes() []Prize {
	var out []Prize
	for i, plan := range w.Seats {
		if p, ok := prizeOf(plan); ok && !slices.Contains(w.Dropped, i+1) {
			p.Seat = i + 1
			out = append(out, p)
		}
	}
	return out
}

func (w *Walk) CanDrop(seat int) bool {
	return len(w.Dropped) < MaxDrops && slices.ContainsFunc(w.OpenPrizes(), func(p Prize) bool { return p.Seat == seat })
}

func (w *Walk) HasBought(index int) bool { return slices.Contains(w.Bought, index) }

func (w *Walk) DropCost() int64 {
	return int64(len(w.Dropped)+1) * DropGoldStep
}

func (w *Walk) LotteryWire() map[string]interface{} {
	plans, drop, cost := map[string]interface{}{}, map[string]interface{}{}, map[string]interface{}{}
	for i, plan := range w.Seats {
		plans[strconv.Itoa(i+1)] = plan
	}
	for _, seat := range w.Dropped {
		drop[strconv.Itoa(seat)] = true
	}
	for n := 1; n <= MaxDrops; n++ {
		cost[strconv.Itoa(n)] = n * DropGoldStep
	}
	return map[string]interface{}{"planId": plans, "drop": drop, "cost": cost, "dropNum": len(w.Dropped), "finished": w.Phase != PhaseLottery}
}

func (w *Walk) Wire() map[string]interface{} {
	out := map[string]interface{}{"actNum": w.Acts, "skipNum": w.Skips, "recoverNum": w.Recovers, "currentIndex": Route[w.Pos]}
	for i := range wireCells {
		out[strconv.Itoa(i)] = false
	}
	for _, pos := range w.Seen {
		if cell := Route[pos]; cell < wireCells {
			out[strconv.Itoa(cell)] = true
		}
	}
	return out
}
