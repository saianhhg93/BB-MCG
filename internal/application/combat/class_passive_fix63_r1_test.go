// FIX_63(R1) tests: mid-battle pet swap, summon when entering empty-handed, recall/re-summon idempotence,
// and failed summon rejection — verifying PetDebuffResist, Phat Hy Thuat, and EffStats sync.
package combat

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainpassive "mcgame-server/internal/domain/classpassive"
	domaincombat "mcgame-server/internal/domain/combat"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/domain/stats"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type multiPetRepo struct {
	emptyPetRepoForE
	byID map[int64]*domainpet.Pet
}

func (r multiPetRepo) FindByID(_ context.Context, id int64) (*domainpet.Pet, error) {
	return r.byID[id], nil
}

func (r multiPetRepo) FindByCharacterID(_ context.Context, charID int64) ([]*domainpet.Pet, error) {
	var out []*domainpet.Pet
	for _, p := range r.byID {
		if p != nil && p.CharacterID == charID && p.IsFollowing {
			out = append(out, p)
		}
	}
	return out, nil
}

func newR1Hunter() *domainchar.Character {
	c := &domainchar.Character{ID: 1, Name: "Hunter", ClassID: 5, Level: 50, Strength: 100, Agility: 100, Stamina: 100, Intelligence: 100, Spirit: 100}
	c.RecalculateStats()
	c.CurrentHP = c.MaxHP
	return c
}

func assertPairStats(t *testing.T, p *domaincombat.Participant, atk, mAtk, spd int, label string) {
	t.Helper()
	if p.Attack != atk || p.MagicAttack != mAtk || p.Speed != spd {
		t.Fatalf("%s stats = %d/%d/%d, want %d/%d/%d", label, p.Attack, p.MagicAttack, p.Speed, atk, mAtk, spd)
	}
	if p.EffStats.Get(stats.PropPhysAtk) != int64(atk) || p.EffStats.Get(stats.PropMagAtk) != int64(mAtk) || p.EffStats.Get(stats.PropSpeed) != int64(spd) {
		t.Fatalf("%s EffStats = %d/%d/%d, want %d/%d/%d", label, p.EffStats.Get(stats.PropPhysAtk), p.EffStats.Get(stats.PropMagAtk), p.EffStats.Get(stats.PropSpeed), atk, mAtk, spd)
	}
}

func TestFIX63R1_SwapSummonRecallAndFailedSummon(t *testing.T) {
	ctx := context.Background()
	base := newR1Hunter()
	wantBoostAtk := base.Attack + base.Attack*40/100
	wantBoostMAtk := base.MagicAttack + base.MagicAttack*40/100
	wantBoostSpd := base.Speed + base.Speed*40/100

	pet1 := newTestPet(101, 1)
	pet2 := newTestPet(102, 1)
	pet2.IsFollowing = false
	deadPet := newTestPet(103, 1)
	deadPet.IsFollowing = false
	deadPet.CurrentHP = 0

	pets := multiPetRepo{byID: map[int64]*domainpet.Pet{101: pet1, 102: pet2, 103: deadPet}}
	passives := stubClassPassiveProvider{byChar: map[int64]domainpassive.CombatEffects{
		1: {BattlePetPairPct: 40, PetDebuffResist: 50},
	}}

	svcSwap := NewService(newTestBattleRepo(), nil, nil, memrepo.NewCharacters(newR1Hunter()), nil, pets, zap.NewNop())
	svcSwap.SetClassPassiveProvider(passives)
	bSwap, err := svcSwap.StartPVEBattleWithTemplate(ctx, 1, 1, 0, NPCTemplateData{ID: 99, Name: "Slime", Level: 10, Life: 10000}, true)
	if err != nil {
		t.Fatalf("swap battle failed: %v", err)
	}
	ownerSwap := bSwap.GetParticipant("1")
	assertPairStats(t, ownerSwap, wantBoostAtk, wantBoostMAtk, wantBoostSpd, "swap start")
	if bSwap.GetParticipant("pet_101").DebuffResistPct != 50 {
		t.Fatalf("initial pet resist = %v, want 50", bSwap.GetParticipant("pet_101").DebuffResistPct)
	}

	replacement2, err := svcSwap.ResolveBattlePetSelection(ctx, 1, 102, 15)
	if err != nil {
		t.Fatalf("ResolveBattlePetSelection(102) failed: %v", err)
	}
	if replacement2.DebuffResistPct != 50 {
		t.Fatalf("replacement pet resist = %v, want 50", replacement2.DebuffResistPct)
	}
	tpSwap := domaincombat.NewTurnProcessor(bSwap, nil)
	tpSwap.SetCommand(&domaincombat.BattleCommand{ActorID: ownerSwap.ID, ActionType: domaincombat.ClientActionPet, SelectedPetID: 102, ReplacementPet: replacement2})
	tpSwap.ProcessRound()
	if got := bSwap.GetParticipant("pet_102"); got == nil || got.DebuffResistPct != 50 {
		t.Fatalf("swapped-in pet_102 resist = %v, want 50", got)
	}
	assertPairStats(t, ownerSwap, wantBoostAtk, wantBoostMAtk, wantBoostSpd, "after swap")

	noPetRepo := multiPetRepo{byID: map[int64]*domainpet.Pet{102: pet2, 103: deadPet}}
	svcEmpty := NewService(newTestBattleRepo(), nil, nil, memrepo.NewCharacters(newR1Hunter()), nil, noPetRepo, zap.NewNop())
	svcEmpty.SetClassPassiveProvider(passives)
	bEmpty, err := svcEmpty.StartPVEBattleWithTemplate(ctx, 1, 1, 0, NPCTemplateData{ID: 99, Name: "Slime", Level: 10, Life: 10000}, true)
	if err != nil {
		t.Fatalf("empty battle failed: %v", err)
	}
	ownerEmpty := bEmpty.GetParticipant("1")
	assertPairStats(t, ownerEmpty, base.Attack, base.MagicAttack, base.Speed, "empty start")
	if ownerEmpty.BattlePetPairApplied {
		t.Fatalf("BattlePetPairApplied must be false when entering without pet")
	}

	if _, err := svcEmpty.ResolveBattlePetSelection(ctx, 1, 103, 15); err == nil {
		t.Fatalf("expected dead pet selection error")
	}
	tpFail := domaincombat.NewTurnProcessor(bEmpty, nil)
	tpFail.SetCommand(&domaincombat.BattleCommand{ActorID: ownerEmpty.ID, ActionType: domaincombat.ClientActionPet, SelectedPetID: 103, ReplacementPet: nil})
	tpFail.ProcessRound()
	assertPairStats(t, ownerEmpty, base.Attack, base.MagicAttack, base.Speed, "after failed summon")
	if ownerEmpty.BattlePetPairApplied {
		t.Fatalf("BattlePetPairApplied must stay false after failed summon")
	}

	summoned, err := svcEmpty.ResolveBattlePetSelection(ctx, 1, 102, 15)
	if err != nil {
		t.Fatalf("ResolveBattlePetSelection(102) empty failed: %v", err)
	}
	tpSummon := domaincombat.NewTurnProcessor(bEmpty, nil)
	tpSummon.SetCommand(&domaincombat.BattleCommand{ActorID: ownerEmpty.ID, ActionType: domaincombat.ClientActionPet, SelectedPetID: 102, ReplacementPet: summoned})
	tpSummon.ProcessRound()
	if got := bEmpty.GetParticipant("pet_102"); got == nil || got.DebuffResistPct != 50 {
		t.Fatalf("summoned pet_102 resist = %v, want 50", got)
	}
	assertPairStats(t, ownerEmpty, wantBoostAtk, wantBoostMAtk, wantBoostSpd, "after first summon")
	if !ownerEmpty.BattlePetPairApplied {
		t.Fatalf("BattlePetPairApplied must be true after first summon")
	}

	tpRecall := domaincombat.NewTurnProcessor(bEmpty, nil)
	tpRecall.SetCommand(&domaincombat.BattleCommand{ActorID: ownerEmpty.ID, ActionType: domaincombat.ClientActionPet, SelectedPetID: 102})
	tpRecall.ProcessRound()
	assertPairStats(t, ownerEmpty, wantBoostAtk, wantBoostMAtk, wantBoostSpd, "after recall")

	resummoned, err := svcEmpty.ResolveBattlePetSelection(ctx, 1, 102, 15)
	if err != nil {
		t.Fatalf("ResolveBattlePetSelection(102) resummon failed: %v", err)
	}
	tpResummon := domaincombat.NewTurnProcessor(bEmpty, nil)
	tpResummon.SetCommand(&domaincombat.BattleCommand{ActorID: ownerEmpty.ID, ActionType: domaincombat.ClientActionPet, SelectedPetID: 102, ReplacementPet: resummoned})
	tpResummon.ProcessRound()
	if got := bEmpty.GetParticipant("pet_102"); got == nil || got.DebuffResistPct != 50 {
		t.Fatalf("resummoned pet_102 resist = %v, want 50", got)
	}
	assertPairStats(t, ownerEmpty, wantBoostAtk, wantBoostMAtk, wantBoostSpd, "after resummon")
}
