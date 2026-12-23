// FIX_44 tests of the personal experience multiplier of the triple experience book. A shared reward of 100 is split
// into 50 for each of two members before the book applies.
package combat

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domaincombat "mcgame-server/internal/domain/combat"

	"go.uber.org/zap"
)

type bookReaders map[int64]float64

func (b bookReaders) BattleExpMultipliers(_ context.Context, id int64) (float64, float64) {
	if m, ok := b[id]; ok {
		return m, m
	}
	return 1, 1
}

type expBookCharRepo struct {
	testCharacterRepo
	chars map[int64]*domainchar.Character
}

func (r *expBookCharRepo) FindByID(_ context.Context, id int64) (*domainchar.Character, error) {
	return r.chars[id], nil
}

func TestExpBook_TriplesOnlyTheReader(t *testing.T) {
	repo := &expBookCharRepo{chars: map[int64]*domainchar.Character{1: {ID: 1, Level: 50}, 2: {ID: 2, Level: 50}}}
	svc := NewService(newTestBattleRepo(), &testBattleLogRepo{}, nil, repo, nil, &testPetRepo{}, zap.NewNop())
	svc.SetExpBuffProvider(bookReaders{1: 3})
	battle := domaincombat.NewBattle(domaincombat.BattleTypePVE, 20)
	for _, id := range []int64{1, 2} {
		battle.AddParticipant(&domaincombat.Participant{ID: string(rune('0' + id)), Side: domaincombat.SidePlayer, EntityType: domaincombat.ParticipantTypeCharacter, EntityID: id, IsAlive: true})
	}
	result := &domaincombat.BattleResult{ExpReward: 100}
	svc.applyCharacterRewards(context.Background(), battle, result)
	if a, b := result.EnsureCharacterReward(1).ExpReward, result.EnsureCharacterReward(2).ExpReward; a != 150 || b != 50 {
		t.Fatalf("reader got %d, team mate %d, want 150 and 50", a, b)
	}
	if result.ExpReward != 50 {
		t.Fatalf("shared reward changed to %d", result.ExpReward)
	}
}

func TestExpBook_PetAndNoProvider(t *testing.T) {
	svc := &Service{}
	if svc.buffedCharacterExp(context.Background(), 1, 100) != 100 || svc.buffedPetExp(context.Background(), 1, 100) != 100 {
		t.Fatal("experience must be unchanged without a provider")
	}
	svc.SetExpBuffProvider(bookReaders{1: 3})
	if got := svc.buffedPetExp(context.Background(), 1, 50); got != 150 {
		t.Fatalf("pet exp %d, want 150", got)
	}
}
