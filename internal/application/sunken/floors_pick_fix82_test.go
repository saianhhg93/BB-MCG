// FIX_82 floors about finding and unlocking: how each is completed and what does not count.
package sunken

import (
	"slices"
	"strings"
	"testing"
	"time"
)

func TestFix82_CoralKeys(t *testing.T) {
	d := onFloor(t, 1)
	if res := d.touch(2652, -1); res.Note == "" || res.JustCleared {
		t.Fatal("gate opened without keys")
	}
	keys := d.city().Floor.Key
	wrong := slices.IndexFunc([]int{0, 1, 2, 3}, func(i int) bool { return !slices.Contains(keys, i) })
	if f := d.touch(2651, wrong).Fight; f == nil || f.NPC != 2671 || f.Slot != AmbushSlot {
		t.Fatalf("empty chest: %+v", f)
	}
	if len(d.spawns(2651)) != CoralChests-1 {
		t.Fatal("the opened chest still stands")
	}
	for i, key := range keys {
		if res := d.touch(2651, key); res.Fight != nil {
			t.Fatal("key chest called a fight")
		}
		d.goal(i+1, false)
	}
	d.touch(2652, -1)
	d.goal(3, true)
	if len(d.spawns(npcChest)) != 1 || len(d.spawns(npcPortal)) != 1 || len(d.spawns(2651)) != 0 {
		t.Fatal("chest and portal did not replace the floor")
	}
}

func TestFix82_CaptiveSailors(t *testing.T) {
	d := onFloor(t, 5)
	f := d.touch(2659, -1).Fight
	enemies, err := d.s.Enemies(d.city(), f, 3)
	if err != nil || f.Rules.CaptiveID != 2346 {
		t.Fatalf("%+v %v", f, err)
	}
	if !slices.ContainsFunc(enemies[1:], func(e enemy) bool { return e.ID == 2346 && e.Life > 2*enemies[2].Life }) {
		t.Fatalf("captive is missing or weak: %+v", enemies)
	}
	d.finish(f, false, 0)
	d.goal(0, false)
	for range 3 {
		d.beat(2659, -1)
	}
	d.goal(3, true)
}

func TestFix82_JewelOrder(t *testing.T) {
	d := onFloor(t, 7)
	key := d.city().Floor.Key
	stand := func(i int) int { return []int{2661, 2662, 2663, 2664, 2665}[i] }
	d.touch(stand(key[0]), -1)
	d.goal(1, false)
	d.touch(stand(key[0]), -1)
	d.goal(1, false)
	d.touch(stand(key[2]), -1)
	d.goal(0, false)
	riddle := d.touch(npcStele, -1).Note
	for i := 1; i < 5; i++ {
		if !strings.Contains(riddle, jewelNames[key[i]]+" sáng ngay sau "+jewelNames[key[i-1]]) {
			t.Fatalf("riddle %q does not give %v", riddle, key)
		}
	}
	for _, i := range key {
		d.touch(stand(i), -1)
	}
	d.goal(5, true)
}

func TestFix82_KelpPearl(t *testing.T) {
	d := onFloor(t, 8)
	pearl := d.city().Floor.Key[0]
	misses := 0
	for i := range KelpBushes {
		if i == pearl || misses > KelpMisses {
			continue
		}
		res := d.touch(2672, i)
		misses++
		if (res.Fight != nil) != (misses > KelpMisses) || !strings.Contains(strings.Join(res.Say, " "), "Ngọc") {
			t.Fatalf("miss %d: %+v", misses, res.Step)
		}
	}
	d.goal(0, false)
	d.touch(2672, pearl)
	d.goal(1, true)
}

func TestFix82_ThreeLatchesThreePeople(t *testing.T) {
	d := onFloor(t, 11)
	d.touchBy(1, 2676, 0)
	d.touchBy(1, 2676, 1)
	d.goal(1, false)
	d.touchBy(2, 2676, 0)
	d.now = d.now.Add(LatchWindow)
	d.touchBy(3, 2676, 2)
	d.goal(1, false)
	d.tick(LatchWindow)
	d.goal(0, false)
	d.touchBy(1, 2676, 0)
	d.now = d.now.Add(LatchWindow - time.Second)
	d.touchBy(2, 2676, 1)
	d.touchBy(3, 2676, 2)
	d.goal(3, true)
}

func TestFix82_SeahorseRunsAway(t *testing.T) {
	d := onFloor(t, 12)
	last := -1
	for i := range SeahorseTouch - 1 {
		spots := d.spawns(2677)
		if len(spots) != 1 || spots[0].Slot == last {
			t.Fatalf("seahorse stands at %v after %d", spots, last)
		}
		last = spots[0].Slot
		d.touch(2677, -1)
		d.goal(i+1, false)
	}
	d.tick(SeahorseTime)
	d.goal(0, false)
	for range SeahorseTouch {
		d.touch(2677, -1)
	}
	d.goal(SeahorseTouch, true)
}

func TestFix82_PearlsAndEels(t *testing.T) {
	d := onFloor(t, 13)
	d.script(PearlEelPct-1, PearlEelPct)
	if f := d.touch(2678, 0).Fight; f == nil || f.NPC != 2679 {
		t.Fatal("no eel at 19")
	}
	if d.touch(2678, 1).Fight != nil {
		t.Fatal("eel at 20")
	}
	d.goal(2, false)
	d.tick(PearlTime)
	d.goal(0, false)
	if len(d.spawns(2678)) != PearlSpots {
		t.Fatal("pearls did not come back")
	}
	for range PearlNeed {
		d.touch(2678, -1)
	}
	d.goal(PearlNeed, true)
}
