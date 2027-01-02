// FIX_124 creature defense balance verification and real-data report generator (Round 2: F1 + K7).
// Builds reference players through Character.RecalculateStats + ApplyEquipmentBonuses and Pet.RecalculateStats.
package combat

import (
	"math"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domaincombat "mcgame-server/internal/domain/combat"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/domain/stats"
	"mcgame-server/internal/gamedata/models"
)

type refGearRow struct {
	atk, mdef, def, hp int
}

var fix124GearByLevel = map[int]refGearRow{
	30: {184, 148, 192, 450}, 40: {274, 222, 288, 750}, 50: {410, 336, 434, 1100},
	60: {616, 501, 652, 1700}, 70: {861, 652, 849, 2400}, 80: {1205, 849, 1100, 3500},
	90: {1688, 1100, 1431, 4800}, 100: {2363, 1431, 1862, 6200}, 110: {2835, 1576, 2050, 7800},
	120: {3402, 1732, 2252, 9100}, 130: {4083, 1906, 2478, 10500}, 140: {4501, 2410, 3135, 12000},
	150: {5003, 3015, 3924, 13418}, 160: {5837, 3741, 4867, 16000}, 170: {5837, 3741, 4867, 16000},
}

type refTierSpec struct {
	name                                                string
	starMult                                            float64
	makerAtk, makerHP, soulAtk, soulHP, gemMain, gemSta int
}

var fix124Tiers = []refTierSpec{
	{"Yeu", 1.33, 0, 0, 0, 0, 0, 0},
	{"TB", 1.77, 8, 16, 36, 24, 36, 20},
	{"Manh", 2.60, 20, 40, 84, 96, 180, 60},
}

func fix124GearForLevel(level int) refGearRow {
	tiers := []int{30, 40, 50, 60, 70, 80, 90, 100, 110, 120, 130, 140, 150, 160, 170}
	chosen := 30
	for _, lv := range tiers {
		if lv <= level {
			chosen = lv
		}
	}
	return fix124GearByLevel[chosen]
}

func buildFix124RefPlayer(level int, isMagic bool, tier refTierSpec) *domainchar.Character {
	c := &domainchar.Character{Level: level, CriticalDmg: 150}
	if isMagic {
		c.ClassID = 4
		c.SetClassAptitudes(1600, 1700, 1700, 2700, 2300)
		c.Strength, c.Agility, c.Stamina, c.Intelligence, c.Spirit = 8+(level-1), 10+(level-1), 5+(level-1), 15+(level-1), 12+(level-1)
	} else {
		c.ClassID = 6
		c.SetClassAptitudes(2500, 2200, 2200, 1500, 1600)
		c.Strength, c.Agility, c.Stamina, c.Intelligence, c.Spirit = 12+(level-1), 12+(level-1), 10+(level-1), 8+(level-1), 8+(level-1)
	}
	pts := (level - 1) * domainchar.AttributePointsPerLevel
	mainPts := int(float64(pts) * 0.8)
	staPts := pts - mainPts
	if isMagic {
		c.Intelligence += mainPts
	} else {
		c.Strength += mainPts
	}
	c.Stamina += staPts
	c.RecalculateStats()

	gear := fix124GearForLevel(level)
	b := domainchar.NewEquipmentStatBonuses()
	if isMagic {
		b.AddFlat(domainchar.PropMagicAttack, int(float64(gear.atk)*tier.starMult))
		b.AddFlat(domainchar.PropDefense, int(float64(gear.mdef)*tier.starMult))
		b.AddFlat(domainchar.PropMagicDef, int(float64(gear.mdef)*tier.starMult))
		b.AddFlat(domainchar.PropIntelligence, tier.gemMain)
		if tier.makerAtk+tier.soulAtk > 0 {
			b.AddPercent(domainchar.PropMagicAttack, tier.makerAtk+tier.soulAtk)
		}
	} else {
		b.AddFlat(domainchar.PropAttack, int(float64(gear.atk)*tier.starMult))
		b.AddFlat(domainchar.PropDefense, int(float64(gear.def)*tier.starMult))
		b.AddFlat(domainchar.PropMagicDef, int(float64(gear.mdef)*tier.starMult))
		b.AddFlat(domainchar.PropStrength, tier.gemMain)
		if tier.makerAtk+tier.soulAtk > 0 {
			b.AddPercent(domainchar.PropAttack, tier.makerAtk+tier.soulAtk)
		}
	}
	b.AddFlat(domainchar.PropStamina, tier.gemSta)
	b.AddFlat(domainchar.PropMaxHP, gear.hp)
	if tier.makerHP+tier.soulHP > 0 {
		b.AddPercent(domainchar.PropMaxHP, tier.makerHP+tier.soulHP)
	}
	c.ApplyEquipmentBonuses(b)
	c.CurrentHP = c.MaxHP
	return c
}

func buildFix124RefPet(level int) *domainpet.Pet {
	p := &domainpet.Pet{
		ID: 1, Name: "Pet", Level: level, GrowRate: 0.8,
		AptStrength: 3650, AptAgility: 2980, AptStamina: 2130, AptIntelligence: 1500, AptEnergy: 1200,
		CreatureData: map[string]interface{}{
			"id": 70, "attStrength": 20, "attAgility": 15, "attStamina": 15, "attIntelligence": 10, "attEnergy": 10,
			"growBase": 0.8,
		},
	}
	p.RecalculateStats()
	return p
}

type fix124Specimen struct {
	group    string
	name     string
	level    int
	scalePct int
	defPcts  []int
	tpl      models.CreatureTemplate
}

var fix124Specimens = []fix124Specimen{
	{"Quái bản đồ", "Cổ Thụ Lá Khô", 30, 100, nil, models.CreatureTemplate{ID: 122, Name: "Cổ Thụ Lá Khô", AttStrength: 3, AptStrength: 1000, AttStamina: 6, AptStamina: 2000, AttAgility: 2, AptAgility: 1000, AttIntelligence: 6, AptIntelligence: 1800, AttEnergy: 6, AptEnergy: 2000, GrowBase: 0.8, Life: 3500}},
	{"Quái bản đồ", "Tiểu Tiểu Ma Cát", 50, 100, nil, models.CreatureTemplate{ID: 833, Name: "Tiểu Tiểu Ma Cát", AttStrength: 10, AptStrength: 2000, AttStamina: 22, AptStamina: 3000, AttAgility: 10, AptAgility: 2000, AttIntelligence: 15, AptIntelligence: 2500, AttEnergy: 20, AptEnergy: 3000, GrowBase: 0.8, Life: 3500}},
	{"Quái bản đồ", "Cây Xương Rồng", 70, 100, nil, models.CreatureTemplate{ID: 287, Name: "Cây Xương Rồng", AttStrength: 10, AptStrength: 980, AttStamina: 30, AptStamina: 3390, AttAgility: 10, AptAgility: 920, AttIntelligence: 25, AptIntelligence: 2320, AttEnergy: 30, AptEnergy: 3390, GrowBase: 0.8, Life: 3500}},
	{"Quái bản đồ", "Lan Thảo Tinh", 90, 100, nil, models.CreatureTemplate{ID: 40, Name: "Lan Thảo Tinh", AttStrength: 12, AptStrength: 1500, AttStamina: 35, AptStamina: 3200, AttAgility: 12, AptAgility: 1500, AttIntelligence: 25, AptIntelligence: 2800, AttEnergy: 28, AptEnergy: 3200, GrowBase: 0.8, Life: 3500}},
	{"Quái bản đồ", "Tuyết Thú Mã Não", 110, 100, nil, models.CreatureTemplate{ID: 998, Name: "Tuyết Thú Mã Não", AttStrength: 35, AptStrength: 3200, AttStamina: 32, AptStamina: 3200, AttAgility: 28, AptAgility: 2800, AttIntelligence: 20, AptIntelligence: 2400, AttEnergy: 20, AptEnergy: 2400, GrowBase: 0.8, Life: 3500}},
	{"Quái bản đồ", "Điêu Linh Chiến Sĩ", 130, 100, nil, models.CreatureTemplate{ID: 820, Name: "Điêu Linh Chiến Sĩ", AttStrength: 40, AptStrength: 3300, AttStamina: 23, AptStamina: 3000, AttAgility: 33, AptAgility: 3300, AttIntelligence: 21, AptIntelligence: 2300, AttEnergy: 22, AptEnergy: 2620, GrowBase: 0.8, Life: 3500}},
	{"Quái bản đồ", "Thiên Không Nấm", 150, 100, nil, models.CreatureTemplate{ID: 2149, Name: "Thiên Không Nấm", AttStrength: 31, AptStrength: 2580, AttStamina: 37, AptStamina: 3960, AttAgility: 40, AptAgility: 4360, AttIntelligence: 26, AptIntelligence: 2380, AttEnergy: 26, AptEnergy: 3320, GrowBase: 0.8, Life: 30000}},
	{"Boss bản đồ", "Thủ Lĩnh Cổ Thụ", 30, 100, nil, models.CreatureTemplate{ID: 189, Name: "Thủ Lĩnh Cổ Thụ", AttStrength: 60, AptStrength: 2500, AttStamina: 120, AptStamina: 3000, AttAgility: 40, AptAgility: 2000, AttIntelligence: 60, AptIntelligence: 2500, AttEnergy: 50, AptEnergy: 2500, GrowBase: 0.8, Life: 3500}},
	{"Boss bản đồ", "Mẫu Dạ Xoa", 50, 100, nil, models.CreatureTemplate{ID: 196, Name: "Mẫu Dạ Xoa", AttStrength: 155, AptStrength: 3000, AttStamina: 140, AptStamina: 3000, AttAgility: 55, AptAgility: 2500, AttIntelligence: 150, AptIntelligence: 2500, AttEnergy: 55, AptEnergy: 2500, GrowBase: 0.8, Life: 3500}},
	{"Boss bản đồ", "Bối Bối Long", 90, 100, nil, models.CreatureTemplate{ID: 33, Name: "Bối Bối Long", AttStrength: 500, AptStrength: 4500, AttStamina: 400, AptStamina: 3500, AttAgility: 300, AptAgility: 4000, AttIntelligence: 250, AptIntelligence: 2000, AttEnergy: 150, AptEnergy: 2000, GrowBase: 0.8, Life: 3500}},
	{"Boss bản đồ", "Đại Sứ Băng Tuyết", 130, 100, nil, models.CreatureTemplate{ID: 734, Name: "Đại Sứ Băng Tuyết", AttStrength: 380, AptStrength: 4100, AttStamina: 400, AptStamina: 2800, AttAgility: 450, AptAgility: 3900, AttIntelligence: 350, AptIntelligence: 2700, AttEnergy: 420, AptEnergy: 3100, GrowBase: 1.0, Life: 3500}},
	{"Boss ngày", "Ốc Giáo Quan", 30, 100, nil, models.CreatureTemplate{ID: 353, Name: "Ốc Giáo Quan", AttStrength: 40, AptStrength: 2000, AttStamina: 80, AptStamina: 2000, AttAgility: 15, AptAgility: 2000, AttIntelligence: 50, AptIntelligence: 2000, AttEnergy: 30, AptEnergy: 2000, GrowBase: 0.8, Life: 3500}},
	{"Boss ngày", "Thầy Tế Lễ", 70, 100, nil, models.CreatureTemplate{ID: 1017, Name: "Thầy Tế Lễ", AttStrength: 70, AptStrength: 2500, AttStamina: 180, AptStamina: 3000, AttAgility: 50, AptAgility: 2500, AttIntelligence: 250, AptIntelligence: 3000, AttEnergy: 180, AptEnergy: 3000, GrowBase: 0.8, Life: 3500}},
	{"Boss ngày", "Thanatos", 110, 100, nil, models.CreatureTemplate{ID: 1985, Name: "Thanatos", AttStrength: 300, AptStrength: 3000, AttStamina: 300, AptStamina: 3000, AttAgility: 300, AptAgility: 3000, AttIntelligence: 300, AptIntelligence: 3500, AttEnergy: 300, AptEnergy: 3500, GrowBase: 0.8, Life: 3500}},
	{"Boss ngày", "Solomon", 140, 100, nil, models.CreatureTemplate{ID: 1932, Name: "Solomon", AttStrength: 1100, AptStrength: 5000, AttStamina: 800, AptStamina: 5000, AttAgility: 600, AptAgility: 4000, AttIntelligence: 700, AptIntelligence: 7000, AttEnergy: 2000, AptEnergy: 5000, GrowBase: 1.0, Life: 3500}},
	{"Boss ngày", "Mehdi Urboss", 150, 100, nil, models.CreatureTemplate{ID: 2012, Name: "Mehdi Urboss", AttStrength: 1100, AptStrength: 5000, AttStamina: 800, AptStamina: 5000, AttAgility: 600, AptAgility: 4000, AttIntelligence: 700, AptIntelligence: 7000, AttEnergy: 2000, AptEnergy: 5000, GrowBase: 1.0, Life: 3500, ResiDefy: 10}},
	{"Boss ngày", "Rada", 160, 100, nil, models.CreatureTemplate{ID: 2196, Name: "Rada", AttStrength: 1100, AptStrength: 5000, AttStamina: 800, AptStamina: 5000, AttAgility: 600, AptAgility: 4000, AttIntelligence: 700, AptIntelligence: 7000, AttEnergy: 2000, AptEnergy: 5000, GrowBase: 1.0, Life: 20000, ResiDefy: 10000}},
	{"Boss ngày", "Bula", 170, 100, nil, models.CreatureTemplate{ID: 2286, Name: "Bula", AttStrength: 2000, AptStrength: 6250, AttStamina: 2000, AptStamina: 6250, AttAgility: 1200, AptAgility: 5000, AttIntelligence: 1600, AptIntelligence: 8750, AttEnergy: 3500, AptEnergy: 6250, GrowBase: 1.0, Life: 500000, ResiDefy: 10000}},
	{"Phó bản", "Pharaoh Cabu III (M35 10%)", 60, 10, []int{10}, models.CreatureTemplate{ID: 321, Name: "Pharaoh Cabu III", AttStrength: 900, AptStrength: 4000, AttStamina: 600, AptStamina: 4000, AttAgility: 300, AptAgility: 3000, AttIntelligence: 400, AptIntelligence: 3000, AttEnergy: 800, AptEnergy: 3000, GrowBase: 1.0, Life: 3500}},
	{"Phó bản", "Di Tích - Viêm Ma Tử (5%)", 150, 5, []int{5}, models.CreatureTemplate{ID: 2209, Name: "Viêm Ma Tử", AttStrength: 1100, AptStrength: 5000, AttStamina: 800, AptStamina: 5000, AttAgility: 600, AptAgility: 4000, AttIntelligence: 700, AptIntelligence: 7000, AttEnergy: 2000, AptEnergy: 5000, GrowBase: 1.0, Life: 3500}},
	{"Phó bản", "Mê Huyễn - Cự Ma (6%)", 60, 6, []int{6}, models.CreatureTemplate{ID: 1006, Name: "Cự Ma Mê Huyễn", AttStrength: 1100, AptStrength: 5000, AttStamina: 800, AptStamina: 5000, AttAgility: 600, AptAgility: 4000, AttIntelligence: 700, AptIntelligence: 7000, AttEnergy: 600, AptEnergy: 5000, GrowBase: 1.0, Life: 3500, ResiDefy: 30}},
	{"Phó bản", "Kiếm Thánh M40 (8%)", 100, 8, []int{8}, models.CreatureTemplate{ID: 2192, Name: "Kiếm Thánh", AttStrength: 400, AptStrength: 4800, AttStamina: 500, AptStamina: 3600, AttAgility: 400, AptAgility: 3200, AttIntelligence: 500, AptIntelligence: 1200, AttEnergy: 400, AptEnergy: 1700, GrowBase: 0.8, Life: 20000, ResiDefy: 10000}},
	{"Tháp/Vượt ải", "Tháp M43 Tầng 1 (6.05%)", 100, 1, []int{1, 605}, models.CreatureTemplate{ID: 2192, Name: "Kiếm Thánh", AttStrength: 400, AptStrength: 4800, AttStamina: 500, AptStamina: 3600, AttAgility: 400, AptAgility: 3200, AttIntelligence: 500, AptIntelligence: 1200, AttEnergy: 400, AptEnergy: 1700, GrowBase: 0.8, Life: 20000, ResiDefy: 10000}},
	{"Tháp/Vượt ải", "Tháp M43 Tầng 100 (11%)", 150, 1, []int{1, 1100}, models.CreatureTemplate{ID: 2192, Name: "Kiếm Thánh", AttStrength: 400, AptStrength: 4800, AttStamina: 500, AptStamina: 3600, AttAgility: 400, AptAgility: 3200, AttIntelligence: 500, AptIntelligence: 1200, AttEnergy: 400, AptEnergy: 1700, GrowBase: 0.8, Life: 20000, ResiDefy: 10000}},
	{"Tháp/Vượt ải", "Avatar (Kiếp Nạn Vô Ưu)", 150, 100, nil, models.CreatureTemplate{ID: 1307, Name: "Avatar", AttStrength: 250, AptStrength: 2500, AttStamina: 400, AptStamina: 4000, AttAgility: 300, AptAgility: 3000, AttIntelligence: 250, AptIntelligence: 2500, AttEnergy: 600, AptEnergy: 4000, GrowBase: 1.0, Life: 3500}},
	{"Tháp/Vượt ải", "Kiếm Thánh (Hành Lang)", 150, 100, nil, models.CreatureTemplate{ID: 2192, Name: "Kiếm Thánh", AttStrength: 400, AptStrength: 4800, AttStamina: 500, AptStamina: 3600, AttAgility: 400, AptAgility: 3200, AttIntelligence: 500, AptIntelligence: 1200, AttEnergy: 400, AptEnergy: 1700, GrowBase: 0.8, Life: 20000, ResiDefy: 10000}},
	{"Nhiệm vụ", "Vong Linh Địa Ngục", 110, 100, nil, models.CreatureTemplate{ID: 511, Name: "Vong Linh Địa Ngục", AttStrength: 420, AptStrength: 3300, AttStamina: 280, AptStamina: 3500, AttAgility: 360, AptAgility: 3400, AttIntelligence: 100, AptIntelligence: 2700, AttEnergy: 340, AptEnergy: 3600, GrowBase: 0.8, Life: 3500}},
	{"Nhiệm vụ", "Long Phi Dực (25% NV phái)", 120, 25, []int{25}, models.CreatureTemplate{ID: 611, Name: "Long Phi Dực", AttStrength: 300, AptStrength: 3200, AttStamina: 240, AptStamina: 1800, AttAgility: 320, AptAgility: 4150, AttIntelligence: 330, AptIntelligence: 3500, AttEnergy: 360, AptEnergy: 3800, GrowBase: 1.0, Life: 3500}},
}

func specimenDefenses(s fix124Specimen) (hp, oldD, newD, oldM, newM int, st NPCTemplateData) {
	tpl := s.tpl
	st = CalculateCreatureStats(&tpl, s.level)
	hp = max(1, st.Life*s.scalePct/100)
	if len(s.defPcts) > 0 {
		oldD, newD = ScaleRawDefenseForLevel(st.RawDefense, s.level, s.defPcts...)
		oldM, newM = ScaleRawDefenseForLevel(st.RawMagicDefense, s.level, s.defPcts...)
		if s.defPcts[0] == 1 && len(s.defPcts) > 1 {
			hp = max(1, hp*s.defPcts[1]/100)
		}
		return
	}
	oldD, newD = st.RawDefense, st.Defense
	oldM, newM = st.RawMagicDefense, st.MagicDefense
	return
}

func oldFormulaDmg(atk, def, lv int) float64 {
	s := max(300.0+float64(lv)*5.0, float64(atk)*0.75)
	return max(1.0, float64(atk)*s/(s+float64(def)))
}

func newFormulaDmg(atk, def int) float64 {
	return max(1.0, domaincombat.ComputeCoreDamage(domaincombat.CoreDamageInput{Attack: float64(atk), Defense: float64(def), SkillMultiplier: 1}))
}

func hitsToKill(hp int, dmg float64) int {
	if hp <= 0 {
		return 0
	}
	return int(math.Ceil(float64(hp) / max(1.0, dmg)))
}

func rawOldDef(c *models.CreatureTemplate, level int) (int, int) {
	base := stats.BuildBaseStats(stats.Profile{
		SeedHP: 50, SeedMP: 20, SeedHit: 100, SeedSpeed: 100,
		GrowthScale: max(1.0, c.GrowBase),
		Strength:    c.AttStrength, AptStrength: c.AptStrength,
		Agility: c.AttAgility, AptAgility: c.AptAgility,
		Stamina: c.AttStamina, AptStamina: c.AptStamina,
		Intelligence: c.AttIntelligence, AptIntelligence: c.AptIntelligence,
		Energy: c.AttEnergy, AptEnergy: c.AptEnergy,
	})
	return stats.ScaleCreatureCombatStat(base.Defense, level), stats.ScaleCreatureCombatStat(base.MagicDefense, level)
}

func TestFIX124_DefenseMonotonicAndNonNegative(t *testing.T) {
	for _, lv := range []int{1, 10, 30, 50, 70, 90, 110, 130, 150, 170} {
		if got := stats.ScaleCreatureDefense(0, lv); got != 0 || stats.ScaleCreatureDefense(-5, lv) != 0 {
			t.Fatalf("lv=%d non-positive defense must return 0", lv)
		}
		prev := -1
		for _, d := range []int{1, 50, 200, 1000, 3500, 10000, 30000, 70000, 200000} {
			cur := stats.ScaleCreatureDefense(d, lv)
			if cur < prev || cur < 1 {
				t.Fatalf("lv=%d monotonicity violated: def=%d -> %d < %d", lv, d, cur, prev)
			}
			prev = cur
		}
	}
}

func TestFIX124_MediumTargetsWithin20PctAndNormalizeNoDoubleLower(t *testing.T) {
	for _, s := range fix124Specimens {
		hp, oldD, newD, oldM, newM, _ := specimenDefenses(s)
		mdP := buildFix124RefPlayer(s.level, false, fix124Tiers[1])
		mdM := buildFix124RefPlayer(s.level, true, fix124Tiers[1])
		wkP := buildFix124RefPlayer(s.level, false, fix124Tiers[0])
		pOld, pNew := hitsToKill(hp, oldFormulaDmg(mdP.Attack, oldD, s.level)), hitsToKill(hp, newFormulaDmg(mdP.Attack, newD))
		pPct := (float64(pNew) - float64(pOld)) / float64(max(1, pOld)) * 100.0
		if math.Abs(pPct) > 20.0 && pOld > 1 {
			t.Errorf("%s %s lv%d Phys: %d->%d (%.1f%%), exceeds +-20%%", s.group, s.name, s.level, pOld, pNew, pPct)
		}
		mOldDmg := oldFormulaDmg(mdM.MagicAttack, oldM, s.level)
		mFloor := float64(mdM.MagicAttack) * domaincombat.MinBaseDamageRatio
		if mOldDmg < mFloor {
			if got := newFormulaDmg(mdM.MagicAttack, newM); math.Abs(got-mFloor) > 1e-6 {
				t.Errorf("%s %s lv%d Mag K7 floor: got %.1f, want %.1f", s.group, s.name, s.level, got, mFloor)
			}
		} else {
			mOld, mNew := hitsToKill(hp, mOldDmg), hitsToKill(hp, newFormulaDmg(mdM.MagicAttack, newM))
			mPct := (float64(mNew) - float64(mOld)) / float64(max(1, mOld)) * 100.0
			if math.Abs(mPct) > 20.0 && mOld > 1 {
				t.Errorf("%s %s lv%d Mag: %d->%d (%.1f%%), exceeds +-20%%", s.group, s.name, s.level, mOld, mNew, mPct)
			}
		}
		if s.group == "Quái bản đồ" && newFormulaDmg(wkP.Attack, newD) <= 1 {
			t.Errorf("weak player lv%d deals 1 dmg to map mob %s", s.level, s.name)
		}
	}
	bula := models.CreatureTemplate{ID: 2286, Name: "Bula", AttStamina: 2000, AptStamina: 6250, GrowBase: 1.0, Life: 500000}
	st := CalculateCreatureStats(&bula, 170)
	st.BossFlag = 1
	if norm := NormalizeEncounterTemplateForPlayer(st, 150); norm.Defense != st.Defense || norm.MagicDefense != st.MagicDefense {
		t.Fatalf("boss NormalizeEncounterTemplateForPlayer altered defense")
	}
}

func TestFIX124_GenerateReportTables(t *testing.T) {
	t.Log("=== TABLE 1: MONSTER DEFENSE (F1+K7) & HITS (Phys W/M/S | Mag W/M) ===")
	for _, s := range fix124Specimens {
		hp, oD, nD, oM, nM, _ := specimenDefenses(s)
		wp, mp, sp := buildFix124RefPlayer(s.level, false, fix124Tiers[0]), buildFix124RefPlayer(s.level, false, fix124Tiers[1]), buildFix124RefPlayer(s.level, false, fix124Tiers[2])
		wm, mm := buildFix124RefPlayer(s.level, true, fix124Tiers[0]), buildFix124RefPlayer(s.level, true, fix124Tiers[1])
		wO, wN := hitsToKill(hp, oldFormulaDmg(wp.Attack, oD, s.level)), hitsToKill(hp, newFormulaDmg(wp.Attack, nD))
		mO, mN := hitsToKill(hp, oldFormulaDmg(mp.Attack, oD, s.level)), hitsToKill(hp, newFormulaDmg(mp.Attack, nD))
		sO, sN := hitsToKill(hp, oldFormulaDmg(sp.Attack, oD, s.level)), hitsToKill(hp, newFormulaDmg(sp.Attack, nD))
		wmO, wmN := hitsToKill(hp, oldFormulaDmg(wm.MagicAttack, oM, s.level)), hitsToKill(hp, newFormulaDmg(wm.MagicAttack, nM))
		mmO, mmN := hitsToKill(hp, oldFormulaDmg(mm.MagicAttack, oM, s.level)), hitsToKill(hp, newFormulaDmg(mm.MagicAttack, nM))
		t.Logf("%-12s | %-28s | Lv%3d | HP=%8d | Def %5d->%5d | MDef %6d->%5d | P W %d->%d M %d->%d (%.1f%%) S %d->%d | M W %d->%d M %d->%d (%.1f%%)",
			s.group, s.name, s.level, hp, oD, nD, oM, nM, wO, wN, mO, mN, (float64(mN)-float64(mO))/float64(max(1, mO))*100, sO, sN,
			wmO, wmN, mmO, mmN, (float64(mmN)-float64(mmO))/float64(max(1, mmO))*100)
	}
	t.Log("=== PET VS MONSTER (Lv50 / Lv100 / Lv150) ===")
	for _, idx := range []int{1, 8, 19, 21, 6, 15} {
		s := fix124Specimens[idx]
		hp, oD, nD, _, _, _ := specimenDefenses(s)
		pet := buildFix124RefPet(s.level)
		pAtk := pet.GetCombatStats()["attack"]
		oDmg, nDmg := oldFormulaDmg(pAtk, oD, s.level), newFormulaDmg(pAtk, nD)
		t.Logf("Pet Lv%3d Atk=%4d vs %-28s | Def %5d->%5d | Dmg %.0f->%.0f | Hits %d->%d",
			s.level, pAtk, s.name, oD, nD, oDmg, nDmg, hitsToKill(hp, oDmg), hitsToKill(hp, nDmg))
	}
	t.Log("=== TABLE 2: MONSTER ATTACKING MEDIUM PHYS PLAYER (K7+K9, ATK UNCHANGED) ===")
	for _, s := range fix124Specimens {
		_, _, _, _, _, st := specimenDefenses(s)
		atk := max(1, st.Attack*s.scalePct/100)
		if len(s.defPcts) > 1 {
			atk = max(1, st.Attack*(500+s.level)/100)
		}
		mp := buildFix124RefPlayer(s.level, false, fix124Tiers[1])
		oldD, newD := oldFormulaDmg(atk, mp.Defense, s.level), newFormulaDmg(atk, mp.Defense)
		t.Logf("%-12s | %-28s | Lv%3d | MonAtk=%6d | PlDef=%5d | Dmg %7.0f->%7.0f", s.group, s.name, s.level, atk, mp.Defense, oldD, newD)
	}
	t.Log("=== TABLE 3: PVP LV100 & LV150 (K7: 0% vs 98% REDUCE HURT, 0% vs 40% XPN) ===")
	for _, lv := range []int{100, 150} {
		for _, isMagic := range []bool{false, true} {
			a, d := buildFix124RefPlayer(lv, isMagic, fix124Tiers[1]), buildFix124RefPlayer(lv, isMagic, fix124Tiers[1])
			atkVal, defVal, kind := a.Attack, d.Defense, "Phys"
			if isMagic {
				atkVal, defVal, kind = a.MagicAttack, d.MagicDefense, "Mag"
			}
			for _, cut := range []int{0, 98} {
				oldCut := float64(min(cut, 75)) / 100.0
				for _, pen := range []float64{0, 40} {
					oldEffDef := float64(defVal) * (1.0 - pen/100.0)
					sc := max(300.0+float64(lv)*5.0, float64(atkVal)*0.75)
					oldDmg := max(1.0, float64(atkVal)*(sc/(sc+oldEffDef))*(1.0-oldCut))
					p := pen / 100.0
					newNorm := domaincombat.ComputeCoreDamage(domaincombat.CoreDamageInput{Attack: float64(atkVal), Defense: float64(defVal), SkillMultiplier: 1, ReduceHurtPct: float64(cut)})
					newPen := domaincombat.ComputeCoreDamage(domaincombat.CoreDamageInput{Attack: float64(atkVal), Defense: float64(defVal), SkillMultiplier: 1, ReduceHurtPct: float64(cut), IsPenetrate: true})
					newAvg := max(1.0, (1.0-p)*newNorm+p*newPen)
					t.Logf("PvP Lv%3d %-4s | Cut=%2d%% XPN=%2.0f%% | Atk=%5d Def=%5d HP=%5d | Dmg %7.0f->%7.0f | Hits %4d->%4d",
						lv, kind, cut, pen, atkVal, defVal, d.MaxHP, oldDmg, newAvg, hitsToKill(d.MaxHP, oldDmg), hitsToKill(d.MaxHP, newAvg))
				}
			}
		}
	}
}
