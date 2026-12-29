// FIX_93 rules: the truth gates always lead out, returning copies never share a spot, and only standing copies count.
package dungeonrun

import (
	"context"
	"errors"
	"testing"
)

var truthPlatforms = map[Point][]int{
	m46Start: {2434, 2435, 2436}, m46Bread: {2421, 2422, 2447, 2448}, m46Blank: {2424, 2425, 2426},
	m46Pyoco: {2427, 2428, 2429, 2430}, m46Tiger: {2431, 2432, 2433}, m46Light: {2437, 2441, 2449, 2450},
	m46Shroom: {2438, 2439, 2440, 2423},
}

func stepsToLight(from Point) int {
	seen, queue := map[Point]int{from: 0}, []Point{from}
	for len(queue) > 0 {
		here := queue[0]
		queue = queue[1:]
		for _, gate := range truthPlatforms[here] {
			if gate == DigitalLightGateNPCID {
				return seen[here] + 1
			}
			if _, done := seen[M46Portals[gate]]; !done {
				seen[M46Portals[gate]] = seen[here] + 1
				queue = append(queue, M46Portals[gate])
			}
		}
	}
	return -1
}

func TestFix93_EveryPlatformHasAWayOut(t *testing.T) {
	spec, ok := SpecByKey(DigitalWorldKey)
	if !ok {
		t.Fatal("not registered")
	}
	gates := 0
	for platform, ids := range truthPlatforms {
		gates += len(ids)
		if stepsToLight(platform) < 0 {
			t.Errorf("no way out from %v", platform)
		}
		for _, id := range ids {
			rule := spec.Gates[id]
			if id == DigitalLightGateNPCID {
				if rule.ToMap != DigitalIslandMap || rule.Landing != nil {
					t.Errorf("light gate %+v", rule)
				}
				continue
			}
			if rule.Landing == nil || *rule.Landing != M46Portals[id] || *rule.Landing == platform {
				t.Errorf("gate %d on %v leads to %v", id, platform, rule.Landing)
			}
		}
	}
	if gates != 25 || stepsToLight(m46Start) != 3 {
		t.Errorf("%d gates, %d steps", gates, stepsToLight(m46Start))
	}
}

func TestFix93_ReturningCopiesNeverShareASpot(t *testing.T) {
	spec, _ := SpecByKey(DigitalWorldKey)
	for _, rule := range spec.Spawns {
		if !rule.renews() {
			continue
		}
		if len(rule.Points)%rule.Standing != 0 || len(rule.Points) < 2*rule.Standing {
			t.Errorf("npc %d: %d points for %d copies", rule.NPCID, len(rule.Points), rule.Standing)
		}
	}
	p, taken := &Progress{}, 0
	rule, _ := spec.spawnRule(DigitalTinyQNPCID)
	for i := range 200 {
		spots, ids := map[Point]bool{}, map[int]bool{}
		for _, sp := range spec.spawnsOn(7, p, DigitalForestMap) {
			spots[Point{sp.X, sp.Y}], ids[sp.ID] = true, true
		}
		if len(spots) != rule.Standing || len(ids) != rule.Standing {
			t.Fatalf("after %d: %d spots, %d ids", i, len(spots), len(ids))
		}
		slot := rule.slots(p)[taken]
		rule.take(p, slot)
		if rule.visible(p, slot) {
			t.Fatal("a taken copy still stands")
		}
		taken = (taken + i) % rule.Standing
	}
	ids := map[int]int{}
	for turn := range renewIDCycle {
		for home := range M46GearStanding {
			q := &Progress{Marks: map[int]bool{DigitalTinyQNPCID: true}, Turns: map[int]map[int]int{DigitalGearNPCID: {home: turn}}}
			for _, sp := range spec.spawnsOn(7, q, DigitalIslandMap) {
				if other, seen := ids[sp.ID]; seen && other != sp.NPCID {
					t.Fatalf("id %d stands for %d and %d", sp.ID, other, sp.NPCID)
				}
				ids[sp.ID] = sp.NPCID
				if sp.ID >= SpawnBase(8) {
					t.Fatalf("id %d belongs to the next run", sp.ID)
				}
			}
		}
	}
}

func TestFix93_TalkOdds(t *testing.T) {
	counts := map[TalkKind]int{}
	for i := range 100 {
		counts[drawTalk(M46Talk, func(n int) int {
			if n != 100 {
				t.Fatalf("weights add up to %d", n)
			}
			return i
		}).Kind]++
	}
	if counts[TalkGift] != 50 || counts[TalkFight] != 25 || counts[TalkBless] != 15 || counts[TalkPrank] != 10 {
		t.Fatalf("odds %v", counts)
	}
	if got := (TalkOutcome{HPPct: 30}).ChangeHP(0, 100); got != 0 {
		t.Fatalf("a talk revived to %d", got)
	}
	if got := (TalkOutcome{HPPct: 30}).ChangeHP(90, 100); got != 100 {
		t.Fatalf("blessed over the maximum: %d", got)
	}
}

func TestFix93_ProgressCloneKeepsTurnsApart(t *testing.T) {
	p := Progress{Turns: map[int]map[int]int{1: {0: 1}}, Abandoned: true}
	c := p.Clone()
	c.Turns[1][0] = 5
	back := ParseProgress(p.Marshal())
	if p.Turns[1][0] != 1 || back.Turns[1][0] != 1 || !back.Abandoned {
		t.Fatalf("%+v %+v", p, back)
	}
}

func TestFix93_StaleCopyIsRefused(t *testing.T) {
	svc := NewService(nil)
	svc.runs[1] = &Run{ID: 1, Dungeon: DigitalWorldKey, Status: RunStatusActive}
	err := svc.takeSpawn(context.Background(), 1, Spawn{NPCID: DigitalTinyQNPCID, Slot: M46ShardStanding}, nil)
	if !errors.Is(err, ErrSpawnGone) {
		t.Fatalf("took a copy that is not there yet: %v", err)
	}
}
