// Red-first tests for FIX_116 Part D: mount stats read from feature_key='mount' with mount-local percentage formula.
package statfeature

import (
	"context"
	"encoding/json"
	"math"
	"testing"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/domain/stats"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type mountTestFeatRepo struct {
	states []*domainfeature.CharacterFeatureState
}

func (r *mountTestFeatRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *mountTestFeatRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (r *mountTestFeatRepo) ListCharacterFeatureStates(context.Context, int64) ([]*domainfeature.CharacterFeatureState, error) {
	return r.states, nil
}
func (r *mountTestFeatRepo) UpsertCharacterFeatureState(context.Context, *domainfeature.CharacterFeatureState) error {
	return nil
}
func (r *mountTestFeatRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *mountTestFeatRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *mountTestFeatRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

type mountTestCharRepo struct {
	c *domainchar.Character
}

func (r *mountTestCharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return r.c, nil
}
func (r *mountTestCharRepo) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *mountTestCharRepo) FindByMapID(context.Context, int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *mountTestCharRepo) FindByName(context.Context, string) (*domainchar.Character, error) {
	return nil, nil
}
func (r *mountTestCharRepo) Create(context.Context, *domainchar.Character) error { return nil }
func (r *mountTestCharRepo) Update(context.Context, *domainchar.Character) error { return nil }
func (r *mountTestCharRepo) Delete(context.Context, int64) error                 { return nil }
func (r *mountTestCharRepo) ExistsByName(context.Context, string) (bool, error)  { return false, nil }
func (r *mountTestCharRepo) UpdatePosition(context.Context, int64, domainchar.Position) error {
	return nil
}
func (r *mountTestCharRepo) UpdateStats(context.Context, int64, int, int, int) error { return nil }
func (r *mountTestCharRepo) SpendVigor(context.Context, int64, int) (int, int, bool, error) {
	return 0, 0, false, nil
}
func (r *mountTestCharRepo) SetMaxVigor(context.Context, int64, int) error { return nil }
func (r *mountTestCharRepo) FindInactiveBefore(context.Context, interface{}) ([]*domainchar.Character, error) {
	return nil, nil
}

func loadTestMountGD(t *testing.T) *gamedata.Manager {
	t.Helper()
	gd := gamedata.NewManager(nil, zap.NewNop())
	if err := gd.GetCache().LoadTable(models.TableMount, []json.RawMessage{
		json.RawMessage(`{"id":1,"type":1,"level":0,"exp":100,"life_basic":155,"debuff_basic":0.03}`),
		json.RawMessage(`{"id":11,"type":1,"level":10,"exp":11505,"life_basic":11026,"debuff_basic":2.21}`),
		json.RawMessage(`{"id":20,"type":1,"level":19,"exp":90000,"life_basic":57547,"debuff_basic":9.99}`),
		json.RawMessage(`{"id":21,"type":2,"level":0,"exp":50,"mount_lev_limit":5,"dress_id":1,"life_per":0,"debuff_per":0}`),
		json.RawMessage(`{"id":26,"type":2,"level":5,"exp":40,"mount_lev_limit":25,"dress_id":12,"life_per":24,"debuff_per":20}`),
		json.RawMessage(`{"id":33,"type":2,"level":12,"exp":20,"mount_lev_limit":40,"dress_id":17,"life_per":100,"debuff_per":20}`),
	}); err != nil {
		t.Fatalf("load mount: %v", err)
	}
	if err := gd.GetCache().LoadTable(models.TableMountDress, []json.RawMessage{
		json.RawMessage(`{"id":1,"name":"Cơ bản","life_basic":0,"life_per":0}`),
		json.RawMessage(`{"id":6,"name":"Ma Tinh Chi Vương","life_basic":1553,"life_per":0}`),
		json.RawMessage(`{"id":7,"name":"Viêm Lang","life_basic":0,"life_per":8}`),
		json.RawMessage(`{"id":12,"name":"Dress 12","life_basic":0,"life_per":0}`),
		json.RawMessage(`{"id":17,"name":"Dress 17","life_basic":0,"life_per":0}`),
	}); err != nil {
		t.Fatalf("load mount dress: %v", err)
	}
	return gd
}

func TestFix116MountStatsFormulaAndGates(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	gd := loadTestMountGD(t)

	cases := []struct {
		name      string
		classRank int
		state     map[string]interface{}
		wantHP    int
	}{
		{
			name:      "locked mount gives zero",
			classRank: 0,
			state:     map[string]interface{}{"lv": 10, "upLv": 5},
			wantHP:    0,
		},
		{
			name:      "lv 0 upLv 0 gives 155",
			classRank: 1,
			state:     map[string]interface{}{"lv": 0, "upLv": 0},
			wantHP:    155,
		},
		{
			name:      "lv 10 upLv 5 gives 13672",
			classRank: 1,
			state:     map[string]interface{}{"lv": 10, "upLv": 5},
			wantHP:    13672,
		},
		{
			name:      "lv 10 upLv 5 plus Ma Tinh Chi Vuong and Viem Lang gives 16604",
			classRank: 1,
			state: map[string]interface{}{
				"lv":   10,
				"upLv": 5,
				"extraDresses": map[string]interface{}{
					"6": int64(1),
					"7": now.Add(time.Hour).UnixMilli(),
				},
			},
			wantHP: 16604,
		},
		{
			name:      "expired dress ignored",
			classRank: 1,
			state: map[string]interface{}{
				"lv":   10,
				"upLv": 5,
				"extraDresses": map[string]interface{}{
					"6": now.Add(-time.Minute).UnixMilli(),
				},
			},
			wantHP: 13672,
		},
		{
			name:      "percent does not multiply character hp",
			classRank: 1,
			state:     map[string]interface{}{"lv": 0, "upLv": 12},
			wantHP:    310,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := domainchar.NewCharacter(uuid.New(), "MountHero", 1, 0)
			c.ID = 1
			c.ClassRank = tc.classRank
			featRepo := &mountTestFeatRepo{
				states: []*domainfeature.CharacterFeatureState{
					{CharacterID: 1, FeatureKey: domainfeature.FeatureMount, State: tc.state},
				},
			}
			svc := NewService(featRepo, zap.NewNop())
			svc.SetCharacterRepository(&mountTestCharRepo{c: c})
			svc.SetGameDataManager(gd)
			svc.SetNowFunc(func() time.Time { return now })

			bonuses := svc.AggregateCharacterStatBonuses(context.Background(), 1)
			if got := bonuses.Flat[domainchar.PropMaxHP]; got != tc.wantHP {
				t.Fatalf("PropMaxHP flat = %d, want %d (percent=%d)", got, tc.wantHP, bonuses.Percent[domainchar.PropMaxHP])
			}
			if bonuses.Percent[domainchar.PropMaxHP] != 0 {
				t.Fatalf("mount must not add Percent to character HP, got %d", bonuses.Percent[domainchar.PropMaxHP])
			}
		})
	}

	t.Run("debuff resist unit matches Effective()", func(t *testing.T) {
		c := domainchar.NewCharacter(uuid.New(), "ResistHero", 1, 0)
		c.ID = 1
		c.ClassRank = 1
		featRepo := &mountTestFeatRepo{
			states: []*domainfeature.CharacterFeatureState{
				{CharacterID: 1, FeatureKey: domainfeature.FeatureMount, State: map[string]interface{}{"lv": 19, "upLv": 0}},
			},
		}
		svc := NewService(featRepo, zap.NewNop())
		svc.SetCharacterRepository(&mountTestCharRepo{c: c})
		svc.SetGameDataManager(gd)
		svc.SetNowFunc(func() time.Time { return now })

		bonuses := svc.AggregateCharacterStatBonuses(context.Background(), 1)
		c.RecalculateStats()
		c.ApplyEquipmentBonuses(bonuses)
		if math.Abs(c.FinalDebuffResiRate-9.99) > 1e-6 {
			t.Fatalf("FinalDebuffResiRate = %v, want 9.99", c.FinalDebuffResiRate)
		}
		es := c.Effective()
		if got := es.Get(stats.PropResistDebuff); got != 100 {
			t.Fatalf("Effective PropResistDebuff = %d, want 100 (~10%%)", got)
		}
	})
}
