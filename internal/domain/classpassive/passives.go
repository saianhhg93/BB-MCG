// Exact FIX_63 registry of the 112 single-class passive skills (kind=2, type=11, use_env=1).
// Section 4.1 entries read stats from gamedata buffs; sections 4.2 and 4.3 carry exact DB description numbers.
package classpassive

import "sort"

type Kind int

const (
	KindStatBuffDB Kind = iota
	KindStatDesc
	KindBattlePetPair
	KindPetPassive
	KindNoOp
)

type CombatEffects struct {
	ElementChainDamageMult float64
	BattlePetPairPct       int
	PetCatchRateBonus      int
	PetExpPct              int
	PetDebuffResist        float64
}

type Spec struct {
	SkillID           int
	Kind              Kind
	IgnoreCounterProp bool
	CriticalDamage    float64
	MaxHPFlat         int
	AttackPct         int
	DefensePct        int
	MagicDefPct       int
	HitFlat           int
	DodgeFlat         int
	ReduceHurt1       int
	ReduceHurt2       int
	DebuffResist      float64
	BattlePetPairPct  int
	PetCatchRateBonus int
	PetExpPct         int
	PetDebuffResist   float64
}

var registry = map[int]Spec{}

func register(s Spec) {
	registry[s.SkillID] = s
}

func init() {
	for _, id := range []int{1716, 1717, 1718, 1719, 1720, 1721, 1722, 1723, 1788, 1725} {
		register(Spec{SkillID: id, Kind: KindStatBuffDB})
	}
	for id := 1736; id <= 1745; id++ {
		register(Spec{SkillID: id, Kind: KindStatBuffDB})
	}
	register(Spec{SkillID: 3423, Kind: KindStatBuffDB, IgnoreCounterProp: true, CriticalDamage: 50})
	for id := 2134; id <= 2138; id++ {
		register(Spec{SkillID: id, Kind: KindStatBuffDB})
	}
	for id := 2225; id <= 2229; id++ {
		register(Spec{SkillID: id, Kind: KindStatBuffDB})
	}
	for id := 2278; id <= 2287; id++ {
		register(Spec{SkillID: id, Kind: KindStatBuffDB})
	}

	nangThuanHP := [10]int{0, 0, 0, 0, 0, 9000, 11000, 14000, 17000, 20000}
	for i := 0; i < 10; i++ {
		register(Spec{
			SkillID:    1086 + i,
			Kind:       KindStatDesc,
			DefensePct: (i + 1) * 5,
			MaxHPFlat:  nangThuanHP[i],
		})
	}

	register(Spec{
		SkillID:     3422,
		Kind:        KindStatDesc,
		DefensePct:  30,
		MagicDefPct: 30,
	})

	thanThanhIDs := [10]int{1977, 1978, 1981, 1982, 1983, 1984, 1985, 1986, 1988, 1989}
	thanThanhRes := [10]float64{1, 4, 6, 8, 10, 12, 14, 16, 18, 20}
	for i := 0; i < 10; i++ {
		register(Spec{
			SkillID:      thanThanhIDs[i],
			Kind:         KindStatDesc,
			ReduceHurt1:  i + 1,
			ReduceHurt2:  i + 1,
			DebuffResist: thanThanhRes[i],
		})
	}

	huuDuongDodge := [5]int{14, 17, 21, 25, 29}
	huuDuongHit := [5]int{8, 10, 12, 15, 18}
	for i := 0; i < 5; i++ {
		register(Spec{
			SkillID:   2139 + i,
			Kind:      KindStatDesc,
			DodgeFlat: huuDuongDodge[i],
			HitFlat:   huuDuongHit[i],
		})
	}

	phatHyPct := [10]int{5, 7, 9, 13, 17, 21, 25, 30, 35, 40}
	for i := 0; i < 10; i++ {
		register(Spec{
			SkillID:          2154 + i,
			Kind:             KindBattlePetPair,
			BattlePetPairPct: phatHyPct[i],
		})
	}

	dichCanAtk := [5]int{14, 17, 21, 25, 29}
	dichCanHit := [5]int{6, 8, 10, 12, 15}
	for i := 0; i < 5; i++ {
		register(Spec{
			SkillID:   2230 + i,
			Kind:      KindStatDesc,
			AttackPct: dichCanAtk[i],
			HitFlat:   dichCanHit[i],
		})
	}

	for id := 2164; id <= 2173; id++ {
		register(Spec{SkillID: id, Kind: KindNoOp})
	}

	phucPhapIDs := [10]int{2175, 2177, 2176, 2178, 2179, 2180, 2181, 2182, 2183, 2184}
	for i := 0; i < 10; i++ {
		register(Spec{
			SkillID:           phucPhapIDs[i],
			Kind:              KindPetPassive,
			PetCatchRateBonus: i + 1,
		})
	}

	kichTriExp := [10]int{5, 6, 7, 9, 11, 14, 17, 21, 25, 29}
	for i := 0; i < 10; i++ {
		register(Spec{
			SkillID:         2205 + i,
			Kind:            KindPetPassive,
			PetExpPct:       kichTriExp[i],
			PetDebuffResist: float64((i + 1) * 5),
		})
	}
}

func Lookup(skillID int) (Spec, bool) {
	spec, ok := registry[skillID]
	return spec, ok
}

func AllSkillIDs() []int {
	ids := make([]int, 0, len(registry))
	for id := range registry {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	return ids
}
