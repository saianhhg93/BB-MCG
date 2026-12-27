// Stage battle end dispatcher (deduplicates by battle ID) and party eligibility validator.
package stagerun

import (
	"context"
	"sync"

	appcombat "mcgame-server/internal/application/combat"
	domainchar "mcgame-server/internal/domain/character"
)

type StageEndHandler func(ctx context.Context, ev appcombat.StageBattleResult)

type Dispatcher struct {
	mu       sync.Mutex
	seen     map[string]struct{}
	handlers map[string]StageEndHandler
}

func NewDispatcher() *Dispatcher {
	return &Dispatcher{
		seen:     make(map[string]struct{}),
		handlers: make(map[string]StageEndHandler),
	}
}

func (d *Dispatcher) Register(stageKey string, fn StageEndHandler) {
	if d == nil || stageKey == "" || fn == nil {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.handlers[stageKey] = fn
}

func (d *Dispatcher) OnStageBattleEnd(ctx context.Context, ev appcombat.StageBattleResult) {
	if d == nil || ev.StageKey == "" || ev.BattleID == "" {
		return
	}
	d.mu.Lock()
	if _, dup := d.seen[ev.BattleID]; dup {
		d.mu.Unlock()
		return
	}
	d.seen[ev.BattleID] = struct{}{}
	fn := d.handlers[ev.StageKey]
	d.mu.Unlock()

	if fn != nil {
		fn(ctx, ev)
	}
}

func ValidatePartyLeader(inGroup, isLeader, isAFK bool) (bool, string) {
	if inGroup && !isLeader && !isAFK {
		return false, NotPartyLeaderMsg
	}
	return true, ""
}

func ValidatePartyMembers(members []*domainchar.Character, check func(*domainchar.Character) (bool, string)) (bool, string) {
	if len(members) < StageMinPlayers {
		return false, "Không tìm thấy thành viên đủ điều kiện khiêu chiến."
	}
	for _, m := range members {
		if m == nil {
			continue
		}
		if ok, msg := check(m); !ok {
			return false, msg
		}
	}
	return true, ""
}

func MaxMemberLevel(members []*domainchar.Character) int {
	maxLv := 1
	for _, m := range members {
		if m != nil && m.Level > maxLv {
			maxLv = m.Level
		}
	}
	return maxLv
}
