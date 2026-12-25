// FIX_63(E) application tests: FinalDebuffResiRate transfer, 3423 chain multiplier (with active override),
// and Phat Hy Thuat (2154..2163) solo/party/PvP/TeamPvP behavior including EffStats sync.
package combat

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainpassive "mcgame-server/internal/domain/classpassive"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/domain/stats"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type stubClassPassiveProvider struct {
	byChar map[int64]domainpassive.CombatEffects
}

func (p stubClassPassiveProvider) CombatEffects(_ context.Context, charID int64) domainpassive.CombatEffects {
	return p.byChar[charID]
}

type stubEquipDebuffProvider struct {
	byChar map[int64]domainchar.EquipmentStatBonuses
}

func (p stubEquipDebuffProvider) AggregateEquipmentStats(_ context.Context, charID int64) domainchar.EquipmentStatBonuses {
	if b, ok := p.byChar[charID]; ok {
		return b
	}
	return domainchar.NewEquipmentStatBonuses()
}
func (p stubEquipDebuffProvider) GetBattleEquipmentInfo(context.Context, int64, int) (int64, int) {
	return 0, 0
}

type mapPetRepo struct {
	emptyPetRepoForE
	byOwner map[int64]*domainpet.Pet
}

type emptyPetRepoForE struct{}

func (emptyPetRepoForE) Save(context.Context, *domainpet.Pet) error              { return nil }
func (emptyPetRepoForE) FindByID(context.Context, int64) (*domainpet.Pet, error) { return nil, nil }
func (emptyPetRepoForE) FindByCharacterID(context.Context, int64) ([]*domainpet.Pet, error) {
	return nil, nil
}
func (emptyPetRepoForE) FindFollowingPet(context.Context, int64) (*domainpet.Pet, error) {
	return nil, nil
}
func (emptyPetRepoForE) Delete(context.Context, int64) error                  { return nil }
func (emptyPetRepoForE) Count(context.Context, int64) (int, error)            { return 0, nil }
func (emptyPetRepoForE) UpdateFollowState(context.Context, int64, bool) error { return nil }
func (emptyPetRepoForE) ClearFollowing(context.Context, int64) error          { return nil }

func (r mapPetRepo) FindByCharacterID(_ context.Context, charID int64) ([]*domainpet.Pet, error) {
	if p := r.byOwner[charID]; p != nil {
		return []*domainpet.Pet{p}, nil
	}
	return nil, nil
}

func (r mapPetRepo) FindFollowingPet(_ context.Context, charID int64) (*domainpet.Pet, error) {
	return r.byOwner[charID], nil
}

func newTestPet(id, ownerID int64) *domainpet.Pet {
	return &domainpet.Pet{
		ID: id, CharacterID: ownerID, Name: "Wolf", Level: 50, Life: 100,
		MaxHP: 1000, CurrentHP: 1000,
		IsFollowing: true, Property: map[string]interface{}{"finalAttack": 100, "finalMAttack": 80, "finalSpeed": 90},
	}
}

func TestFIX63E_DebuffResistAnd3423CopiedIntoBattle(t *testing.T) {
	ctx := context.Background()
	char := &domainchar.Character{ID: 1, Name: "Priest", ClassID: 3, Level: 50, Stamina: 50, Intelligence: 50, Spirit: 50}
	char.RecalculateStats()
	char.CurrentHP = char.MaxHP
	chars := memrepo.NewCharacters(char)

	bonuses := domainchar.NewEquipmentStatBonuses()
	bonuses.AddFloat(domainchar.PropDebuffResist, 20)

	svc := NewService(newTestBattleRepo(), nil, nil, chars, nil, emptyPetRepoForE{}, zap.NewNop())
	svc.SetEquipmentStatsProvider(stubEquipDebuffProvider{byChar: map[int64]domainchar.EquipmentStatBonuses{1: bonuses}})
	svc.SetClassPassiveProvider(stubClassPassiveProvider{byChar: map[int64]domainpassive.CombatEffects{
		1: {ElementChainDamageMult: 1.5},
	}})

	b, err := svc.StartPVEBattleWithTemplate(ctx, 1, 1, 0, NPCTemplateData{ID: 99, Name: "Slime", Level: 10, Life: 1000}, true)
	if err != nil {
		t.Fatalf("battle failed: %v", err)
	}
	p := b.GetParticipant("1")
	if p.DebuffResistPct != 20 {
		t.Fatalf("DebuffResistPct = %v, want 20", p.DebuffResistPct)
	}
	if p.ElementChainDamageMult != 1.5 {
		t.Fatalf("ElementChainDamageMult = %v, want 1.5", p.ElementChainDamageMult)
	}
}

func TestFIX63E_PhatHyThuatAllModesAndNoPet(t *testing.T) {
	ctx := context.Background()
	phatHyPct := [10]int{5, 7, 9, 13, 17, 21, 25, 30, 35, 40}

	makeChar := func(id int64, classID int) *domainchar.Character {
		c := &domainchar.Character{ID: id, Name: "H", ClassID: classID, Level: 50, Strength: 100, Agility: 100, Stamina: 100, Intelligence: 100, Spirit: 100}
		c.RecalculateStats()
		c.CurrentHP = c.MaxHP
		return c
	}

	c1Base := makeChar(1, 5)
	c2Base := makeChar(2, 1)

	for i, pct := range phatHyPct {
		chars := memrepo.NewCharacters(makeChar(1, 5), makeChar(2, 1))
		passives := stubClassPassiveProvider{byChar: map[int64]domainpassive.CombatEffects{
			1: {BattlePetPairPct: pct},
		}}

		svcNoPet := NewService(newTestBattleRepo(), nil, nil, chars, nil, emptyPetRepoForE{}, zap.NewNop())
		svcNoPet.SetClassPassiveProvider(passives)
		bNoPet, err := svcNoPet.StartPVEBattleWithTemplate(ctx, 1, 1, 0, NPCTemplateData{ID: 99, Name: "Slime", Level: 10, Life: 1000}, true)
		if err != nil {
			t.Fatalf("lv%d no-pet PvE failed: %v", i+1, err)
		}
		pNoPet := bNoPet.GetParticipant("1")
		if pNoPet.Attack != c1Base.Attack || pNoPet.MagicAttack != c1Base.MagicAttack || pNoPet.Speed != c1Base.Speed {
			t.Fatalf("lv%d without pet must not boost: got %d/%d/%d want %d/%d/%d", i+1, pNoPet.Attack, pNoPet.MagicAttack, pNoPet.Speed, c1Base.Attack, c1Base.MagicAttack, c1Base.Speed)
		}

		petRepo := mapPetRepo{byOwner: map[int64]*domainpet.Pet{1: newTestPet(10, 1)}}
		svcWithPet := NewService(newTestBattleRepo(), nil, nil, chars, nil, petRepo, zap.NewNop())
		svcWithPet.SetClassPassiveProvider(passives)
		bPet, err := svcWithPet.StartPVEBattleWithRoster(ctx, []int64{1, 2}, 1, 0, []NPCTemplateData{{ID: 99, Name: "Slime", Level: 10, Life: 1000}}, true)
		if err != nil {
			t.Fatalf("lv%d party PvE failed: %v", i+1, err)
		}
		p1 := bPet.GetParticipant("1")
		wantAtk := c1Base.Attack + c1Base.Attack*pct/100
		wantMAtk := c1Base.MagicAttack + c1Base.MagicAttack*pct/100
		wantSpd := c1Base.Speed + c1Base.Speed*pct/100
		if p1.Attack != wantAtk || p1.MagicAttack != wantMAtk || p1.Speed != wantSpd {
			t.Fatalf("lv%d (%d%%) hunter = %d/%d/%d, want %d/%d/%d", i+1, pct, p1.Attack, p1.MagicAttack, p1.Speed, wantAtk, wantMAtk, wantSpd)
		}
		if p1.EffStats.Get(stats.PropPhysAtk) != int64(wantAtk) || p1.EffStats.Get(stats.PropMagAtk) != int64(wantMAtk) || p1.EffStats.Get(stats.PropSpeed) != int64(wantSpd) {
			t.Fatalf("lv%d EffStats out of sync", i+1)
		}
		if pet := bPet.GetParticipant("pet_10"); pet == nil || pet.Attack != 100 || pet.Speed != 90 {
			t.Fatalf("lv%d pet must not be boosted by Phat Hy Thuat: %+v", i+1, pet)
		}
		if ally := bPet.GetParticipant("2"); ally.Attack != c2Base.Attack {
			t.Fatalf("lv%d ally must not be boosted", i+1)
		}
	}

	chars := memrepo.NewCharacters(makeChar(1, 5), makeChar(2, 5))
	petRepo := mapPetRepo{byOwner: map[int64]*domainpet.Pet{
		1: newTestPet(11, 1),
		2: newTestPet(12, 2),
	}}
	svcPVP := NewService(newTestBattleRepo(), nil, nil, chars, nil, petRepo, zap.NewNop())
	svcPVP.SetClassPassiveProvider(stubClassPassiveProvider{byChar: map[int64]domainpassive.CombatEffects{
		1: {BattlePetPairPct: 40},
		2: {BattlePetPairPct: 25},
	}})
	pvp, err := svcPVP.StartPVPBattle(ctx, 1, 2, 10, 0)
	if err != nil {
		t.Fatalf("StartPVPBattle failed: %v", err)
	}
	if got := pvp.GetParticipant("1").Attack; got != c1Base.Attack+c1Base.Attack*40/100 {
		t.Fatalf("PvP side player atk = %d", got)
	}
	if got := pvp.GetParticipant("2").Attack; got != c1Base.Attack+c1Base.Attack*25/100 {
		t.Fatalf("PvP side enemy atk = %d", got)
	}
	svcTeamPVP := NewService(newTestBattleRepo(), nil, nil, chars, nil, petRepo, zap.NewNop())
	svcTeamPVP.SetClassPassiveProvider(stubClassPassiveProvider{byChar: map[int64]domainpassive.CombatEffects{
		1: {BattlePetPairPct: 40},
		2: {BattlePetPairPct: 25},
	}})
	tpvp, err := svcTeamPVP.StartTeamPVPBattle(ctx, []int64{1}, []int64{2}, 10, 0)
	if err != nil {
		t.Fatalf("StartTeamPVPBattle failed: %v", err)
	}
	if got := tpvp.GetParticipant("1").Attack; got != c1Base.Attack+c1Base.Attack*40/100 {
		t.Fatalf("TeamPvP side player atk = %d", got)
	}
	if got := tpvp.GetParticipant("2").Attack; got != c1Base.Attack+c1Base.Attack*25/100 {
		t.Fatalf("TeamPvP side enemy atk = %d", got)
	}
}
