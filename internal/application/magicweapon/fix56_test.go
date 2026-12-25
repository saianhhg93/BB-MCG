// FIX_56: the artifact skills are those of the official guide: each position has its own pool, the grown skills appear at
// artifact levels 3 and 4, a reset stays in the pool of its position, and passives without a stat work in battles.
package magicweapon

import (
	"slices"
	"testing"

	domainitem "mcgame-server/internal/domain/item"
	domainmw "mcgame-server/internal/domain/magicweapon"
	"mcgame-server/internal/gamedata/models"
)

var guidePools = [][]int{
	{4764, 4837, 4786, 4777, 4794, 4836},
	{4795, 4798, 4807, 4814, 4826, 4823},
	{4802, 4808, 4811, 4840, 4833, 4859},
}

func TestFIX56_UpgradeGivesTheGrownSkills(t *testing.T) {
	worn := artifactOf(10, 700, 0, 500, 50)
	worn.SlotType, worn.SlotIndex = domainitem.SlotTypeEquipped, domainmw.SlotPositionMain-1
	f := newForge(t, 1<<40, worn)
	a := newAltar(t)
	f.svc.SetSkillGranter(NewSkillGranter(f.item, a.granter.skills, a.data, a.granter.logger))
	for level, count := range []int{1, 1, 2, 4, 4} {
		out, err := f.svc.Upgrade(f.ctx, 1, 10)
		if err != nil {
			t.Fatal(err)
		}
		got := domainmw.Skills(f.items.Get(10))
		if len(got) != count || got[0] != 4879 {
			t.Fatalf("level %d: skills %v, want %d", level+1, got, count)
		}
		if grew := level == 0 || level == 2 || level == 3; out.SkillsChanged != grew {
			t.Fatalf("level %d: skill list pushed %v, want %v", level+1, out.SkillsChanged, grew)
		}
		for index, id := range got[1:] {
			if !slices.Contains(guidePools[index], id) {
				t.Fatalf("skill %d on position %d", id, index+2)
			}
		}
	}
}

func TestFIX56_ResetStaysInThePositionPool(t *testing.T) {
	for position, pool := range map[int][]int{2: guidePools[0], 3: guidePools[1], 4: guidePools[2]} {
		seen := map[int]bool{}
		for step := range pool {
			gear := artifactOf(10, 700, 4, 500, 50)
			gear.Properties["t2"], gear.Properties["t3"], gear.Properties["t4"] = guidePools[0][0], guidePools[1][0], guidePools[2][0]
			f := newForge(t, 0, gear, stones(21, domainmw.StoneSkill, 1))
			f.svc.SetRoll(func() float64 { return (float64(step) + 0.5) / float64(len(pool)) })
			id, _, err := f.svc.ResetSkill(f.ctx, 1, 10, 21, position)
			if err != nil || !slices.Contains(pool, id) {
				t.Fatalf("position %d: skill %d %v", position, id, err)
			}
			seen[id] = true
		}
		if len(seen) != 6 || !seen[pool[0]] {
			t.Fatalf("position %d reached %v, want all six with the old one", position, seen)
		}
	}
}

func TestFIX56_SubArtifactsHaveTheirOwnFamilies(t *testing.T) {
	for token, want := range map[string][]int{
		"7-11": {4909, 4908, 4915}, "7-20": {4914, 4913}, "7-17": {4916, 4910}, "7-14": {4918, 4917, 4911}, "7-23": {5386, 5389, 5392},
		"7-12": {4852, 4853, 4846}, "7-21": {4847, 4848}, "7-18": {4845, 4851}, "7-15": {4843, 4844, 4923}, "7-24": {5387, 5390, 5393},
		"7-13": {4898, 4897, 4904}, "7-22": {4903, 4902, 5148}, "7-19": {4905, 4899, 5149}, "7-16": {4907, 4906, 4924}, "7-25": {5388, 5391, 5394},
	} {
		tpl := &models.EquiptTemplateTemplate{Kind: domainmw.ItemKind, Type: domainmw.ItemTypeSub, ArtifactSkill: token}
		if got := domainmw.SkillPool(tpl, 1); !slices.Equal(got, want) {
			t.Fatalf("%s: %v, want %v", token, got, want)
		}
		for index, id := range want {
			it := relic(1, 1, 0)
			if !domainmw.FillSkills(it, tpl, func(int) int { return index }) || domainmw.TSlotValue(it, 1) != id {
				t.Fatalf("%s rolled %v, want %d", token, domainmw.Skills(it), id)
			}
		}
	}
}

func TestFIX56_PassivesWithoutAStatReachTheBattle(t *testing.T) {
	data := []*domainitem.Item{
		relic(10, 1348, domainmw.SlotPositionMain, 4879), relic(11, 1430, domainmw.SlotPositionSub2, 5148),
		relic(12, 1418, domainmw.SlotPositionSub1, 4924), relic(13, 1663, domainmw.SlotPositionSub5, 5391),
	}
	a := newAltar(t, data...)
	if got, want := a.granter.BattleEffects(a.ctx, 1), (domainmw.BattleEffects{ExpPct: 6, SilverPct: 6, TurnSP: 7, BlockPhysicalPct: 7}); got != want {
		t.Fatalf("effects %+v, want %+v", got, want)
	}
	zero, full := 0, 100
	broken := a.items.Get(11)
	broken.Durability, broken.MaxDurability = &zero, &full
	a.items.Put(broken)
	a.move(t, 12, domainitem.SlotTypeBag, 12)
	a.move(t, 13, domainitem.SlotTypeBag, 13)
	if got := a.granter.BattleEffects(a.ctx, 1); got != (domainmw.BattleEffects{}) {
		t.Fatalf("effects %+v of taken off and broken pieces", got)
	}
}
