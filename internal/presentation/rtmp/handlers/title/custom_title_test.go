// Unit tests for Star Instance custom title crafting (setCustomTitle) supporting string and numeric keys.
package title

import (
	"context"
	"testing"

	apptitle "mcgame-server/internal/application/title"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type ctCharRepo struct {
	c *domainchar.Character
}

func (r *ctCharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) { return r.c, nil }
func (r *ctCharRepo) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *ctCharRepo) FindByMapID(context.Context, int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *ctCharRepo) FindByName(context.Context, string) (*domainchar.Character, error) {
	return nil, nil
}
func (r *ctCharRepo) Create(context.Context, *domainchar.Character) error { return nil }
func (r *ctCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.c = c
	return nil
}
func (r *ctCharRepo) Delete(context.Context, int64) error                              { return nil }
func (r *ctCharRepo) ExistsByName(context.Context, string) (bool, error)               { return false, nil }
func (r *ctCharRepo) UpdatePosition(context.Context, int64, domainchar.Position) error { return nil }
func (r *ctCharRepo) UpdateStats(context.Context, int64, int, int, int) error          { return nil }
func (r *ctCharRepo) SpendVigor(context.Context, int64, int) (int, int, bool, error) {
	return 0, 100, true, nil
}

type ctTitleRepo struct {
	granted []int
}

func (r *ctTitleRepo) GetCharacterTitles(context.Context, int64) ([]int, error) {
	return r.granted, nil
}
func (r *ctTitleRepo) GetCharacterSpecialTitles(context.Context, int64) ([]int, error) {
	return nil, nil
}
func (r *ctTitleRepo) AddTitle(_ context.Context, _ int64, tid int) error {
	r.granted = append(r.granted, tid)
	return nil
}
func (r *ctTitleRepo) SetActiveTitle(context.Context, int64, int) error        { return nil }
func (r *ctTitleRepo) SetActiveSpecialTitle(context.Context, int64, int) error { return nil }
func (r *ctTitleRepo) HasTitle(_ context.Context, _ int64, tid int) (bool, error) {
	for _, g := range r.granted {
		if g == tid {
			return true, nil
		}
	}
	return false, nil
}
func (r *ctTitleRepo) GetActiveTitle(context.Context, int64) (int, error)        { return 0, nil }
func (r *ctTitleRepo) GetActiveSpecialTitle(context.Context, int64) (int, error) { return 0, nil }

type ctFeatureRepo struct {
	saved *domainfeature.CharacterFeatureState
}

func (r *ctFeatureRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *ctFeatureRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (r *ctFeatureRepo) ListCharacterFeatureStates(context.Context, int64) ([]*domainfeature.CharacterFeatureState, error) {
	return nil, nil
}
func (r *ctFeatureRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	r.saved = st
	return nil
}
func (r *ctFeatureRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *ctFeatureRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *ctFeatureRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (r *ctFeatureRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

func TestSetCustomTitleStringAndNumericKeys(t *testing.T) {
	c := domainchar.NewCharacter(uuid.New(), "StarHero", 1, 0)
	c.ID, c.StarPnt = 7, 1000
	featRepo := &ctFeatureRepo{}
	titleSvc := apptitle.NewService(&ctTitleRepo{}, zap.NewNop())

	h := NewHandler(titleSvc, nil, zap.NewNop())
	h.SetCharacterRepository(&ctCharRepo{c: c})
	h.SetStatFeatureRepository(featRepo)

	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetCharacter("7")
	conn.SetSceneInfo(1, 7)
	ctx := &rtmp.RPCContext{Context: context.Background(), CharacterID: "7", Connection: conn}

	res1, _ := h.SetCustomTitle(ctx, []interface{}{float64(211), "3", float64(2), "8"})
	if res1 != true || c.StarPnt != 550 || featRepo.saved == nil {
		t.Fatalf("SetCustomTitle string keys failed: res=%v starPnt=%d", res1, c.StarPnt)
	}
	res2, _ := h.SetCustomTitle(ctx, []interface{}{float64(211), float64(4), float64(1), float64(9)})
	if res2 != true || c.StarPnt != 100 {
		t.Fatalf("SetCustomTitle numeric keys failed: res=%v starPnt=%d", res2, c.StarPnt)
	}
}
