// FIX_68: the pet in a battle carries the Hồn Khí level and pet rune stats, both from the start and when it is called in
// during the battle, and calling it in does not touch the stored pet before the round is resolved.
package combat

import (
	"context"
	"testing"

	apppet "mcgame-server/internal/application/pet"
	appstatfeature "mcgame-server/internal/application/statfeature"
	domainpet "mcgame-server/internal/domain/pet"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

func TestFIX68_BattlePetCarriesDecoStats(t *testing.T) {
	ctx := context.Background()
	features := memrepo.NewStatFeatures()
	data := memrepo.DecoGameData(t)
	stats := appstatfeature.NewService(features, zap.NewNop())
	stats.SetGameDataManager(data)
	pet := func(id int64, state int) *domainpet.Pet {
		return &domainpet.Pet{ID: id, CharacterID: 1, Level: 50, GrowRate: 1, Life: 10000, CurrentHP: 9000, Property: map[string]interface{}{"state": state}}
	}
	pets := memrepo.NewPets(pet(1, 1), pet(2, 3))
	provider := apppet.NewService(pets, zap.NewNop())
	provider.SetGameDataManager(data)
	provider.SetFeatureBonusProvider(stats)
	svc := NewService(nil, nil, nil, nil, nil, pets, zap.NewNop())
	svc.SetBattlePetProvider(provider)

	bare, err := svc.getBattlePet(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	before := svc.buildPetParticipantFromPet(context.Background(), bare, 1, 15)
	if err := features.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: 1, FeatureKey: domainfeature.FeatureDecoHole,
		State: map[string]interface{}{"positions": map[string]interface{}{"2": map[string]interface{}{"hid": 104, "r2": 840, "r4": 1520}}},
	}); err != nil {
		t.Fatal(err)
	}

	active, err := svc.getBattlePet(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	started := svc.buildPetParticipantFromPet(context.Background(), active, 1, 15)
	called, err := svc.ResolveBattlePetSelection(ctx, 1, 2, 15)
	if err != nil {
		t.Fatal(err)
	}
	for name, p := range map[string]struct{ hp, cur, atk, magic, speed int }{
		"started": {started.MaxHP, started.CurrentHP, started.Attack, started.MagicAttack, started.Speed},
		"called":  {called.MaxHP, called.CurrentHP, called.Attack, called.MagicAttack, called.Speed},
	} {
		if p.hp != before.MaxHP+7500 || p.atk != before.Attack+1875+3750 || p.magic != before.MagicAttack+1500 || p.speed != before.Speed+750 {
			t.Fatalf("%s: %+v, before HP %d ATK %d MATK %d SPD %d", name, p, before.MaxHP, before.Attack, before.MagicAttack, before.Speed)
		}
		if p.cur != min(9000, p.hp) || p.cur <= before.MaxHP {
			t.Fatalf("%s: current HP %d of %d", name, p.cur, p.hp)
		}
	}
	if got := active.Property["finalRebornRate"]; got != 5.0 {
		t.Fatalf("Miễn Tử rune gives %v, want 5", got)
	}
	stored, err := pets.FindByID(ctx, 2)
	if err != nil || stored.ClientState() != int(domainpet.PetStateRest) {
		t.Fatalf("stored pet already in battle: %v %v", stored, err)
	}
}
