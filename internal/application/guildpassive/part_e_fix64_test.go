// FIX_64(E) tests: Pet Nhanh Nhen (5187..5192) adds flat speed prop 11 via EnrichPet and combat Participants,
// including mid-battle summoned pets, persists without guild (Q1), and lv 7..10 give zero.
package guildpassive

import (
	"context"
	"testing"

	appcombat "mcgame-server/internal/application/combat"
	apppet "mcgame-server/internal/application/pet"
	domainchar "mcgame-server/internal/domain/character"
	domaincombat "mcgame-server/internal/domain/combat"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type partEPetRepo struct {
	domainpet.Repository
	pets []*domainpet.Pet
}

func (r *partEPetRepo) FindByCharacterID(_ context.Context, charID int64) ([]*domainpet.Pet, error) {
	var out []*domainpet.Pet
	for _, p := range r.pets {
		if p.CharacterID == charID {
			out = append(out, p)
		}
	}
	return out, nil
}

func (r *partEPetRepo) FindByID(_ context.Context, id int64) (*domainpet.Pet, error) {
	for _, p := range r.pets {
		if p.ID == id {
			return p, nil
		}
	}
	return nil, nil
}

func TestFIX64E_PetNhanhNhenAll6LevelsAndExcluded(t *testing.T) {
	ctx := context.Background()
	want := []struct {
		id  int
		spd int
	}{
		{5187, 40},
		{5188, 80},
		{5189, 140},
		{5190, 240},
		{5191, 340},
		{5192, 450},
	}
	for _, tc := range want {
		svc := NewService(fakeSkillSource{ids: []int{tc.id}}, nil, zap.NewNop())
		got := svc.AggregatePetGuildBonuses(ctx, 1)
		if got.Flat[11] != tc.spd {
			t.Fatalf("skill %d speed bonus = %d, want %d", tc.id, got.Flat[11], tc.spd)
		}
	}
	svcCombined := NewService(fakeSkillSource{ids: []int{5187, 5192}}, nil, zap.NewNop())
	if got := svcCombined.AggregatePetGuildBonuses(ctx, 1).Flat[11]; got != 450 {
		t.Fatalf("combined lv1+lv6 speed bonus = %d, want 450", got)
	}
	svcExcluded := NewService(fakeSkillSource{ids: []int{5193, 5194, 5195, 5196}}, nil, zap.NewNop())
	if got := svcExcluded.AggregatePetGuildBonuses(ctx, 1).Flat[11]; got != 0 {
		t.Fatalf("lv7..10 speed bonus = %d, want 0", got)
	}
}

func TestFIX64E_PetNhanhNhenEnrichAndCombatParticipants(t *testing.T) {
	ctx := context.Background()
	gd := memrepo.GameData(t, map[string][]string{
		"TBL_CREATURE": {
			`{"id":608,"name":"Chim Ưng Cổ","use_lv":50,"life":1000,"mp":200,"speed":100,"phy_att":100,"mag_att":50,"phy_def":50,"mag_def":50}`,
		},
	})
	ch := &domainchar.Character{ID: 1, Name: "TieuBao", ClassID: 1, Level: 50, Strength: 50, Agility: 50, Stamina: 50, Intelligence: 50, Spirit: 50}
	ch.RecalculateStats()
	ch.CurrentHP = ch.MaxHP
	chars := memrepo.NewCharacters(ch)

	makePet := func(id int64, active bool) *domainpet.Pet {
		p := &domainpet.Pet{
			ID:              id,
			CharacterID:     1,
			TemplateID:      608,
			Name:            "Chim",
			Level:           50,
			IsFollowing:     active,
			Life:            1000,
			CurrentHP:       1000,
			CurrentMP:       200,
			AptStrength:     1000,
			AptAgility:      1000,
			AptStamina:      1000,
			AptIntelligence: 1000,
			AptEnergy:       1000,
			GrowRate:        1.0,
		}
		return p
	}
	basePet := makePet(101, true)
	baseRepo := &partEPetRepo{pets: []*domainpet.Pet{basePet}}
	baseSvc := apppet.NewService(baseRepo, zap.NewNop())
	baseSvc.SetGameDataManager(gd)
	baseSvc.EnrichPet(ctx, basePet)
	baseSpeed, _ := basePet.Property["finalSpeed"].(int)

	pet1 := makePet(101, true)
	pet2 := makePet(102, false)
	repo := &partEPetRepo{pets: []*domainpet.Pet{pet1, pet2}}
	petSvc := apppet.NewService(repo, zap.NewNop())
	petSvc.SetGameDataManager(gd)
	petSvc.SetGuildBonusProvider(NewService(fakeSkillSource{ids: []int{5192}}, gd, zap.NewNop()))
	petSvc.EnrichPet(ctx, pet1)
	gotSpeed, _ := pet1.Property["finalSpeed"].(int)
	if gotSpeed != baseSpeed+450 {
		t.Fatalf("EnrichPet finalSpeed = %d, want %d (base %d + 450)", gotSpeed, baseSpeed+450, baseSpeed)
	}

	combatSvc := appcombat.NewService(&partEBattleRepo{}, nil, nil, chars, nil, repo, zap.NewNop())
	combatSvc.SetBattlePetProvider(petSvc)
	combatSvc.SetGameDataManager(gd)
	b, err := combatSvc.StartPVEBattleWithRoster(ctx, []int64{1}, 1, 0, []appcombat.NPCTemplateData{{ID: 99, Name: "Slime", Level: 10, Life: 1000}}, true)
	if err != nil {
		t.Fatalf("StartPVEBattleWithRoster err=%v", err)
	}
	if pp := b.GetParticipant("pet_101"); pp == nil || pp.Speed != baseSpeed+450 {
		t.Fatalf("battle pet_101 Speed = %+v, want %d", pp, baseSpeed+450)
	}

	summoned, err := combatSvc.ResolveBattlePetSelection(ctx, 1, 102, 10)
	if err != nil || summoned == nil {
		t.Fatalf("ResolveBattlePetSelection err=%v pet=%+v", err, summoned)
	}
	if summoned.Speed != baseSpeed+450 {
		t.Fatalf("mid-battle summoned pet Speed = %d, want %d", summoned.Speed, baseSpeed+450)
	}
}

type partEBattleRepo struct {
	battles map[string]*domaincombat.Battle
}

func (r *partEBattleRepo) GetByID(id string) (*domaincombat.Battle, error) { return r.battles[id], nil }
func (r *partEBattleRepo) GetByParticipant(string) (*domaincombat.Battle, error) {
	return nil, nil
}
func (r *partEBattleRepo) Store(b *domaincombat.Battle) error {
	if r.battles == nil {
		r.battles = map[string]*domaincombat.Battle{}
	}
	r.battles[b.ID] = b
	return nil
}
func (r *partEBattleRepo) Remove(id string) error               { delete(r.battles, id); return nil }
func (r *partEBattleRepo) GetAllActive() []*domaincombat.Battle { return nil }
