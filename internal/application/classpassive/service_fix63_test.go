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

func TestFIX63A_All112DBRowsProduceExactBonuses(t *testing.T) {
	gd := loadDBFixture(t)
	ctx := context.Background()

	for _, id := range domainpassive.AllSkillIDs() {
		tpl := gd.GetSkill(id)
		if tpl == nil {
			t.Fatalf("DB fixture missing skill %d", id)
		}
		svc := NewService(fakeSkillSource{ids: []int{id}}, nil, gd, zap.NewNop())
		b := svc.AggregateCharacterStatBonuses(ctx, 1)
		spec, _ := domainpassive.Lookup(id)
		switch spec.Kind {
		case domainpassive.KindBattlePetPair, domainpassive.KindPetPassive, domainpassive.KindNoOp:
			if len(b.Flat) != 0 || len(b.Percent) != 0 || len(b.Float) != 0 || len(b.FinalAdds) != 0 {
				t.Fatalf("skill %d (kind %d) must return 0 in Batch 1, got %+v", id, spec.Kind, b)
			}
		case domainpassive.KindStatBuffDB:
			if id == 3423 {
				if b.Percent[domainchar.PropMagicAttack] != 10 || b.Percent[domainchar.PropMaxHP] != -10 || b.Float[domainchar.PropCriticalDamage] != 50 || b.Flat[domainchar.PropCounter] != 0 {
					t.Fatalf("3423 bonuses = %+v, want MagicAtk%%=10 MaxHP%%=-10 CritDmg=50 Counter=0", b)
				}
			} else if len(b.Flat) == 0 && len(b.Percent) == 0 && len(b.Float) == 0 && len(b.FinalAdds) == 0 {
				t.Fatalf("skill %d (KindStatBuffDB) unexpectedly returned empty bonuses", id)
			}
		case domainpassive.KindStatDesc:
			if spec.ReduceHurt1 > 0 && b.Float[domainchar.PropReduceHurt1] != float64(spec.ReduceHurt1) {
				t.Fatalf("skill %d ReduceHurt1 = %v, want %d", id, b.Float[domainchar.PropReduceHurt1], spec.ReduceHurt1)
			}
			if spec.ReduceHurt2 > 0 && b.Float[domainchar.PropReduceHurt2] != float64(spec.ReduceHurt2) {
				t.Fatalf("skill %d ReduceHurt2 = %v, want %d", id, b.Float[domainchar.PropReduceHurt2], spec.ReduceHurt2)
			}
			if spec.DebuffResist > 0 && b.Float[domainchar.PropDebuffResist] != spec.DebuffResist {
				t.Fatalf("skill %d DebuffResist = %v, want %v", id, b.Float[domainchar.PropDebuffResist], spec.DebuffResist)
			}
			if spec.DefensePct > 0 && b.Percent[domainchar.PropDefense] != spec.DefensePct {
				t.Fatalf("skill %d DefensePct = %d, want %d", id, b.Percent[domainchar.PropDefense], spec.DefensePct)
			}
			if spec.MaxHPFlat > 0 && b.Flat[domainchar.PropMaxHP] != spec.MaxHPFlat {
				t.Fatalf("skill %d MaxHPFlat = %d, want %d", id, b.Flat[domainchar.PropMaxHP], spec.MaxHPFlat)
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
