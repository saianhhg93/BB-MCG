// Persisted state model, safe JSON codecs, deterministic offline queue advancement, and client wire builder.
package autodungeon

import (
	"encoding/json"
	"strconv"
	"time"

	"mcgame-server/internal/application/dungeonrun"
	"mcgame-server/pkg/gametime"
)

type PaymentRecord struct {
	MoneyBind      int64 `json:"moneyBind,omitempty"`
	Money          int64 `json:"money,omitempty"`
	UsedFree       bool  `json:"usedFree,omitempty"`
	UsedBook       bool  `json:"usedBook,omitempty"`
	TicketTemplate int   `json:"ticketTemplate,omitempty"`
}

type TaskItem struct {
	TID        int                      `json:"tid"`
	ReserveDay string                   `json:"reserveDay,omitempty"`
	StartMs    int64                    `json:"startMs,omitempty"`
	Reward     dungeonrun.PendingReward `json:"reward,omitempty"`
	Paid       PaymentRecord            `json:"paid,omitempty"`
}

type State struct {
	Day          string     `json:"day"`
	FreeUsed     int        `json:"freeUsed"`
	StartedToday int        `json:"startedToday"`
	Active       *TaskItem  `json:"active,omitempty"`
	Queue        []TaskItem `json:"queue,omitempty"`
	Finished     []TaskItem `json:"finished,omitempty"`
}

func cloneTaskItem(in TaskItem) TaskItem {
	out := in
	if len(in.Reward.Items) > 0 {
		out.Reward.Items = make([]dungeonrun.RewardItem, len(in.Reward.Items))
		copy(out.Reward.Items, in.Reward.Items)
	}
	return out
}

func cloneState(st *State) *State {
	if st == nil {
		return &State{}
	}
	cp := &State{
		Day:          st.Day,
		FreeUsed:     st.FreeUsed,
		StartedToday: st.StartedToday,
	}
	if st.Active != nil {
		a := cloneTaskItem(*st.Active)
		cp.Active = &a
	}
	if len(st.Queue) > 0 {
		cp.Queue = make([]TaskItem, len(st.Queue))
		for i, item := range st.Queue {
			cp.Queue[i] = cloneTaskItem(item)
		}
	}
	if len(st.Finished) > 0 {
		cp.Finished = make([]TaskItem, len(st.Finished))
		for i, item := range st.Finished {
			cp.Finished[i] = cloneTaskItem(item)
		}
	}
	return cp
}

func parseTaskItem(raw interface{}) (TaskItem, bool) {
	if raw == nil {
		return TaskItem{}, false
	}
	b, err := json.Marshal(raw)
	if err != nil {
		return TaskItem{}, false
	}
	var item TaskItem
	if err := json.Unmarshal(b, &item); err != nil {
		return TaskItem{}, false
	}
	if item.TID <= 0 {
		return TaskItem{}, false
	}
	if _, _, ok := Lookup(item.TID); !ok {
		return TaskItem{}, false
	}
	return item, true
}

func unmarshalState(raw map[string]interface{}, now time.Time) *State {
	st := &State{Day: gametime.DayKey(now)}
	if raw == nil {
		return st
	}
	if day, ok := raw["day"].(string); ok && day != "" {
		st.Day = day
	}
	if v, ok := asInt(raw["freeUsed"]); ok && v >= 0 {
		st.FreeUsed = v
	}
	if v, ok := asInt(raw["startedToday"]); ok && v >= 0 {
		st.StartedToday = v
	}
	if active, ok := parseTaskItem(raw["active"]); ok {
		st.Active = &active
	}
	if list, ok := raw["queue"].([]interface{}); ok {
		for _, elem := range list {
			if item, valid := parseTaskItem(elem); valid {
				st.Queue = append(st.Queue, item)
			}
		}
	}
	if list, ok := raw["finished"].([]interface{}); ok {
		for _, elem := range list {
			if item, valid := parseTaskItem(elem); valid {
				st.Finished = append(st.Finished, item)
			}
		}
	}
	return st
}

func marshalState(st *State) (map[string]interface{}, error) {
	b, err := json.Marshal(st)
	if err != nil {
		return nil, err
	}
	out := make(map[string]interface{})
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func advanceState(st *State, now time.Time) bool {
	if st == nil {
		return false
	}
	changed := false
	today := gametime.DayKey(now)
	if st.Day != today {
		st.Day = today
		st.FreeUsed = 0
		st.StartedToday = 0
		changed = true
	}
	nowMs := now.UnixMilli()
	for st.Active != nil {
		entry, _, ok := Lookup(st.Active.TID)
		if !ok {
			st.Active = nil
			changed = true
			break
		}
		finishMs := st.Active.StartMs + entry.TotalDurationMs()
		if finishMs > nowMs {
			break
		}
		done := cloneTaskItem(*st.Active)
		st.Finished = append(st.Finished, done)
		st.Active = nil
		changed = true
		if len(st.Queue) > 0 {
			next := cloneTaskItem(st.Queue[0])
			next.StartMs = finishMs
			st.Active = &next
			st.Queue = st.Queue[1:]
		}
	}
	if st.Active == nil && len(st.Queue) > 0 {
		next := cloneTaskItem(st.Queue[0])
		next.StartMs = nowMs
		st.Active = &next
		st.Queue = st.Queue[1:]
		changed = true
	}
	return changed
}

func promoteQueueAt(st *State, startMs int64) {
	if st.Active != nil || len(st.Queue) == 0 {
		return
	}
	next := cloneTaskItem(st.Queue[0])
	next.StartMs = startMs
	st.Active = &next
	st.Queue = st.Queue[1:]
}

func hasDungeonKey(st *State, dungeonKey string) bool {
	if st == nil || dungeonKey == "" {
		return false
	}
	matches := func(tid int) bool {
		e, _, ok := Lookup(tid)
		return ok && e.DungeonKey == dungeonKey
	}
	if st.Active != nil && matches(st.Active.TID) {
		return true
	}
	for _, it := range st.Queue {
		if matches(it.TID) {
			return true
		}
	}
	for _, it := range st.Finished {
		if matches(it.TID) {
			return true
		}
	}
	return false
}

func wireFromState(st *State, level int, now time.Time) map[string]interface{} {
	var activeObj interface{}
	if st != nil && st.Active != nil {
		activeObj = map[string]interface{}{
			"id": st.Active.TID,
			"st": float64(st.Active.StartMs),
		}
	}
	queueMap := map[string]interface{}{}
	finishMap := map[string]interface{}{}
	useNum := 0
	if st != nil {
		useNum = st.FreeUsed
		for _, it := range st.Queue {
			queueMap[strconv.Itoa(it.TID)] = 1
		}
		for _, it := range st.Finished {
			finishMap[strconv.Itoa(it.TID)] = 1
		}
	}
	return map[string]interface{}{
		"todayNum": FreeQuotaForLevel(level),
		"useNum":   useNum,
		"ct":       float64(now.UnixMilli()),
		"data": map[string]interface{}{
			"data":   activeObj,
			"queue":  queueMap,
			"finish": finishMap,
		},
	}
}

func asInt(raw interface{}) (int, bool) {
	switch v := raw.(type) {
	case int:
		return v, true
	case int64:
		return int(v), true
	case float64:
		return int(v), true
	default:
		return 0, false
	}
}
