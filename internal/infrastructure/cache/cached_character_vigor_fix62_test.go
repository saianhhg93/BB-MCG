// FIX_62(R1): verifies character.Service.SpendVigor routes through CachedCharacterRepository to delegate.SpendVigor,
// updates cached Vigor/MaxVigor (including when ok=false), never calls generic Update, and leaves CurrentSP untouched.
package cache

import (
	"context"
	"testing"

	appchar "mcgame-server/internal/application/character"
	domainchar "mcgame-server/internal/domain/character"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type vigorDelegateRepo struct {
	char           *domainchar.Character
	spendCalls     int
	lastCost       int
	updateCalls    int
	returnVigor    int
	returnMaxVigor int
	returnOK       bool
}

func (r *vigorDelegateRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return r.char, nil
}
func (r *vigorDelegateRepo) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *vigorDelegateRepo) FindByMapID(context.Context, int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *vigorDelegateRepo) FindByName(context.Context, string) (*domainchar.Character, error) {
	return nil, nil
}
func (r *vigorDelegateRepo) Create(context.Context, *domainchar.Character) error { return nil }
func (r *vigorDelegateRepo) Update(context.Context, *domainchar.Character) error {
	r.updateCalls++
	return nil
}
func (r *vigorDelegateRepo) Delete(context.Context, int64) error { return nil }
func (r *vigorDelegateRepo) ExistsByName(context.Context, string) (bool, error) {
	return false, nil
}
func (r *vigorDelegateRepo) UpdatePosition(context.Context, int64, domainchar.Position) error {
	return nil
}
func (r *vigorDelegateRepo) UpdateStats(context.Context, int64, int, int, int) error { return nil }
func (r *vigorDelegateRepo) SpendVigor(_ context.Context, _ int64, cost int) (int, int, bool, error) {
	r.spendCalls++
	r.lastCost = cost
	return r.returnVigor, r.returnMaxVigor, r.returnOK, nil
}

func TestFIX62R1_CachedCharacterRepoSpendVigor(t *testing.T) {
	pc := NewPlayerCache(nil, nil, nil, nil, nil, nil, zap.NewNop())
	cachedChar := &domainchar.Character{ID: 7, Vigor: 100, MaxVigor: 100, CurrentSP: 88}
	pc.activeSessions[7] = &PlayerData{CharacterID: 7, Character: cachedChar}

	delegate := &vigorDelegateRepo{
		char:           cachedChar,
		returnVigor:    75,
		returnMaxVigor: 100,
		returnOK:       true,
	}
	repo := NewCachedCharacterRepository(pc, delegate)
	svc := appchar.NewService(repo, zap.NewNop())

	remaining, maxVigor, ok, err := svc.SpendVigor(context.Background(), 7, 25)
	if err != nil || !ok {
		t.Fatalf("SpendVigor err=%v ok=%v", err, ok)
	}
	if delegate.spendCalls != 1 || delegate.lastCost != 25 || delegate.updateCalls != 0 {
		t.Fatalf("delegate spendCalls=%d lastCost=%d updateCalls=%d, want 1/25/0",
			delegate.spendCalls, delegate.lastCost, delegate.updateCalls)
	}
	if remaining != 75 || maxVigor != 100 {
		t.Fatalf("remaining=%d maxVigor=%d, want 75/100", remaining, maxVigor)
	}
	got := pc.GetPlayer(7).GetCharacter()
	if got.Vigor != 75 || got.CurrentSP != 88 {
		t.Fatalf("cached vigor=%d currentSP=%d, want 75/88", got.Vigor, got.CurrentSP)
	}

	delegate.returnVigor = 10
	delegate.returnMaxVigor = 100
	delegate.returnOK = false
	remaining, maxVigor, ok, err = svc.SpendVigor(context.Background(), 7, 25)
	if err != nil || ok {
		t.Fatalf("expected ok=false err=nil, got ok=%v err=%v", ok, err)
	}
	if remaining != 10 || maxVigor != 100 {
		t.Fatalf("remaining=%d maxVigor=%d, want 10/100", remaining, maxVigor)
	}
	if pc.GetPlayer(7).GetCharacter().Vigor != 10 {
		t.Fatalf("cache must update even when ok=false, got vigor=%d", pc.GetPlayer(7).GetCharacter().Vigor)
	}
}
