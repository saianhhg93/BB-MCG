// Fix40 regression tests for pet battle vitals persistence.
// Open-sourced by BaoLT

package combat

import (
	"context"
	"testing"

	"go.uber.org/zap/zaptest"

	domaincombat "mcgame-server/internal/domain/combat"
	domainpet "mcgame-server/internal/domain/pet"
)

type fix40PetRepo struct {
	domainpet.Repository
	pets  map[int64]*domainpet.Pet
	saved []*domainpet.Pet
}

func newFix40PetRepo(pets ...*domainpet.Pet) *fix40PetRepo {
	m := make(map[int64]*domainpet.Pet, len(pets))
	for _, p := range pets {
		m[p.ID] = p
	}
	return &fix40PetRepo{pets: m}
}

func (r *fix40PetRepo) FindByID(ctx context.Context, id int64) (*domainpet.Pet, error) {
	p, ok := r.pets[id]
	if !ok {
		return nil, nil
	}
	return p, nil
}

func (r *fix40PetRepo) Save(ctx context.Context, pet *domainpet.Pet) error {
	r.pets[pet.ID] = pet
	r.saved = append(r.saved, pet)
	return nil
}

func newFix40Service(t *testing.T, repo *fix40PetRepo) *Service {
	t.Helper()
	return &Service{
		petRepo: repo,
		logger:  zaptest.NewLogger(t),
	}
}

func fix40BattleWithPet(currentHP int, isAlive bool, currentMP int) *domaincombat.Battle {
	return &domaincombat.Battle{
		Participants: []*domaincombat.Participant{
			{
				EntityType: domaincombat.ParticipantTypePet,
				EntityID:   31,
				Side:       domaincombat.SidePlayer,
				CurrentHP:  currentHP,
				IsAlive:    isAlive,
				CurrentMP:  currentMP,
			},
		},
	}
}

func TestFix40_PersistBattlePetVitals_DeadPetClampedToHP1(t *testing.T) {
	pet := &domainpet.Pet{
		ID:          31,
		CharacterID: 1,
		Name:        "Loni",
		CurrentHP:   904,
		MaxHP:       904,
		CurrentMP:   200,
		MaxMP:       200,
		Life:        10000,
	}
	repo := newFix40PetRepo(pet)
	svc := newFix40Service(t, repo)
	battle := fix40BattleWithPet(0, false, 50)

	svc.persistBattlePetVitals(context.Background(), battle)
	svc.applyPetLifeDrain(context.Background(), battle)

	saved, err := repo.FindByID(context.Background(), 31)
	if err != nil {
		t.Fatalf("FindByID returned error: %v", err)
	}
	if saved == nil {
		t.Fatal("expected saved pet, got nil")
	}
	if saved.CurrentHP != 1 {
		t.Fatalf("expected CurrentHP 1, got %d", saved.CurrentHP)
	}
	if saved.CurrentMP != 50 {
		t.Fatalf("expected CurrentMP 50, got %d", saved.CurrentMP)
	}
	if saved.Life != 9990 {
		t.Fatalf("expected Life 9990, got %d", saved.Life)
	}
}

func TestFix40_PersistBattlePetVitals_AlivePetKeepsHP(t *testing.T) {
	pet := &domainpet.Pet{
		ID:          31,
		CharacterID: 1,
		Name:        "Loni",
		CurrentHP:   904,
		MaxHP:       904,
		CurrentMP:   200,
		MaxMP:       200,
		Life:        10000,
	}
	repo := newFix40PetRepo(pet)
	svc := newFix40Service(t, repo)
	battle := fix40BattleWithPet(450, true, 50)

	svc.persistBattlePetVitals(context.Background(), battle)
	svc.applyPetLifeDrain(context.Background(), battle)

	saved, err := repo.FindByID(context.Background(), 31)
	if err != nil {
		t.Fatalf("FindByID returned error: %v", err)
	}
	if saved == nil {
		t.Fatal("expected saved pet, got nil")
	}
	if saved.CurrentHP != 450 {
		t.Fatalf("expected CurrentHP 450, got %d", saved.CurrentHP)
	}
	if saved.CurrentMP != 50 {
		t.Fatalf("expected CurrentMP 50, got %d", saved.CurrentMP)
	}
	if saved.Life != 9990 {
		t.Fatalf("expected Life 9990, got %d", saved.Life)
	}
}

func TestFix40_PersistBattlePetVitals_OverkillClampedToHP1(t *testing.T) {
	pet := &domainpet.Pet{
		ID:          31,
		CharacterID: 1,
		Name:        "Loni",
		CurrentHP:   904,
		MaxHP:       904,
		CurrentMP:   200,
		MaxMP:       200,
		Life:        10000,
	}
	repo := newFix40PetRepo(pet)
	svc := newFix40Service(t, repo)
	battle := fix40BattleWithPet(-50, false, 50)

	svc.persistBattlePetVitals(context.Background(), battle)
	svc.applyPetLifeDrain(context.Background(), battle)

	saved, err := repo.FindByID(context.Background(), 31)
	if err != nil {
		t.Fatalf("FindByID returned error: %v", err)
	}
	if saved == nil {
		t.Fatal("expected saved pet, got nil")
	}
	if saved.CurrentHP != 1 {
		t.Fatalf("expected CurrentHP 1, got %d", saved.CurrentHP)
	}
	if saved.CurrentMP != 50 {
		t.Fatalf("expected CurrentMP 50, got %d", saved.CurrentMP)
	}
	if saved.Life != 9990 {
		t.Fatalf("expected Life 9990, got %d", saved.Life)
	}
}