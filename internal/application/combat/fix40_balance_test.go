// FIX_40 combat balance and damage formula regression tests.
// Covers creature stat categories, Bai Son Dao Hai skill adapter, and damage output.
package combat

import (
	"math"
	"testing"

	domaincombat "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/gamedata/models"
)

func TestFix40_CalculateCreatureStats_AllCategoriesBalanced(t *testing.T) {
	type specimen struct {
		name     string
		level    int
		creature models.CreatureTemplate
	}

	specimens := []specimen{
		{
			name:  "Lv10",
			level: 10,
			creature: models.CreatureTemplate{
				ID: 4010, Name: "Lv10 Mob", AttStamina: 2, AptStamina: 1750, GrowBase: 0.8, Life: 3500,
			},
		},
		{
			name:  "Lv50",
			level: 50,
			creature: models.CreatureTemplate{
				ID: 4050, Name: "Lv50 Mob", AttStamina: 9, AptStamina: 2130, GrowBase: 0.8, Life: 3500,
			},
		},
		{
			name:  "Lv100",
			level: 100,
			creature: models.CreatureTemplate{
				ID: 4100, Name: "Lv100 Mob", AttStamina: 28, AptStamina: 3000, GrowBase: 0.8, Life: 3500,
			},
		},
		{
			name:  "Lv150",
			level: 150,
			creature: models.CreatureTemplate{
				ID: 4150, Name: "Lv150 Mob", AttStamina: 30, AptStamina: 3000, GrowBase: 0.8, Life: 3500,
			},
		},
		{
			name:  "Solomon",
			level: 140,
			creature: models.CreatureTemplate{
				ID: 4140, Name: "Solomon", AttStamina: 800, AptStamina: 5000, GrowBase: 1.0, Life: 3500,
			},
		},
		{
			name:  "Mehdi",
			level: 150,
			creature: models.CreatureTemplate{
				ID: 4151, Name: "Mehdi", AttStamina: 800, AptStamina: 5000, GrowBase: 1.0, Life: 3500,
			},
		},
		{
			name:  "Rada",
			level: 160,
			creature: models.CreatureTemplate{
				ID: 4160, Name: "Rada", AttStamina: 800, AptStamina: 5000, GrowBase: 1.0, Life: 20000,
			},
		},
		{
			name:  "Bula",
			level: 170,
			creature: models.CreatureTemplate{
				ID:              4170,
				Name:            "Bula",
				AttStamina:      2000,
				AptStamina:      6250,
				AttStrength:     2000,
				AptStrength:     6250,
				AttAgility:      1200,
				AptAgility:      5000,
				AttIntelligence: 1600,
				AptIntelligence: 8750,
				AttEnergy:       3500,
				AptEnergy:       6250,
				GrowBase:        1.0,
				Life:            500000,
				ResiDefy:        10000,
			},
		},
		{
			name:  "DungeonBoss",
			level: 150,
			creature: models.CreatureTemplate{
				ID: 4152, Name: "Dungeon Boss", AttStamina: 1000, AptStamina: 10000, GrowBase: 1.0, Life: 10000,
			},
		},
		{
			name:  "QuestBoss",
			level: 70,
			creature: models.CreatureTemplate{
				ID: 4070, Name: "Quest Boss", AttStamina: 400, AptStamina: 5000, GrowBase: 1.0, Life: 3500,
			},
		},
	}

	results := make(map[string]NPCTemplateData, len(specimens))
	for _, s := range specimens {
		c := s.creature
		results[s.name] = CalculateCreatureStats(&c, s.level)
	}

	bula := results["Bula"]
	if bula.Life < 30_000_000 || bula.Life > 80_000_000 {
		t.Fatalf("Bula HP out of balanced range: got %d, want between 30_000_000 and 80_000_000", bula.Life)
	}
	if bula.MaxMP >= 5_000_000 {
		t.Fatalf("Bula MP too high: got %d, want < 5_000_000", bula.MaxMP)
	}
	if bula.Defense >= 120_000 {
		t.Fatalf("Bula Defense too high: got %d, want < 120_000", bula.Defense)
	}
	if bula.ResiDefy != 30 {
		t.Fatalf("Bula ResiDefy = %d, want 30", bula.ResiDefy)
	}

	order := []string{"Lv10", "Lv50", "Lv100", "Lv150", "Solomon", "Mehdi", "Rada", "Bula"}
	for i := 1; i < len(order); i++ {
		prev := results[order[i-1]]
		cur := results[order[i]]
		if prev.Life >= cur.Life {
			t.Fatalf("HP ordering violated: %s=%d must be < %s=%d", order[i-1], prev.Life, order[i], cur.Life)
		}
	}

	for _, name := range []string{"DungeonBoss", "QuestBoss"} {
		if results[name].Life <= 0 {
			t.Fatalf("%s HP must be positive, got %d", name, results[name].Life)
		}
	}
}

func TestFix40_BaiSonDaoHai_SkillAdapterAndDamage(t *testing.T) {
	cases := []struct {
		name      string
		tpl       models.SkillTemplate
		wantMult  float64
		wantCount int
	}{
		{
			name: "Lv1",
			tpl: models.SkillTemplate{
				ID:          220101,
				Name:        "Bài Sơn Đảo Hải Lv1",
				Type:        1,
				TargetType:  1,
				AttackNum:   2,
				Description: "Mỗi lần công kích gây 65% sát thương vật lý.",
				ExpSkill:    0,
				DexSkill:    -1,
			},
			wantMult:  0.65,
			wantCount: 2,
		},
		{
			name: "Lv10",
			tpl: models.SkillTemplate{
				ID:          220110,
				Name:        "Bài Sơn Đảo Hải Lv10",
				Type:        1,
				TargetType:  1,
				AttackNum:   3,
				Description: "Mỗi lần gây ra 101% sát thương vật lý",
				ExpSkill:    2480000000,
				DexSkill:    -1,
			},
			wantMult:  1.01,
			wantCount: 3,
		},
	}

	for _, tc := range cases {
		info := buildSkillInfoFromGamedata(&tc.tpl)
		if info == nil || info.Template == nil {
			t.Fatalf("%s: buildSkillInfoFromGamedata returned nil template", tc.name)
		}
		if info.Template.BaseDamage != 0 {
			t.Fatalf("%s: BaseDamage = %d, want 0", tc.name, info.Template.BaseDamage)
		}
		if math.Abs(info.Template.Multiplier-tc.wantMult) > 1e-9 {
			t.Fatalf("%s: Multiplier = %v, want %v", tc.name, info.Template.Multiplier, tc.wantMult)
		}
		if info.Template.AttackCount != tc.wantCount {
			t.Fatalf("%s: AttackCount = %d, want %d", tc.name, info.Template.AttackCount, tc.wantCount)
		}
	}

	baiSonLv10 := models.SkillTemplate{
		ID:          220110,
		Name:        "Bài Sơn Đảo Hải Lv10",
		Type:        1,
		TargetType:  1,
		AttackNum:   3,
		Description: "Mỗi lần gây ra 101% sát thương vật lý",
		ExpSkill:    2480000000,
		DexSkill:    -1,
	}
	info := buildSkillInfoFromGamedata(&baiSonLv10)

	attacker := &domaincombat.Participant{
		ID:            "fix40-attacker",
		Name:          "Lv158 Attacker",
		Level:         158,
		Attack:        198352,
		PraDefPct:     69.38,
		EnhPhyHurtPct: 31.02,
		CriticalPct:   0,
		Critical:      0,
		Hit:           500,
		IsAlive:       true,
	}

	lv150MobTemplate := models.CreatureTemplate{
		ID: 4150, Name: "Lv150 Mob", AttStamina: 30, AptStamina: 3000, GrowBase: 0.8, Life: 3500,
	}
	mehdiTemplate := models.CreatureTemplate{
		ID: 4151, Name: "Mehdi", AttStamina: 800, AptStamina: 5000, GrowBase: 1.0, Life: 3500,
	}
	bulaTemplate := models.CreatureTemplate{
		ID:              4170,
		Name:            "Bula",
		AttStamina:      2000,
		AptStamina:      6250,
		AttStrength:     2000,
		AptStrength:     6250,
		AttAgility:      1200,
		AptAgility:      5000,
		AttIntelligence: 1600,
		AptIntelligence: 8750,
		AttEnergy:       3500,
		AptEnergy:       6250,
		GrowBase:        1.0,
		Life:            500000,
		ResiDefy:        10000,
	}

	lv150Mob := fix40ParticipantFromTemplate(&lv150MobTemplate, 150)
	mehdi := fix40ParticipantFromTemplate(&mehdiTemplate, 150)
	bula := fix40ParticipantFromTemplate(&bulaTemplate, 170)

	averageDamage := func(defender *domaincombat.Participant) float64 {
		total := 0.0
		samples := 0
		for i := 0; i < 20; i++ {
			result := domaincombat.CalculateDamage(attacker, defender, info.Template)
			if result.IsMiss || result.IsCritical {
				continue
			}
			total += float64(result.Damage)
			samples++
		}
		if samples == 0 {
			t.Fatalf("no non-critical hits recorded against %s", defender.Name)
		}
		return total / float64(samples)
	}

	mobAverage := averageDamage(lv150Mob)
	mehdiAverage := averageDamage(mehdi)
	bulaAverage := averageDamage(bula)

	if mobAverage <= 200_000 {
		t.Fatalf("average Bai Son Dao Hai Lv10 damage against Lv150 mob = %.0f, want > 200000", mobAverage)
	}
	if mehdiAverage <= 150_000 {
		t.Fatalf("average Bai Son Dao Hai Lv10 damage against Mehdi = %.0f, want > 150000", mehdiAverage)
	}
	if bulaAverage <= 150_000 {
		t.Fatalf("average Bai Son Dao Hai Lv10 damage against Bula = %.0f, want > 150000", bulaAverage)
	}
}

func fix40ParticipantFromTemplate(tpl *models.CreatureTemplate, level int) *domaincombat.Participant {
	stats := CalculateCreatureStats(tpl, level)
	p := &domaincombat.Participant{
		Name:    tpl.Name,
		Level:   level,
		IsAlive: true,
	}
	applyTemplateStats(p, stats)
	return p
}