// Unit tests for FIX_22 title buff fallback from TitleTemplate.B and stat bonus aggregation.
package title

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

type titleWithBuffRepo struct {
	titleTestRepo
	activeTitle  int
	specialTitle int
}

func (r *titleWithBuffRepo) GetActiveTitle(context.Context, int64) (int, error) {
	return r.activeTitle, nil
}

func (r *titleWithBuffRepo) GetActiveSpecialTitle(context.Context, int64) (int, error) {
	return r.specialTitle, nil
}

type titleTestGameData struct {
	titles map[int]*models.TitleTemplate
	buffs  map[int]*models.BuffTemplate
}

func (g *titleTestGameData) GetTitle(id int) *models.TitleTemplate { return g.titles[id] }
func (g *titleTestGameData) GetBuff(id int) *models.BuffTemplate   { return g.buffs[id] }

func TestTitle_BuffFallbackAndStatBonuses(t *testing.T) {
	repo := &titleWithBuffRepo{
		activeTitle:  1,
		specialTitle: 15,
	}
	gd := &titleTestGameData{
		titles: map[int]*models.TitleTemplate{
			1:  {ID: 1, B: 546},
			15: {ID: 15, B: 594},
		},
		buffs: map[int]*models.BuffTemplate{
			546: {ID: 546, PercentFlag: 1, Prop1: 1, PropNum1: 3},
			594: {ID: 594, PercentFlag: 0, Prop1: 4, PropNum1: 120},
		},
	}

	svc := NewService(repo, zap.NewNop())
	svc.SetGameDataProvider(gd)

	bd := svc.buildTitleBuffPayload(1)
	if bd == nil || bd["bid"] != int64(546) {
		t.Fatalf("expected buff payload bid=546 from B fallback, got %#v", bd)
	}

	bonuses := svc.AggregateCharacterStatBonuses(context.Background(), 77)
	if bonuses.Flat[domainchar.PropAttack] != 120 || bonuses.Percent[domainchar.PropMaxHP] != 3 {
		t.Fatalf("unexpected title stat bonuses: flat=%v percent=%v", bonuses.Flat, bonuses.Percent)
	}
}
