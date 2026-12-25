// FIX_27 regression test verifying MYTC stat bonuses from data_tbl_mytc_detail are aggregated by ClassID and level.
package statfeature

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type mytcCharRepo struct {
	c *domainchar.Character
}

func (r *mytcCharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return r.c, nil
}
func (r *mytcCharRepo) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *mytcCharRepo) FindByMapID(context.Context, int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *mytcCharRepo) FindByName(context.Context, string) (*domainchar.Character, error) {
	return nil, nil
}
func (r *mytcCharRepo) Create(context.Context, *domainchar.Character) error { return nil }
func (r *mytcCharRepo) Update(context.Context, *domainchar.Character) error { return nil }
func (r *mytcCharRepo) Delete(context.Context, int64) error                 { return nil }
func (r *mytcCharRepo) ExistsByName(context.Context, string) (bool, error)  { return false, nil }
func (r *mytcCharRepo) UpdatePosition(context.Context, int64, domainchar.Position) error {
	return nil
}
func (r *mytcCharRepo) UpdateStats(context.Context, int64, int, int, int) error { return nil }
func (r *mytcCharRepo) SpendVigor(context.Context, int64, int) (int, int, bool, error) {
	return 0, 100, true, nil
}

func TestAggregateCharacterStatBonusesIncludesMYTC(t *testing.T) {
	char := domainchar.NewCharacter(uuid.New(), "MytcHero", 2, 0)
	char.ID = 99
	char.ClassID = 2

	repo := &testRepository{
		characterState: []*domainfeature.CharacterFeatureState{
			{
				CharacterID: 99,
				FeatureKey:  domainfeature.FeatureEventsPhase6C,
				State: map[string]interface{}{
					"mytc": map[string]interface{}{
						"tc": map[string]interface{}{
							"1": float64(10),
						},
					},
				},
			},
		},
	}

	mgr := loadTestManager(t, map[string][]map[string]interface{}{
		"TBL_MYTC_DETAIL": {
			{
				"id":  10,
				"tid": 1,
				"lev": 10,
				"c1":  "1:12000|4:3000|13:4|31:4|58:4|32:2",
				"c2":  "1:18000|5:3000|13:4|31:4|58:4|32:2",
			},
		},
	})

	svc := NewService(repo, zap.NewNop())
	svc.SetGameDataManager(mgr)
	svc.SetCharacterRepository(&mytcCharRepo{c: char})

	bonuses := svc.AggregateCharacterStatBonuses(context.Background(), 99)
	if bonuses.Flat[domainchar.PropMaxHP] != 18000 || bonuses.Flat[domainchar.PropMagicAttack] != 3000 {
		t.Fatalf("MYTC class 2 flat bonuses mismatch: %#v", bonuses.Flat)
	}
	if bonuses.Flat[domainchar.PropCritical] != 4 || bonuses.Float[domainchar.PropResiCritical] != 4 {
		t.Fatalf("MYTC rate bonuses mismatch: flat=%#v float=%#v", bonuses.Flat, bonuses.Float)
	}
	if bonuses.Float[domainchar.PropDebuffResist] != 4 || bonuses.Float[domainchar.PropDebuffHit] != 2 {
		t.Fatalf("MYTC debuff bonuses mismatch: float=%#v", bonuses.Float)
	}
}
