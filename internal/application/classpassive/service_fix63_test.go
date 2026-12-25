// FIX_63(A) tests backed by real DB rows exported in testdata/passives_db.json.
// Verifies all 112 passives, family deduplication, active overrides, Skill Gems, HP clamp, and idempotence.
package classpassive

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	appcombat "mcgame-server/internal/application/combat"
	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainpassive "mcgame-server/internal/domain/classpassive"
	domaincombat "mcgame-server/internal/domain/combat"
	domainpet "mcgame-server/internal/domain/pet"
	domainskill "mcgame-server/internal/domain/skill"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type dbFixture struct {
	Skills []json.RawMessage `json:"skills"`
	Buffs  []json.RawMessage `json:"buffs"`
}

func loadDBFixture(t *testing.T) *gamedata.Manager {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "passives_db.json"))
	if err != nil {
		t.Fatalf("read testdata/passives_db.json: %v", err)
	}
	var fix dbFixture
	if err := json.Unmarshal(raw, &fix); err != nil {
		t.Fatalf("unmarshal passives_db.json: %v", err)
	}
	gd := gamedata.NewManager(nil, zap.NewNop())
	if err := gd.GetCache().LoadTable(models.TableSkill, fix.Skills); err != nil {
		t.Fatalf("load TBL_SKILL: %v", err)
	}
	if err := gd.GetCache().LoadTable(models.TableBuff, fix.Buffs); err != nil {
		t.Fatalf("load TBL_BUFF: %v", err)
	}
	return gd
}

type fakeSkillSource struct {
	ids []int
}

func (f fakeSkillSource) GetAllSkills(context.Context, int64) ([]*domainskill.CharacterSkill, error) {
	out := make([]*domainskill.CharacterSkill, 0, len(f.ids))
	for _, id := range f.ids {
		out = append(out, &domainskill.CharacterSkill{CharacterID: 1, SkillID: id, Level: 1})
	}
	return out, nil
}

type fakeGemSource struct {
	ids []int
}

func (f fakeGemSource) ActiveGemSkillIDs(context.Context, int64) ([]int, error) {
	return append([]int(nil), f.ids...), nil
}

type singleBattleRepo struct {
	byID map[string]*domaincombat.Battle
}

func (r *singleBattleRepo) Store(b *domaincombat.Battle) error {
	if r.byID == nil {
		r.byID = map[string]*domaincombat.Battle{}
	}
	r.byID[b.ID] = b
	return nil
}
func (r *singleBattleRepo) GetByID(id string) (*domaincombat.Battle, error) {
	return r.byID[id], nil
}
func (r *singleBattleRepo) GetByParticipant(string) (*domaincombat.Battle, error) {
	return nil, nil
}
func (r *singleBattleRepo) Remove(id string) error {
	delete(r.byID, id)
	return nil
}
func (r *singleBattleRepo) GetAllActive() []*domaincombat.Battle {
	return nil
}

type emptyPetRepo struct{}

func (emptyPetRepo) Save(context.Context, *domainpet.Pet) error { return nil }
func (emptyPetRepo) FindByID(context.Context, int64) (*domainpet.Pet, error) {
	return nil, nil
}
func (emptyPetRepo) FindByCharacterID(context.Context, int64) ([]*domainpet.Pet, error) {
	return nil, nil
}
func (emptyPetRepo) FindFollowingPet(context.Context, int64) (*domainpet.Pet, error) {
	return nil, nil
}
func (emptyPetRepo) Delete(context.Context, int64) error                  { return nil }
func (emptyPetRepo) Count(context.Context, int64) (int, error)            { return 0, nil }
func (emptyPetRepo) UpdateFollowState(context.Context, int64, bool) error { return nil }
func (emptyPetRepo) ClearFollowing(context.Context, int64) error          { return nil }

type expectedBonus struct {
	Flat    map[string]int     `json:"flat"`
	Percent map[string]int     `json:"percent"`
	Float   map[string]float64 `json:"float"`
}

func loadExpected112(t *testing.T) map[int]expectedBonus {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "expected_112.json"))
	if err != nil {
		t.Fatalf("read testdata/expected_112.json: %v", err)
	}
	var rawMap map[string]expectedBonus
	if err := json.Unmarshal(raw, &rawMap); err != nil {
		t.Fatalf("unmarshal expected_112.json: %v", err)
	}
	out := make(map[int]expectedBonus, len(rawMap))
	for k, v := range rawMap {
		var id int
		if err := json.Unmarshal([]byte(k), &id); err != nil {
			t.Fatalf("invalid skill id key %q: %v", k, err)
		}
		out[id] = v
	}
	return out
}

func propKey(p int) string {
	switch p {
	case domainchar.PropMaxHP:
		return "max_hp"
	case domainchar.PropAttack:
		return "attack"
	case domainchar.PropMagicAttack:
		return "magic_attack"
	case domainchar.PropDefense:
		return "defense"
	case domainchar.PropMagicDef:
		return "magic_def"
	case domainchar.PropHit:
		return "hit"
	case domainchar.PropDodge:
		return "dodge"
	case domainchar.PropCombo:
		return "combo"
	case domainchar.PropCounter:
		return "counter"
	case domainchar.PropReduceHurt1:
		return "reduce_hurt1"
	case domainchar.PropReduceHurt2:
		return "reduce_hurt2"
	case domainchar.PropDebuffResist:
		return "debuff_resist"
	case domainchar.PropCriticalDamage:
		return "critical_damage"
	default:
		return "unknown"
	}
}

func TestFIX63A_All112DBRowsProduceExactBonuses(t *testing.T) {
	gd := loadDBFixture(t)
	expected := loadExpected112(t)
	if len(expected) != 112 {
		t.Fatalf("expected_112.json has %d entries, want 112", len(expected))
	}
	ctx := context.Background()

	ids := domainpassive.AllSkillIDs()
	if len(ids) != 112 {
		t.Fatalf("domainpassive.AllSkillIDs() has %d entries, want 112", len(ids))
	}
	for _, id := range ids {
		if gd.GetSkill(id) == nil {
			t.Fatalf("DB fixture missing skill %d", id)
		}
		want, ok := expected[id]
		if !ok {
			t.Fatalf("expected_112.json missing skill %d", id)
		}
		svc := NewService(fakeSkillSource{ids: []int{id}}, nil, gd, zap.NewNop())
		b := svc.AggregateCharacterStatBonuses(ctx, 1)

		if len(b.FinalAdds) != 0 {
			t.Fatalf("skill %d FinalAdds = %+v, want empty", id, b.FinalAdds)
		}
		if len(b.Flat) != len(want.Flat) {
			t.Fatalf("skill %d Flat = %+v, want %+v", id, b.Flat, want.Flat)
		}
		for p, gotVal := range b.Flat {
			k := propKey(p)
			if wantVal, exists := want.Flat[k]; !exists || gotVal != wantVal {
				t.Fatalf("skill %d Flat[%s] = %d, want %d (full got=%+v want=%+v)", id, k, gotVal, wantVal, b.Flat, want.Flat)
			}
		}
		if len(b.Percent) != len(want.Percent) {
			t.Fatalf("skill %d Percent = %+v, want %+v", id, b.Percent, want.Percent)
		}
		for p, gotVal := range b.Percent {
			k := propKey(p)
			if wantVal, exists := want.Percent[k]; !exists || gotVal != wantVal {
				t.Fatalf("skill %d Percent[%s] = %d, want %d (full got=%+v want=%+v)", id, k, gotVal, wantVal, b.Percent, want.Percent)
			}
		}
		if len(b.Float) != len(want.Float) {
			t.Fatalf("skill %d Float = %+v, want %+v", id, b.Float, want.Float)
		}
		for p, gotVal := range b.Float {
			k := propKey(p)
			if wantVal, exists := want.Float[k]; !exists || gotVal != wantVal {
				t.Fatalf("skill %d Float[%s] = %v, want %v (full got=%+v want=%+v)", id, k, gotVal, wantVal, b.Float, want.Float)
			}
		}
	}
}

func TestFIX63A_FamilyDedupActiveOverrideAndExclusions(t *testing.T) {
	gd := loadDBFixture(t)
	ctx := context.Background()

	b := NewService(fakeSkillSource{ids: []int{2225, 2229}}, nil, gd, zap.NewNop()).AggregateCharacterStatBonuses(ctx, 1)
	if b.Percent[domainchar.PropAttack] != 11 || b.Flat[domainchar.PropHit] != 5 {
		t.Fatalf("2225+2229 must keep lv5 only, got %+v", b)
	}

	b = NewService(fakeSkillSource{ids: []int{3422, 3430}}, nil, gd, zap.NewNop()).AggregateCharacterStatBonuses(ctx, 1)
	if len(b.Percent) != 0 || len(b.Flat) != 0 || len(b.Float) != 0 {
		t.Fatalf("3422+3430 active override must yield 0, got %+v", b)
	}

	b = NewService(fakeSkillSource{ids: []int{3423, 3432}}, nil, gd, zap.NewNop()).AggregateCharacterStatBonuses(ctx, 1)
	if len(b.Percent) != 0 || len(b.Flat) != 0 || len(b.Float) != 0 {
		t.Fatalf("3423+3432 active override must yield 0, got %+v", b)
	}

	b = NewService(fakeSkillSource{ids: []int{2225, 4817}}, nil, gd, zap.NewNop()).AggregateCharacterStatBonuses(ctx, 1)
	if b.Percent[domainchar.PropAttack] != 5 || b.Flat[domainchar.PropHit] != 1 {
		t.Fatalf("2225+4817 must count 2225 once only, got %+v", b)
	}

	for _, id := range []int{3102, 3112, 3948} {
		b = NewService(fakeSkillSource{ids: []int{id}}, nil, gd, zap.NewNop()).AggregateCharacterStatBonuses(ctx, 1)
		if len(b.Flat) != 0 || len(b.Percent) != 0 || len(b.Float) != 0 {
			t.Fatalf("excluded skill %d must return 0, got %+v", id, b)
		}
	}

	bActive := NewService(fakeSkillSource{}, fakeGemSource{ids: []int{1725}}, gd, zap.NewNop()).AggregateCharacterStatBonuses(ctx, 1)
	if bActive.Percent[domainchar.PropMaxHP] != 29 || bActive.Float[domainchar.PropReduceHurt1] != 10 || bActive.Float[domainchar.PropReduceHurt2] != 10 {
		t.Fatalf("active gem 1725 bonuses = %+v, want HP%%=29 RH1=10 RH2=10", bActive)
	}
	bInactive := NewService(fakeSkillSource{}, fakeGemSource{ids: nil}, gd, zap.NewNop()).AggregateCharacterStatBonuses(ctx, 1)
	if len(bInactive.Percent) != 0 || len(bInactive.Float) != 0 {
		t.Fatalf("inactive gem must return 0, got %+v", bInactive)
	}
}

func TestFIX63A_CuongThePanelBattleHPClampAndIdempotence(t *testing.T) {
	gd := loadDBFixture(t)
	ctx := context.Background()

	char := &domainchar.Character{ID: 1, Name: "Hero", ClassID: 1, Level: 50, Strength: 50, Stamina: 50, Intelligence: 50}
	char.RecalculateStats()
	baseMaxHP := char.MaxHP
	char.CurrentHP = baseMaxHP

	charRepo := memrepo.NewCharacters(char)
	itemSvc := appitem.NewService(memrepo.NewItems(), zap.NewNop())
	itemSvc.SetGameDataManager(gd)
	itemSvc.AddCharacterBonusProvider(NewService(fakeSkillSource{ids: []int{1725, 2287}}, nil, gd, zap.NewNop()))

	bonuses1 := itemSvc.AggregateEquipmentStats(ctx, 1)
	props := domainchar.BuildViewPropertiesWithEquipment(char, bonuses1)
	wantHP := baseMaxHP + baseMaxHP*29/100
	if props["finalHp"] != wantHP || props["finalReduceHurt1"] != 10 || props["finalReduceHurt2"] != 10 || props["finalCombo"] != 29 {
		t.Fatalf("panel props = hp:%v rh1:%v rh2:%v combo:%v, want %d/10/10/29",
			props["finalHp"], props["finalReduceHurt1"], props["finalReduceHurt2"], props["finalCombo"], wantHP)
	}

	combatSvc := appcombat.NewService(&singleBattleRepo{}, nil, nil, charRepo, nil, emptyPetRepo{}, zap.NewNop())
	combatSvc.SetGameDataManager(gd)
	combatSvc.SetEquipmentStatsProvider(itemSvc)

	b1, err := combatSvc.StartPVEBattleWithTemplate(ctx, 1, 1, 0, appcombat.NPCTemplateData{ID: 99, Name: "Slime", Level: 10, Life: 1000}, true)
	if err != nil {
		t.Fatalf("battle 1 failed: %v", err)
	}
	p1 := b1.GetParticipant("1")
	b2, err := combatSvc.StartPVEBattleWithTemplate(ctx, 1, 1, 0, appcombat.NPCTemplateData{ID: 99, Name: "Slime", Level: 10, Life: 1000}, true)
	if err != nil {
		t.Fatalf("battle 2 failed: %v", err)
	}
	p2 := b2.GetParticipant("1")
	if p1.MaxHP != wantHP || p1.ReduceHurt1 != 10 || p1.ReduceHurt2 != 10 || p1.Combo != 29 {
		t.Fatalf("battle 1 participant = hp:%d rh:%d/%d combo:%d", p1.MaxHP, p1.ReduceHurt1, p1.ReduceHurt2, p1.Combo)
	}
	if p2.MaxHP != p1.MaxHP || p2.ReduceHurt1 != p1.ReduceHurt1 || p2.ReduceHurt2 != p1.ReduceHurt2 || p2.Combo != p1.Combo {
		t.Fatalf("repeated battle entry double-stacked: p1=%+v p2=%+v", p1, p2)
	}

	mage := &domainchar.Character{ID: 2, Name: "Mage", ClassID: 4, Level: 50, Stamina: 50, Intelligence: 50}
	mage.RecalculateStats()
	mage.CurrentHP = mage.MaxHP
	mageRepo := memrepo.NewCharacters(mage)
	mageItemSvc := appitem.NewService(memrepo.NewItems(), zap.NewNop())
	mageItemSvc.SetGameDataManager(gd)
	mageItemSvc.AddCharacterBonusProvider(NewService(fakeSkillSource{ids: []int{3423}}, nil, gd, zap.NewNop()))
	mageBonuses := mageItemSvc.AggregateEquipmentStats(ctx, 2)
	mageProps := domainchar.BuildViewPropertiesWithEquipment(mage, mageBonuses)
	if mageProps["currentHp"].(int) > mageProps["hpMax"].(int) {
		t.Fatalf("panel CurrentHP %v > hpMax %v", mageProps["currentHp"], mageProps["hpMax"])
	}
	mageCombat := appcombat.NewService(&singleBattleRepo{}, nil, nil, mageRepo, nil, emptyPetRepo{}, zap.NewNop())
	mageCombat.SetGameDataManager(gd)
	mageCombat.SetEquipmentStatsProvider(mageItemSvc)
	mb, err := mageCombat.StartPVEBattleWithTemplate(ctx, 2, 1, 0, appcombat.NPCTemplateData{ID: 99, Name: "Slime", Level: 10, Life: 1000}, true)
	if err != nil {
		t.Fatalf("mage battle failed: %v", err)
	}
	mp := mb.GetParticipant("2")
	if mp.CurrentHP > mp.MaxHP {
		t.Fatalf("battle CurrentHP %d > MaxHP %d", mp.CurrentHP, mp.MaxHP)
	}
}
