// FIX_62(C4) adapter tests: verifies all 200 Archer elemental chain IDs (100 base + 100 upgraded !)
// preserve Template.Multiplier, read Element from DB, set exact NextElements, and only give Phi Vũ! extra shots.
package combat

import (
	"fmt"
	"slices"
	"testing"

	domaincombat "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/testsupport/memrepo"
)

func TestFIX62C4_AllLevelsBaseAndUpgraded(t *testing.T) {
	type skillExpect struct {
		id           int
		elem         int
		extraShotPct float64
	}
	var expects []skillExpect
	addPair := func(baseID, upID, elem int, upExtra float64) {
		expects = append(expects,
			skillExpect{id: baseID, elem: elem, extraShotPct: 0},
			skillExpect{id: upID, elem: elem, extraShotPct: upExtra},
		)
	}

	phiVuBase := [10]int{1789, 1790, 1791, 1792, 1793, 1794, 1795, 1796, 1797, 1798}
	phiVuElems := [10]int{5, 6, 3, 4, 5, 6, 3, 4, 1, 2}
	for i := 0; i < 10; i++ {
		addPair(phiVuBase[i], 40101+i, phiVuElems[i], float64(i+1))
	}

	tinhHaBase := [10]int{1851, 1852, 1853, 1854, 1855, 1856, 1857, 1859, 1858, 1861}
	tinhHaUp := [10]int{40701, 40702, 40703, 40704, 40705, 40706, 40707, 40709, 40708, 40710}
	tinhHaElems := [10]int{2, 2, 2, 2, 1, 1, 1, 1, 2, 1}
	for i := 0; i < 10; i++ {
		addPair(tinhHaBase[i], tinhHaUp[i], tinhHaElems[i], 0)
	}

	vanThachBase := [10]int{1830, 1829, 1831, 1832, 1833, 1834, 1835, 1836, 1837, 1838}
	for i := 0; i < 10; i++ {
		addPair(vanThachBase[i], 40501+i, 4, 0)
	}

	fixedFamilies := []struct {
		baseStart int
		upStart   int
		elem      int
	}{
		{1799, 40201, 3},
		{1809, 40301, 4},
		{1819, 40401, 5},
		{1840, 40601, 6},
		{1862, 40801, 5},
		{1872, 40901, 3},
		{1882, 41001, 6},
	}
	for _, fam := range fixedFamilies {
		for i := 0; i < 10; i++ {
			addPair(fam.baseStart+i, fam.upStart+i, fam.elem, 0)
		}
	}

	if len(expects) != 200 {
		t.Fatalf("expected 200 C4 skills, got %d", len(expects))
	}

	rows := make([]string, 0, len(expects))
	for _, e := range expects {
		rows = append(rows, fmt.Sprintf(`{"id":%d,"name":"S%d","type":3,"target_type":4,"element":%d,"use_mp":20,"description":"Gây 135%% sát thương"}`, e.id, e.id, e.elem))
	}
	mgr := memrepo.GameData(t, map[string][]string{"TBL_SKILL": rows})
	adapter := NewGamedataSkillAdapter(mgr)

	wantNext := map[int][]int{
		1: {2},
		2: {3, 4, 5, 6},
		3: {4, 1},
		4: {5, 1},
		5: {6, 1},
		6: {3, 1},
	}
	for _, e := range expects {
		info := adapter.GetSkillInfo(e.id)
		if info == nil || info.Class == nil {
			t.Fatalf("skill %d missing ClassSkillProfile", e.id)
		}
		p := info.Class
		if p.Mode != domaincombat.ClassSkillDamage {
			t.Fatalf("skill %d Mode = %v, want ClassSkillDamage", e.id, p.Mode)
		}
		if p.DamageMult != 0 {
			t.Fatalf("skill %d must not override Template.Multiplier (DamageMult=%.2f)", e.id, p.DamageMult)
		}
		if info.Template.Multiplier != 1.35 {
			t.Fatalf("skill %d Template.Multiplier = %.2f, want 1.35", e.id, info.Template.Multiplier)
		}
		if p.Element != e.elem {
			t.Fatalf("skill %d Element = %d, want %d", e.id, p.Element, e.elem)
		}
		if !slices.Equal(p.NextElements, wantNext[e.elem]) {
			t.Fatalf("skill %d NextElements = %v, want %v", e.id, p.NextElements, wantNext[e.elem])
		}
		if p.ExtraShotDamagePct != e.extraShotPct {
			t.Fatalf("skill %d ExtraShotDamagePct = %.0f, want %.0f", e.id, p.ExtraShotDamagePct, e.extraShotPct)
		}
		if e.extraShotPct > 0 && p.ExtraShotChance != domaincombat.ClassSkillPhiVuExtraShotChance {
			t.Fatalf("skill %d ExtraShotChance = %.0f, want %.0f", e.id, p.ExtraShotChance, domaincombat.ClassSkillPhiVuExtraShotChance)
		}
		if e.extraShotPct == 0 && p.ExtraShotChance != 0 {
			t.Fatalf("skill %d unexpected ExtraShotChance = %.0f", e.id, p.ExtraShotChance)
		}
	}
}
