// FIX_42 regressions: refined stone skills need two stones, passives add their buff, attribute skills empower owned skills.
package statfeature

import (
	"context"
	"encoding/json"
	"testing"

	domainpet "mcgame-server/internal/domain/pet"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"

	"go.uber.org/zap"
)

func fix42StoneBonuses(t *testing.T, inlay map[string]interface{}) (domainpet.EquipmentStatBonuses, *domainpet.Pet) {
	t.Helper()
	mgr := gamedata.NewManager(nil, zap.NewNop())
	load := func(table string, rows ...string) {
		raws := make([]json.RawMessage, 0, len(rows))
		for _, r := range rows {
			raws = append(raws, json.RawMessage(r))
		}
		if err := mgr.GetCache().LoadTable(table, raws); err != nil {
			t.Fatalf("load %s: %v", table, err)
		}
	}
	load("TBL_PET_STONE", `{"id":18,"level":6,"prop_type":4,"prop_num":2500}`)
	load("TBL_SKILL",
		`{"id":60901,"kind":2,"type":11,"buff_id":80001,"ex_stone_sid":-1}`,
		`{"id":60934,"kind":2,"type":11,"buff_id":80034,"ex_stone_sid":-1}`,
		`{"id":3303,"kind":1,"type":1,"ex_stone_sid":60710}`,
		`{"id":4057,"kind":1,"type":1,"ex_stone_sid":60701}`,
		`{"id":60710,"kind":1,"type":1,"ex_stone_sid":-1}`,
		`{"id":60701,"kind":1,"type":1,"ex_stone_sid":-1}`)
	load("TBL_BUFF",
		`{"id":80001,"prop1":1,"prop_num1":20000,"percent_flag":0}`,
		`{"id":80034,"prop1":4,"prop_num1":6,"percent_flag":1}`)
	svc := NewService(&testRepository{characterState: []*domainfeature.CharacterFeatureState{
		{CharacterID: 7, FeatureKey: domainfeature.FeaturePetStoneInlay, State: inlay},
	}}, zap.NewNop())
	svc.SetGameDataManager(mgr)
	p := &domainpet.Pet{ID: 50, CharacterID: 7, Property: map[string]interface{}{"equ1": int64(9001), "equ2": int64(9002), "skill1": 3303}}
	return svc.AggregateCharacterPetBonuses(context.Background(), 7, p), p
}

func fix42Refined(skillID int) map[string]interface{} {
	return map[string]interface{}{"1": map[string]interface{}{"g": 18, "s": skillID}}
}

func TestFIX42_StonePassiveNeedsTwo(t *testing.T) {
	one, _ := fix42StoneBonuses(t, map[string]interface{}{"9001": fix42Refined(60901)})
	if one.Flat[1] != 0 || one.Flat[4] != 2500 {
		t.Fatalf("one stone: hp=%d attack=%d, want 0/2500", one.Flat[1], one.Flat[4])
	}
	two, _ := fix42StoneBonuses(t, map[string]interface{}{"9001": fix42Refined(60901), "9002": fix42Refined(60901)})
	if two.Flat[1] != 20000 || two.Flat[4] != 5000 {
		t.Fatalf("two stones: hp=%d attack=%d, want 20000/5000", two.Flat[1], two.Flat[4])
	}
	pct, _ := fix42StoneBonuses(t, map[string]interface{}{"9001": fix42Refined(60934), "9002": fix42Refined(60934)})
	if pct.PercentFloat[4] != 6 {
		t.Fatalf("percent passive = %v, want 6", pct.PercentFloat[4])
	}
	off, _ := fix42StoneBonuses(t, map[string]interface{}{"9001": fix42Refined(60901), "9999": fix42Refined(60901)})
	if off.Flat[1] != 0 {
		t.Fatalf("equipment the pet does not wear must not count, hp=%d", off.Flat[1])
	}
}

func TestFIX42_AttributeSkillEmpowersOwnedSkill(t *testing.T) {
	_, p := fix42StoneBonuses(t, map[string]interface{}{"9001": fix42Refined(3303), "9002": fix42Refined(3303)})
	if p.StoneSkill(3303) != 60710 {
		t.Fatalf("empowered skill = %d, want 60710", p.StoneSkill(3303))
	}
	_, p = fix42StoneBonuses(t, map[string]interface{}{"9001": fix42Refined(4057), "9002": fix42Refined(4057)})
	if p.StoneSkill(4057) != 0 {
		t.Fatal("a skill the pet has not learned must not be empowered")
	}
}
