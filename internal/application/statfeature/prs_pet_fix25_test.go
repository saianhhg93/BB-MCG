// Unit tests for FIX_25 pet PRS bonus aggregation (cumulative TBL_PRS_TREE 1..tid plus active TBL_PRS_SHOW forms).
package statfeature

import (
	"context"
	"testing"
	"time"

	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func TestAggregatePetPRSBonuses_SumsTreeToLevelAndActiveShows(t *testing.T) {
	nowMs := time.Now().UnixMilli()
	repo := &testRepository{
		characterState: []*domainfeature.CharacterFeatureState{
			{
				CharacterID: 77,
				FeatureKey:  domainfeature.FeaturePRS,
				State: map[string]interface{}{
					"tid":    "3",
					"actArr": map[string]interface{}{"0": 1},
					"actLimitObj": map[string]interface{}{
						"11": nowMs + 600000,
						"12": nowMs - 10000,
					},
				},
			},
		},
	}

	service := NewService(repo, zap.NewNop())
	service.SetGameDataManager(loadTestManager(t, map[string][]map[string]interface{}{
		models.TablePrsTree: {
			{"id": 1, "level": 1, "next_id": 2, "cost_stone": 230, "p_t1": 0, "p_n1": 0},
			{"id": 2, "level": 2, "next_id": 3, "cost_stone": 305, "p_t1": 1, "p_n1": 235, "p_t2": 4, "p_n2": 60, "p_t3": 31, "p_n3": 4},
			{"id": 3, "level": 3, "next_id": 4, "cost_stone": 385, "p_t1": 1, "p_n1": 310, "p_t2": 4, "p_n2": 75, "p_t3": 31, "p_n3": 6},
			{"id": 4, "level": 4, "next_id": 5, "cost_stone": 460, "p_t1": 1, "p_n1": 390},
		},
		models.TablePrsShow: {
			{"id": 1, "p_t1": 1, "p_n1": 1800, "p_t2": 59, "p_n2": 80, "p_t3": 62, "p_n3": 80, "p_t4": 14, "p_n4": 50, "p_t5": 61, "p_n5": 50, "p_t6": 34, "p_n6": 100},
			{"id": 11, "p_t1": 6, "p_n1": 500, "p_t2": 60, "p_n2": 40, "p_t3": 63, "p_n3": 30},
			{"id": 12, "p_t1": 1, "p_n1": 99999},
		},
	}))

	bonuses := service.AggregatePetPRSBonuses(context.Background(), 77)

	if got, want := bonuses.Flat[1], 235+310+1800; got != want {
		t.Fatalf("HP flat bonus = %d, want %d (expired show 12 must be ignored)", got, want)
	}
	if got, want := bonuses.Flat[4], 60+75; got != want {
		t.Fatalf("Attack flat bonus = %d, want %d", got, want)
	}
	if got, want := bonuses.Flat[6], 500; got != want {
		t.Fatalf("Defense flat bonus = %d, want %d", got, want)
	}
	if got, want := bonuses.Float[15], 0.80; got != want {
		t.Fatalf("finalReduceHurt1 (prop 59->15) = %v, want %v", got, want)
	}
	if got, want := bonuses.Float[16], 0.40; got != want {
		t.Fatalf("finalReduceHurt2 (prop 60->16) = %v, want %v", got, want)
	}
	if got, want := bonuses.Float[34], 1.00; got != want {
		t.Fatalf("finalRebornRate (prop 34) = %v, want %v", got, want)
	}
	if got, want := bonuses.Float[14], 0.50; got != want {
		t.Fatalf("finalDefy (prop 14) = %v, want %v", got, want)
	}
	if got, want := bonuses.Float[27], 0.10; got != want {
		t.Fatalf("finalResiCritical (prop 31->27) = %v, want %v", got, want)
	}
	if got, want := bonuses.Float[29], 0.50; got != want {
		t.Fatalf("finalResiDefy (prop 61->29) = %v, want %v", got, want)
	}
	if got, want := bonuses.Float[30], 0.80; got != want {
		t.Fatalf("finalEnhPhyHurt (prop 62->30) = %v, want %v", got, want)
	}
	if got, want := bonuses.Float[31], 0.30; got != want {
		t.Fatalf("finalEnhMagicHurt (prop 63->31) = %v, want %v", got, want)
	}
}
