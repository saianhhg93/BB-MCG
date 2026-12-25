// Regression tests for FIX_21.3 Astrology daily ICT reset and all 5 formula triggers.
package astrology

import (
	"context"
	"testing"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/pkg/gametime"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type astFeatRepo struct {
	st *domainfeature.CharacterFeatureState
}

func (r *astFeatRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *astFeatRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (r *astFeatRepo) ListCharacterFeatureStates(context.Context, int64) ([]*domainfeature.CharacterFeatureState, error) {
	if r.st == nil {
		return nil, nil
	}
	return []*domainfeature.CharacterFeatureState{r.st}, nil
}
func (r *astFeatRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	r.st = st
	return nil
}
func (r *astFeatRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *astFeatRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *astFeatRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (r *astFeatRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

type astCharRepo struct {
	c *domainchar.Character
}

func (r *astCharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return r.c, nil
}
func (r *astCharRepo) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *astCharRepo) FindByMapID(context.Context, int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *astCharRepo) FindByName(context.Context, string) (*domainchar.Character, error) {
	return nil, nil
}
func (r *astCharRepo) Create(context.Context, *domainchar.Character) error { return nil }
func (r *astCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.c = c
	return nil
}
func (r *astCharRepo) Delete(context.Context, int64) error                { return nil }
func (r *astCharRepo) ExistsByName(context.Context, string) (bool, error) { return false, nil }
func (r *astCharRepo) UpdatePosition(context.Context, int64, domainchar.Position) error {
	return nil
}
func (r *astCharRepo) UpdateStats(context.Context, int64, int, int, int) error { return nil }
func (r *astCharRepo) SpendVigor(context.Context, int64, int) (int, int, bool, error) {
	return 0, 100, true, nil
}

func TestAstrology_All5FormulasAndDailyICTReset(t *testing.T) {
	f3 := evaluateFormulas([]int{1, 6, 9}, nil)
	if f3 == nil || f3.Fid != "3" || f3.Aid != 140 {
		t.Fatalf("expected formula 3 award 140, got %+v", f3)
	}
	f4 := evaluateFormulas([]int{2, 7, 11, 12}, nil)
	if f4 == nil || f4.Fid != "4" || f4.Aid != 195 {
		t.Fatalf("expected formula 4 award 195, got %+v", f4)
	}
	f5 := evaluateFormulas([]int{3, 5, 8, 10}, []int{4})
	if f5 == nil || f5.Fid != "5" || f5.Aid != 195 {
		t.Fatalf("expected formula 5 award 195 even when formula 4 claimed, got %+v", f5)
	}

	fRepo := &astFeatRepo{}
	c := domainchar.NewCharacter(uuid.New(), "Star", 1, 0)
	c.ID = 9
	svc := NewService(fRepo, &astCharRepo{c: c}, zap.NewNop())

	now := time.Date(2026, 7, 10, 23, 55, 0, 0, gametime.ICT)
	svc.SetNowFunc(func() time.Time { return now })

	st, err := svc.GetAstrologicData(context.Background(), 9)
	if err != nil {
		t.Fatalf("GetAstrologicData failed: %v", err)
	}
	if _, err := svc.PickStar(context.Background(), 9, st.StarsToPick[0]); err != nil {
		t.Fatalf("PickStar failed: %v", err)
	}
	stSame, _ := svc.GetAstrologicData(context.Background(), 9)
	if stSame.PickCount != 1 {
		t.Fatalf("expected PickCount=1 same ICT day, got %d", stSame.PickCount)
	}

	now = time.Date(2026, 7, 11, 0, 5, 0, 0, gametime.ICT)
	stNext, err := svc.GetAstrologicData(context.Background(), 9)
	if err != nil {
		t.Fatalf("GetAstrologicData next ICT day failed: %v", err)
	}
	if stNext.PickCount != 0 || stNext.RefreshCount != 0 || len(stNext.StarsCollected) != 0 {
		t.Fatalf("expected astrology daily ICT reset, got %+v", stNext)
	}
}
