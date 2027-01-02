// FIX_118 Track B Round 2 F2 tests exercising all 19 fractional character stat sources via real production functions.
package combat

import (
	"context"
	"encoding/json"
	"math"
	"testing"
	"time"

	appitem "mcgame-server/internal/application/item"
	appstatfeature "mcgame-server/internal/application/statfeature"
	domainchar "mcgame-server/internal/domain/character"
	domaincombat "mcgame-server/internal/domain/combat"
	domainitem "mcgame-server/internal/domain/item"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/domain/stats"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/memrepo"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

func loadF2Table(t *testing.T, gd *gamedata.Manager, table string, rows interface{}) {
	t.Helper()
	raw, err := json.Marshal(rows)
	if err != nil {
		t.Fatalf("marshal %s: %v", table, err)
	}
	var slice []json.RawMessage
	if err := json.Unmarshal(raw, &slice); err != nil {
		t.Fatalf("unmarshal %s: %v", table, err)
	}
	if err := gd.GetCache().LoadTable(table, slice); err != nil {
		t.Fatalf("load %s: %v", table, err)
	}
}

func assertF2CharSourceAligned(
	t *testing.T,
	name string,
	char *domainchar.Character,
	b domainchar.EquipmentStatBonuses,
	check func(t *testing.T, base, applied *domainchar.Character, view map[string]interface{}, p *domaincombat.Participant, eff stats.EffectiveStats),
) {
	t.Helper()
	base := char.Clone()
	base.RecalculateStats()
	base.CurrentHP = base.MaxHP

	view := domainchar.BuildViewPropertiesWithEquipment(base, b)
	applied := base.Clone()
	applied.ApplyEquipmentBonuses(b)
	eff := applied.Effective()

	svc := NewService(fix118EmptyBattleRepo{}, nil, nil, memrepo.NewCharacters(base), nil, mapPetRepo{}, zap.NewNop())
	svc.SetEquipmentStatsProvider(fix118CharBonusStub{b: b})
	battle, err := svc.StartPVEBattleWithTemplate(context.Background(), base.ID, 1, 0, NPCTemplateData{ID: 1, Name: "Dummy", Level: 1, Life: 1000}, true)
	if err != nil {
		t.Fatalf("%s: StartPVEBattleWithTemplate failed: %v", name, err)
	}
	p := battle.GetParticipant("1")
	if p == nil {
		t.Fatalf("%s: missing player participant", name)
	}
	check(t, base, applied, view, p, eff)
}

func assertClose(t *testing.T, label string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-4 {
		t.Errorf("%s = %.6f, want %.6f", label, got, want)
	}
}

func newF2CharSvc(gd *gamedata.Manager, char *domainchar.Character, prog *domainfeature.CharacterProgression, states []*domainfeature.CharacterFeatureState, items []*domainitem.Item, now time.Time) *appstatfeature.Service {
	svc := appstatfeature.NewService(&f2FeatureRepo{prog: prog, states: states}, zap.NewNop())
	svc.SetGameDataManager(gd)
	svc.SetCharacterRepository(memrepo.NewCharacters(char))
	svc.SetNowFunc(func() time.Time { return now })
	if items != nil {
		svc.SetItemRepository(memrepo.NewItems(items...))
	}
	return svc
}

type f2FeatureRepo struct {
	prog   *domainfeature.CharacterProgression
	states []*domainfeature.CharacterFeatureState
}

func (r *f2FeatureRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return r.prog, nil
}
func (r *f2FeatureRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (r *f2FeatureRepo) ListCharacterFeatureStates(context.Context, int64) ([]*domainfeature.CharacterFeatureState, error) {
	return r.states, nil
}
func (r *f2FeatureRepo) UpsertCharacterFeatureState(context.Context, *domainfeature.CharacterFeatureState) error {
	return nil
}
func (r *f2FeatureRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *f2FeatureRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *f2FeatureRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

func TestFix118B_R2_CharacterSourcesPerSourceMatrix(t *testing.T) {
	now := time.Now()
	day := gametime.CycleDayMDW(now)
	baseChar := func() *domainchar.Character {
		return &domainchar.Character{ID: 1, Name: "Hero", Level: 50, ClassID: 1, ClassRank: 1, Strength: 40, Stamina: 40, Agility: 20, Intelligence: 20, Spirit: 20, CriticalDmg: 150}
	}

	t.Run("awakening", func(t *testing.T) {
		gd := gamedata.NewManager(nil, zap.NewNop())
		loadF2Table(t, gd, models.TableAwakening, []models.AwakeningTemplate{{ID: 1, Prop1: 13, PropNum1: 2.46, Prop2: 14, PropNum2: 1.35}})
		ch := baseChar()
		b := newF2CharSvc(gd, ch, &domainfeature.CharacterProgression{AwakenLevel: 1}, nil, nil, now).AggregateCharacterStatBonuses(context.Background(), 1)
		assertF2CharSourceAligned(t, "awakening", ch, b, func(t *testing.T, base, app *domainchar.Character, _ map[string]interface{}, p *domaincombat.Participant, eff stats.EffectiveStats) {
			assertClose(t, "sheet FinalCritical delta", app.FinalCritical-base.FinalCritical, 2.46)
			assertClose(t, "participant CriticalPct delta", p.CriticalPct-base.FinalCritical, 2.46)
			if got, want := eff.Get(stats.PropCritRate), int64(math.Round((base.FinalCritical+2.46)*10)); got != want {
				t.Errorf("eff PropCritRate=%d want %d", got, want)
			}
			assertClose(t, "sheet FinalDefy delta", app.FinalDefy-base.FinalDefy, 1.35)
			assertClose(t, "participant PraDefPct delta", p.PraDefPct-base.FinalDefy, 1.35)
		})
	})

	t.Run("soul", func(t *testing.T) {
		gd := gamedata.NewManager(nil, zap.NewNop())
		loadF2Table(t, gd, models.TableSoul, []models.SoulTemplate{{ID: 1, Prop1: 13, PropNum1: 0.49, Prop2: 12, PropNum2: 0.75, Prop3: 10, PropNum3: 0.65}})
		ch := baseChar()
		b := newF2CharSvc(gd, ch, &domainfeature.CharacterProgression{SoulLevel: 1}, nil, nil, now).AggregateCharacterStatBonuses(context.Background(), 1)
		assertF2CharSourceAligned(t, "soul", ch, b, func(t *testing.T, base, app *domainchar.Character, _ map[string]interface{}, p *domaincombat.Participant, eff stats.EffectiveStats) {
			assertClose(t, "FinalCritical delta", app.FinalCritical-base.FinalCritical, 0.49)
			assertClose(t, "Participant CriticalPct delta", p.CriticalPct-base.FinalCritical, 0.49)
			assertClose(t, "FinalCombo", app.FinalCombo, 0.75)
			assertClose(t, "Participant Combo", float64(p.Combo)+p.ComboFraction, 0.75)
			assertClose(t, "FinalCounter", app.FinalCounter, 0.65)
			assertClose(t, "Participant Counter", float64(p.Counter)+p.CounterFraction, 0.65)
			if eff.Get(stats.PropCombo) != 8 || eff.Get(stats.PropCounter) != 7 {
				t.Errorf("eff combo=%d counter=%d want 8/7", eff.Get(stats.PropCombo), eff.Get(stats.PropCounter))
			}
		})
	})

	t.Run("stars_with_addition", func(t *testing.T) {
		gd := gamedata.NewManager(nil, zap.NewNop())
		loadF2Table(t, gd, models.TableStarsTemplate, []models.StarsTemplateTemplate{{ID: 1, Type: 1, Level: 1, AddProp: "critical", AddValue: 1.2}})
		ch := baseChar()
		states := []*domainfeature.CharacterFeatureState{{CharacterID: 1, FeatureKey: domainfeature.FeatureStars, State: map[string]interface{}{"1": map[string]interface{}{"level": 1, "addition": 1.5}}}}
		b := newF2CharSvc(gd, ch, nil, states, nil, now).AggregateCharacterStatBonuses(context.Background(), 1)
		assertF2CharSourceAligned(t, "stars", ch, b, func(t *testing.T, base, app *domainchar.Character, _ map[string]interface{}, p *domaincombat.Participant, _ stats.EffectiveStats) {
			assertClose(t, "FinalCritical delta", app.FinalCritical-base.FinalCritical, 1.8)
			assertClose(t, "Participant CriticalPct delta", p.CriticalPct-base.FinalCritical, 1.8)
		})
	})

	t.Run("magic_array", func(t *testing.T) {
		gd := gamedata.NewManager(nil, zap.NewNop())
		loadF2Table(t, gd, models.TableStarsTemplate, []models.StarsTemplateTemplate{
			{ID: 1, Type: 1, Level: 1, AddProp: "critical", AddValue: 0.85},
			{ID: 2, Type: 2, Level: 1, AddProp: "hit", AddValue: 0.65},
		})
		ch := baseChar()
		states := []*domainfeature.CharacterFeatureState{{CharacterID: 1, FeatureKey: domainfeature.FeatureMagicArray, State: map[string]interface{}{"starsNow": map[string]interface{}{"0": 1, "1": 1}}}}
		b := newF2CharSvc(gd, ch, nil, states, nil, now).AggregateCharacterStatBonuses(context.Background(), 1)
		assertF2CharSourceAligned(t, "magic_array", ch, b, func(t *testing.T, base, app *domainchar.Character, _ map[string]interface{}, p *domaincombat.Participant, _ stats.EffectiveStats) {
			assertClose(t, "FinalCritical delta", app.FinalCritical-base.FinalCritical, 0.85)
			assertClose(t, "Participant CriticalPct delta", p.CriticalPct-base.FinalCritical, 0.85)
			assertClose(t, "ExactHit delta", app.ExactHit()-base.ExactHit(), 0.65)
			assertClose(t, "Participant Hit delta", float64(p.Hit)+p.HitFraction-base.ExactHit(), 0.65)
		})
	})

	t.Run("explorer_medal", func(t *testing.T) {
		gd := gamedata.NewManager(nil, zap.NewNop())
		loadF2Table(t, gd, models.TableExplorerMedal, []models.ExplorerMedalTemplate{{ID: 1, PropType1: 13, PropNum1: 0.55, PropType2: 14, PropNum2: 0.45, PropType3: 12, PropNum3: 0.35}})
		ch := baseChar()
		states := []*domainfeature.CharacterFeatureState{{CharacterID: 1, FeatureKey: domainfeature.FeatureExplorerMedal, State: map[string]interface{}{"info": "1|0"}}}
		b := newF2CharSvc(gd, ch, nil, states, nil, now).AggregateCharacterStatBonuses(context.Background(), 1)
		assertF2CharSourceAligned(t, "explorer_medal", ch, b, func(t *testing.T, base, app *domainchar.Character, _ map[string]interface{}, p *domaincombat.Participant, _ stats.EffectiveStats) {
			assertClose(t, "FinalCritical delta", app.FinalCritical-base.FinalCritical, 0.55)
			assertClose(t, "Participant CriticalPct delta", p.CriticalPct-base.FinalCritical, 0.55)
			assertClose(t, "FinalDefy delta", app.FinalDefy-base.FinalDefy, 0.45)
			assertClose(t, "FinalCombo", app.FinalCombo, 0.35)
		})
	})

	t.Run("war_sprite", func(t *testing.T) {
		gd := gamedata.NewManager(nil, zap.NewNop())
		loadF2Table(t, gd, models.TableWarSprite, []models.WarSpriteTemplate{{ID: 1101, Kind: 1, Level: 1, PT1: 13, PN1: 7500, PT2: 14, PN2: 6500}})
		ch := baseChar()
		states := []*domainfeature.CharacterFeatureState{{CharacterID: 1, FeatureKey: domainfeature.FeatureWarSprite, State: map[string]interface{}{"wObj": map[string]interface{}{"1": 1101}}}}
		b := newF2CharSvc(gd, ch, nil, states, nil, now).AggregateCharacterStatBonuses(context.Background(), 1)
		assertF2CharSourceAligned(t, "war_sprite", ch, b, func(t *testing.T, base, app *domainchar.Character, _ map[string]interface{}, p *domaincombat.Participant, _ stats.EffectiveStats) {
			assertClose(t, "FinalCritical delta", app.FinalCritical-base.FinalCritical, 0.75)
			assertClose(t, "Participant CriticalPct delta", p.CriticalPct-base.FinalCritical, 0.75)
			assertClose(t, "FinalDefy delta", app.FinalDefy-base.FinalDefy, 0.65)
		})
	})

	t.Run("medal", func(t *testing.T) {
		gd := gamedata.NewManager(nil, zap.NewNop())
		loadF2Table(t, gd, models.TableMedal, []models.MedalTemplate{
			{ID: 101, Sid: 2001, PropType: 13, PropVal: 65},
			{ID: 102, Sid: 2002, PropType: 14, PropVal: 85},
			{ID: 103, Sid: 2003, PropType: 71, PropVal: 145},
		})
		ch := baseChar()
		states := []*domainfeature.CharacterFeatureState{{CharacterID: 1, FeatureKey: domainfeature.FeatureMedal, State: map[string]interface{}{"bag": map[string]interface{}{"2001": map[string]interface{}{"t": 101}, "2002": map[string]interface{}{"t": 102}, "2003": map[string]interface{}{"t": 103}}}}}
		b := newF2CharSvc(gd, ch, nil, states, nil, now).AggregateCharacterStatBonuses(context.Background(), 1)
		assertF2CharSourceAligned(t, "medal", ch, b, func(t *testing.T, base, app *domainchar.Character, _ map[string]interface{}, p *domaincombat.Participant, _ stats.EffectiveStats) {
			assertClose(t, "FinalCritical delta", app.FinalCritical-base.FinalCritical, 0.65)
			assertClose(t, "FinalDefy delta", app.FinalDefy-base.FinalDefy, 0.85)
			assertClose(t, "FinalCriticalDamage", app.FinalCriticalDamage, 1.45)
			assertClose(t, "Participant CritDmg", float64(p.CriticalDmg)+p.CriticalDmgFraction, 151.45)
		})
	})

	t.Run("heiyaoshi", func(t *testing.T) {
		gd := gamedata.NewManager(nil, zap.NewNop())
		ch := baseChar()
		states := []*domainfeature.CharacterFeatureState{{CharacterID: 1, FeatureKey: domainfeature.FeatureHeiyaoshi, State: map[string]interface{}{"Buff": map[string]interface{}{"13": 0.85, "14": 0.55, "12": 0.45, "10": 0.35, "71": 1.25}}}}
		b := newF2CharSvc(gd, ch, nil, states, nil, now).AggregateCharacterStatBonuses(context.Background(), 1)
		assertF2CharSourceAligned(t, "heiyaoshi", ch, b, func(t *testing.T, base, app *domainchar.Character, _ map[string]interface{}, p *domaincombat.Participant, _ stats.EffectiveStats) {
			assertClose(t, "FinalCritical delta", app.FinalCritical-base.FinalCritical, 0.85)
			assertClose(t, "Participant CriticalPct delta", p.CriticalPct-base.FinalCritical, 0.85)
			assertClose(t, "FinalDefy delta", app.FinalDefy-base.FinalDefy, 0.55)
			assertClose(t, "FinalCombo", app.FinalCombo, 0.45)
			assertClose(t, "FinalCounter", app.FinalCounter, 0.35)
			assertClose(t, "FinalCriticalDamage", app.FinalCriticalDamage, 1.25)
		})
	})

	t.Run("pm_daily_buff", func(t *testing.T) {
		gd := gamedata.NewManager(nil, zap.NewNop())
		loadF2Table(t, gd, models.TableBuff, []models.BuffTemplate{{ID: 555, PercentFlag: 0, Prop1: 13, PropNum1: 0.75, Prop2: 8, PropNum2: 0.45, Prop3: 9, PropNum3: 0.55}})
		ch := baseChar()
		states := []*domainfeature.CharacterFeatureState{{CharacterID: 1, FeatureKey: domainfeature.FeaturePMDailyBuff, State: map[string]interface{}{"day": day, "buffId": 555}}}
		b := newF2CharSvc(gd, ch, nil, states, nil, now).AggregateCharacterStatBonuses(context.Background(), 1)
		assertF2CharSourceAligned(t, "pm_daily_buff", ch, b, func(t *testing.T, base, app *domainchar.Character, _ map[string]interface{}, p *domaincombat.Participant, _ stats.EffectiveStats) {
			assertClose(t, "FinalCritical delta", app.FinalCritical-base.FinalCritical, 0.75)
			assertClose(t, "ExactHit delta", app.ExactHit()-base.ExactHit(), 0.45)
			assertClose(t, "ExactDodge delta", app.ExactDodge()-base.ExactDodge(), 0.55)
		})
	})

	t.Run("magic_crystal", func(t *testing.T) {
		gd := gamedata.NewManager(nil, zap.NewNop())
		ch := baseChar()
		states := []*domainfeature.CharacterFeatureState{{CharacterID: 1, FeatureKey: domainfeature.FeatureMagicCrystal, State: map[string]interface{}{"crystals": []interface{}{map[string]interface{}{"index": 7, "lv": 0, "l": 50, "s": 0, "a": 1}}}}}
		b := newF2CharSvc(gd, ch, nil, states, nil, now).AggregateCharacterStatBonuses(context.Background(), 1)
		assertF2CharSourceAligned(t, "magic_crystal", ch, b, func(t *testing.T, base, app *domainchar.Character, _ map[string]interface{}, p *domaincombat.Participant, _ stats.EffectiveStats) {
			assertClose(t, "FinalCritical delta", app.FinalCritical-base.FinalCritical, 0.6)
			assertClose(t, "Participant CriticalPct delta", p.CriticalPct-base.FinalCritical, 0.6)
		})
	})

	t.Run("monster_heart_single_and_combine", func(t *testing.T) {
		gd := gamedata.NewManager(nil, zap.NewNop())
		loadF2Table(t, gd, models.TableCreaturehContain, []models.CreaturehContainTemplate{{ID: 11, Num: 10000}})
		loadF2Table(t, gd, models.TableCreaturehHeart, []models.CreaturehHeartTemplate{{ID: 1, PropType: 13, Propnum: 5500}, {ID: 2, PropType: 71, Propnum: 125}})
		loadF2Table(t, gd, models.TableCreaturehCombine, []models.CreaturehCombineTemplate{{ID: 11011, PropType1: 13, PNum1: 3500, PropType2: 71, PNum2: 250}})
		ch := baseChar()
		states := []*domainfeature.CharacterFeatureState{{CharacterID: 1, FeatureKey: domainfeature.FeatureMonsterHeart, State: map[string]interface{}{"data": map[string]interface{}{
			"heartBoxLev":   map[string]interface{}{"1": 1},
			"hadActHole":    map[string]interface{}{"1": map[string]interface{}{"1": 1, "2": 2}},
			"hadActCombine": map[string]interface{}{"1": map[string]interface{}{"1101": map[string]interface{}{"color": 1, "talent": 10000}}},
		}}}}
		b := newF2CharSvc(gd, ch, nil, states, nil, now).AggregateCharacterStatBonuses(context.Background(), 1)
		assertF2CharSourceAligned(t, "monster_heart", ch, b, func(t *testing.T, base, app *domainchar.Character, _ map[string]interface{}, p *domaincombat.Participant, _ stats.EffectiveStats) {
			assertClose(t, "FinalCritical delta", app.FinalCritical-base.FinalCritical, 0.90)
			assertClose(t, "FinalCriticalDamage", app.FinalCriticalDamage, 3.75)
		})
	})

	t.Run("stone_seal_add_block", func(t *testing.T) {
		gd := gamedata.NewManager(nil, zap.NewNop())
		loadF2Table(t, gd, models.TableItemTemplate, []models.ItemTemplateTemplate{
			{ID: 10, PropType: 1, Color: 4, ProplNum: 10},
			{ID: 20, PropType: 2, Color: 4, ProplNum: 10},
		})
		eq := &domainitem.Item{ID: 100, CharacterID: 1, SlotType: domainitem.SlotTypeEquipped, SlotIndex: 0, Properties: map[string]interface{}{"t1": 10}}
		ch := baseChar()
		states := []*domainfeature.CharacterFeatureState{{CharacterID: 1, FeatureKey: domainfeature.FeatureStoneSeal, State: map[string]interface{}{"stone": map[string]interface{}{"1": map[string]interface{}{"lvl": 5, "data": map[string]interface{}{"s1": 20}}}}}}
		b := newF2CharSvc(gd, ch, nil, states, []*domainitem.Item{eq}, now).AggregateCharacterStatBonuses(context.Background(), 1)
		wantN := 5.40001 * 10.0 * 23.26693
		wantVal := 1.0 + math.Floor((wantN/10000.0)*100)/100
		if wantVal <= 1.0 {
			t.Fatalf("bad stone seal expectation: %v", wantVal)
		}
		assertF2CharSourceAligned(t, "stone_seal", ch, b, func(t *testing.T, base, app *domainchar.Character, _ map[string]interface{}, p *domaincombat.Participant, _ stats.EffectiveStats) {
			assertClose(t, "FinalCritical delta", app.FinalCritical-base.FinalCritical, wantVal)
			assertClose(t, "Participant CriticalPct delta", p.CriticalPct-base.FinalCritical, wantVal)
		})
	})

	t.Run("mystery_treasure", func(t *testing.T) {
		gd := gamedata.NewManager(nil, zap.NewNop())
		loadF2Table(t, gd, models.TableMystre, []models.MystreTemplate{{ID: 1, Per: 0, PropType: 13, PropNum: 0.65}, {ID: 2, Per: 0, PropType: 14, PropNum: 0.55}, {ID: 3, Per: 1, PropType: 4, PropNum: 10.5}})
		ch := baseChar()
		states := []*domainfeature.CharacterFeatureState{{CharacterID: 1, FeatureKey: domainfeature.FeatureMysteryTreasure, State: map[string]interface{}{"mysBook": map[string]interface{}{"1": map[string]interface{}{"1": 1, "2": 1, "3": 1}}}}}
		b := newF2CharSvc(gd, ch, nil, states, nil, now).AggregateCharacterStatBonuses(context.Background(), 1)
		assertF2CharSourceAligned(t, "mystery_treasure", ch, b, func(t *testing.T, base, app *domainchar.Character, _ map[string]interface{}, p *domaincombat.Participant, _ stats.EffectiveStats) {
			assertClose(t, "FinalCritical delta", app.FinalCritical-base.FinalCritical, 0.65)
			assertClose(t, "FinalDefy delta", app.FinalDefy-base.FinalDefy, 0.55)
			wantAtk := int(math.Round(float64(base.Attack) * 1.105))
			if app.Attack != wantAtk || p.Attack != wantAtk {
				t.Errorf("attack sheet=%d participant=%d want %d", app.Attack, p.Attack, wantAtk)
			}
		})
	})

	t.Run("deco_character", func(t *testing.T) {
		gd := gamedata.NewManager(nil, zap.NewNop())
		loadF2Table(t, gd, models.TableDecoRune, []models.DecoRuneTemplate{
			{ID: 1, Kind: 1, PropType: 8, PropNum: 6000},
			{ID: 2, Kind: 1, PropType: 9, PropNum: 6000},
			{ID: 3, Kind: 1, PropType: 13, PropNum: 3000},
			{ID: 4, Kind: 1, PropType: 14, PropNum: 2500},
			{ID: 5, Kind: 1, PropType: 71, PropNum: 50},
		})
		ch := baseChar()
		states := []*domainfeature.CharacterFeatureState{{CharacterID: 1, FeatureKey: domainfeature.FeatureDecoHole, State: map[string]interface{}{"1": map[string]interface{}{"r1": 1, "r3": 2, "r5": 3, "r7": 4, "r9": 5}}}}
		b := newF2CharSvc(gd, ch, nil, states, nil, now).AggregateCharacterStatBonuses(context.Background(), 1)
		assertF2CharSourceAligned(t, "deco_character", ch, b, func(t *testing.T, base, app *domainchar.Character, _ map[string]interface{}, p *domaincombat.Participant, _ stats.EffectiveStats) {
			assertClose(t, "ExactHit delta", app.ExactHit()-base.ExactHit(), 0.6)
			assertClose(t, "ExactDodge delta", app.ExactDodge()-base.ExactDodge(), 0.6)
			assertClose(t, "FinalCritical delta", app.FinalCritical-base.FinalCritical, 0.3)
			assertClose(t, "FinalDefy delta", app.FinalDefy-base.FinalDefy, 0.25)
			assertClose(t, "FinalCriticalDamage", app.FinalCriticalDamage, 0.5)
		})
	})

	t.Run("mytc", func(t *testing.T) {
		gd := gamedata.NewManager(nil, zap.NewNop())
		loadF2Table(t, gd, models.TableMytcDetail, []models.MytcDetailTemplate{{ID: 1, Tid: 1, Lev: 1, C1: "13:0.85|14:0.45|12:0.35|10:0.25"}})
		ch := baseChar()
		states := []*domainfeature.CharacterFeatureState{{CharacterID: 1, FeatureKey: domainfeature.FeatureEventsPhase6C, State: map[string]interface{}{"mytc": map[string]interface{}{"tc": map[string]interface{}{"1": 1}}}}}
		b := newF2CharSvc(gd, ch, nil, states, nil, now).AggregateCharacterStatBonuses(context.Background(), 1)
		assertF2CharSourceAligned(t, "mytc", ch, b, func(t *testing.T, base, app *domainchar.Character, _ map[string]interface{}, p *domaincombat.Participant, _ stats.EffectiveStats) {
			assertClose(t, "FinalCritical delta", app.FinalCritical-base.FinalCritical, 0.85)
			assertClose(t, "FinalDefy delta", app.FinalDefy-base.FinalDefy, 0.45)
			assertClose(t, "FinalCombo", app.FinalCombo, 0.35)
			assertClose(t, "FinalCounter", app.FinalCounter, 0.25)
		})
	})

	t.Run("qiling_flag2", func(t *testing.T) {
		gd := gamedata.NewManager(nil, zap.NewNop())
		eq := &domainitem.Item{ID: 200, CharacterID: 1, TemplateID: 3000, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeEquipped, SlotIndex: 0, Properties: map[string]interface{}{"flag2": `{"1":{"t":8,"v":12.34},"2":{"t":9,"v":5.67},"3":{"t":13,"v":2.35},"4":{"t":71,"v":15.5}}`}}
		itemSvc := appitem.NewService(memrepo.NewItems(eq), zap.NewNop())
		itemSvc.SetGameDataManager(gd)
		b := itemSvc.AggregateEquipmentStats(context.Background(), 1)
		assertF2CharSourceAligned(t, "qiling_flag2", baseChar(), b, func(t *testing.T, base, app *domainchar.Character, _ map[string]interface{}, p *domaincombat.Participant, _ stats.EffectiveStats) {
			assertClose(t, "ExactHit delta", app.ExactHit()-base.ExactHit(), 12.34)
			assertClose(t, "ExactDodge delta", app.ExactDodge()-base.ExactDodge(), 5.67)
			assertClose(t, "FinalCritical delta", app.FinalCritical-base.FinalCritical, 2.35)
			assertClose(t, "FinalCriticalDamage", app.FinalCriticalDamage, 15.5)
		})
	})

	t.Run("prabuff_and_mount", func(t *testing.T) {
		gd := gamedata.NewManager(nil, zap.NewNop())
		loadF2Table(t, gd, models.TableMount, []models.MountTemplate{{ID: 1, Type: 1, Level: 1, LifeBasic: 100.4, PhyAttackBasic: 50.6, DebuffBasic: 2.5}})
		ch := baseChar()
		states := []*domainfeature.CharacterFeatureState{
			{CharacterID: 1, FeatureKey: domainfeature.FeaturePraBuff, State: map[string]interface{}{"peoAttack": 3, "peoSpeed": 3, "def": 1}},
			{CharacterID: 1, FeatureKey: domainfeature.FeatureMount, State: map[string]interface{}{"lv": 1, "upLv": 0}},
		}
		b := newF2CharSvc(gd, ch, nil, states, nil, now).AggregateCharacterStatBonuses(context.Background(), 1)
		assertF2CharSourceAligned(t, "prabuff_and_mount", ch, b, func(t *testing.T, base, app *domainchar.Character, _ map[string]interface{}, p *domaincombat.Participant, _ stats.EffectiveStats) {
			wantAtk := int(math.Round((float64(base.Attack) + 50.6) * (1.0 + 0.36/100.0)))
			wantSpd := int(math.Round(float64(base.Speed) * (1.0 + 0.36/100.0)))
			if app.Attack != wantAtk || p.Attack != wantAtk {
				t.Errorf("attack sheet=%d participant=%d want %d", app.Attack, p.Attack, wantAtk)
			}
			if app.Speed != wantSpd || p.Speed != wantSpd {
				t.Errorf("speed sheet=%d participant=%d want %d", app.Speed, p.Speed, wantSpd)
			}
			assertClose(t, "FinalPraDef", app.FinalPraDef, 0.06)
			assertClose(t, "FinalDebuffResiRate", app.FinalDebuffResiRate, 2.5)
		})
	})
}
