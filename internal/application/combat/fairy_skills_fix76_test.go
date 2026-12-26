// FIX_76: the 48 active fairy skills of the client tables, by level, and a hero that starts a battle with the bonus and
// the battle order of the guarding fairy.
package combat

import (
	"context"
	"testing"

	appfairy "mcgame-server/internal/application/fairy"
	appitem "mcgame-server/internal/application/item"
	appstatfeature "mcgame-server/internal/application/statfeature"
	domainchar "mcgame-server/internal/domain/character"
	domaincombat "mcgame-server/internal/domain/combat"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

func TestFIX76_EveryActiveSkillDoesWhatItsTextSays(t *testing.T) {
	data := memrepo.GameData(t, memrepo.FairyTables(t))
	owner := domaincombat.NewParticipant("1", "Hero", domaincombat.SidePlayer, false)
	owner.Attack, owner.MagicAttack = 200, 100
	prop := func(id int, times float64) func(*domaincombat.BuffSpec) (float64, bool) {
		return func(s *domaincombat.BuffSpec) (float64, bool) {
			return s.Props[0].Value / times, len(s.Props) == 1 && s.Props[0].ID == id && !s.Harmful
		}
	}
	type family struct {
		first  int
		values [3]float64
		read   func(*domaincombat.BuffSpec) (float64, bool)
	}
	chance := map[int][3]float64{6248: {60, 70, 80}, 6251: {70, 80, 90}, 6254: {10, 20, 30}, 6272: {3, 5, 7}, 6275: {100, 100, 100}}
	families := []family{
		{6227, [3]float64{0.1, 0.2, 0.3}, func(s *domaincombat.BuffSpec) (float64, bool) { return s.TickAttackMult, s.TickMagicMult == 0 }},
		{6230, [3]float64{5, 8, 13}, prop(5, 1)}, {6236, [3]float64{5, 8, 13}, prop(4, 1)},
		{6239, [3]float64{10, 20, 35}, prop(7, 1)}, {6242, [3]float64{10, 20, 35}, prop(6, 1)},
		{6245, [3]float64{5, 7, 12}, prop(58, 1)},
		{6248, [3]float64{-10, -15, -20}, func(s *domaincombat.BuffSpec) (float64, bool) {
			p := s.OnHit.Buff.Props
			return p[0].Value, len(p) == 2 && p[0].ID == 6 && p[1].ID == 7 && s.OnHit.Buff.Harmful
		}},
		{6251, [3]float64{10, 15, 20}, func(s *domaincombat.BuffSpec) (float64, bool) {
			return s.OnHit.DamageTick, s.OnHit.Buff.Status == domaincombat.StatusPoison && s.OnHit.Buff.TickMaxHPPct == 0
		}},
		{6254, [3]float64{-5, -8, -13}, func(s *domaincombat.BuffSpec) (float64, bool) {
			return s.OnHit.Buff.TickCurMPPct, s.OnHit.Buff.TickMaxMPPct == 0 && s.OnHit.Buff.Harmful
		}},
		{6257, [3]float64{5, 7, 12}, prop(32, 1)}, {6260, [3]float64{7, 10, 15}, prop(11, 1)},
		{6263, [3]float64{2, 3, 5}, func(s *domaincombat.BuffSpec) (float64, bool) { return s.AttackPerLostHP, s.LostHPStep == 20 }},
		{6266, [3]float64{5, 8, 13}, func(s *domaincombat.BuffSpec) (float64, bool) {
			return s.ReflectPhysical, s.ReflectMagic == s.ReflectPhysical
		}},
		{6269, [3]float64{5, 8, 13}, func(s *domaincombat.BuffSpec) (float64, bool) { return s.CutPct, true }},
		{6272, [3]float64{2783, 2784, 2785}, func(s *domaincombat.BuffSpec) (float64, bool) {
			return float64(s.OnHit.Buff.ID), s.OnHit.Buff.Status == domaincombat.StatusSilence
		}},
		{6275, [3]float64{10, 20, 30}, func(s *domaincombat.BuffSpec) (float64, bool) { return s.OnHit.LifestealPct, s.OnHit.Buff == nil }},
	}
	for _, f := range families {
		for level, want := range f.values {
			id := f.first + level
			skill := fairySkill(data, owner, id, 1)
			rounds := 2
			if f.first == 6260 {
				rounds = 3
			}
			if skill == nil || skill.Rounds != rounds || skill.Chance != 100 || !skill.Buff.HasIcon || skill.Buff.Harmful {
				t.Errorf("skill %d: %+v", id, skill)
				continue
			}
			if got, ok := f.read(skill.Buff); got != want || !ok {
				t.Errorf("skill %d: %v %v, want %v: %+v", id, got, ok, want, skill.Buff)
			}
			if c, ok := chance[f.first]; ok != (skill.Buff.OnHit != nil) || (ok && skill.Buff.OnHit.Chance != c[level]) {
				t.Errorf("skill %d: on hit %+v", id, skill.Buff.OnHit)
			}
		}
	}
	if healer := fairySkill(data, owner, 6245, classHealer); healer.Buff.Props[0].Value != 6.5 {
		t.Errorf("Danh Y resist %v", healer.Buff.Props)
	}
	for _, id := range []int{0, 5917, 6233, 1001} {
		if fairySkill(data, owner, id, 1) != nil {
			t.Errorf("%d is not an active fairy skill", id)
		}
	}
}

func TestFIX76_HeroEntersBattleWithTheGuardingFairy(t *testing.T) {
	ctx := context.Background()
	data := memrepo.GameData(t, memrepo.FairyTables(t))
	features := memrepo.NewFeatures()
	stats := appstatfeature.NewService(features, zap.NewNop())
	stats.SetGameDataManager(data)
	items := memrepo.NewItems()
	itemSvc := appitem.NewService(items, zap.NewNop())
	itemSvc.SetGameDataManager(data)
	itemSvc.SetCharacterBonusProvider(stats)
	chars := memrepo.NewCharacters(&domainchar.Character{ID: 1, Name: "hero", Level: 80, Strength: 100, CurrentHP: 1000})
	fairies := appfairy.NewService(features, chars, itemSvc, data, zap.NewNop())
	fairies.SetSkillData(data)
	battles := NewService(newTestBattleRepo(), &testBattleLogRepo{}, nil, chars, nil, &testPetRepo{}, zap.NewNop())
	battles.SetEquipmentStatsProvider(itemSvc)
	battles.SetGameDataManager(data)
	battles.SetFairySkillProvider(fairies)
	enter := func(state int) *domaincombat.Participant {
		t.Helper()
		row := map[string]interface{}{"id": 1, "tid": 11, "state": state, "exp": 123500, "gexp": 500, "doh": 9000, "ste": 50.0, "steG": 9.0,
			"skillFlag":   map[string]interface{}{"s1": 6236, "s2": 5917},
			"skillConfig": map[string]interface{}{"select": 0, "0": map[string]interface{}{"c0": 6236, "c1": -1}}}
		if err := features.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{CharacterID: 1, FeatureKey: "fairy", State: map[string]interface{}{"fairy": map[string]interface{}{"1": row}}}); err != nil {
			t.Fatal(err)
		}
		hero, err := battles.buildPlayerParticipant(ctx, 1, 10)
		if err != nil {
			t.Fatal(err)
		}
		return hero
	}
	resting, guarding := enter(0), enter(1)
	if guarding.Attack <= resting.Attack || resting.FairySkills != nil {
		t.Fatalf("attack %d -> %d, resting skills %v", resting.Attack, guarding.Attack, resting.FairySkills)
	}
	if len(guarding.FairySkills) != 5 || guarding.FairySkills[0] == nil || guarding.FairySkills[0].SkillID != 6236 || guarding.FairySkills[1] != nil {
		t.Fatalf("%+v", guarding.FairySkills)
	}
}
