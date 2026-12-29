// NPCs that never run out: a taken copy comes back at another point until the objective is met.
//
// The slot of such a copy grows by Standing every time it is taken, so a click or a won battle on an earlier copy is
// refused. Points must hold a multiple of Standing, at least twice as many, or a copy would come back on the same spot.
package dungeonrun

import (
	"context"
	"maps"
)

const renewIDCycle = 8

func (r SpawnRule) renews() bool {
	return r.Standing > 0
}

func (r SpawnRule) idWidth() int {
	if r.renews() {
		return r.Standing * renewIDCycle
	}
	return max(len(r.Points), 1)
}

func (r SpawnRule) slots(p *Progress) []int {
	count := len(r.Points)
	if r.renews() {
		count = r.Standing
	}
	out := make([]int, count)
	for i := range out {
		out[i] = i
		if r.renews() {
			out[i] += r.Standing * p.Turns[r.NPCID][i]
		}
	}
	return out
}

func (r SpawnRule) taken(p *Progress, slot int) bool {
	if !r.renews() {
		return p.gone(r.NPCID, slot)
	}
	return p.Turns[r.NPCID][slot%r.Standing] != slot/r.Standing
}

func (r SpawnRule) take(p *Progress, slot int) {
	if !r.renews() {
		p.setGone(r.NPCID, slot)
		return
	}
	if p.Turns == nil {
		p.Turns = make(map[int]map[int]int)
	}
	if p.Turns[r.NPCID] == nil {
		p.Turns[r.NPCID] = make(map[int]int)
	}
	p.Turns[r.NPCID][slot%r.Standing]++
}

func (s *Service) takeSpawn(ctx context.Context, runID int64, spawn Spawn, then func(p *Progress)) error {
	spec, _ := SpecByKey(spawnToSpec[spawn.NPCID])
	rule, _ := spec.spawnRule(spawn.NPCID)
	taken, err := s.mutateFlag(ctx, runID, func(p *Progress) bool {
		if p.Done(spawn.NPCID) || rule.taken(p, spawn.Slot) {
			return false
		}
		rule.take(p, spawn.Slot)
		if then != nil {
			then(p)
		}
		return true
	})
	if err == nil && !taken {
		err = ErrSpawnGone
	}
	return err
}

func cloneTurns(src map[int]map[int]int) map[int]map[int]int {
	if len(src) == 0 {
		return nil
	}
	out := make(map[int]map[int]int, len(src))
	for npcID, turns := range src {
		out[npcID] = maps.Clone(turns)
	}
	return out
}
