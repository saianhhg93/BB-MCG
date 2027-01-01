// FIX_115 Track B R4 test verifying battle-end character progress preserves recomputed element state.
package combat

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
)

type r4SpyRefreshService struct {
	bonuses domainchar.EquipmentStatBonuses
	setEe   string
}

func (s *r4SpyRefreshService) ApplyCharacterElementState(_ context.Context, char *domainchar.Character) {
	char.Ee = s.setEe
}

func (s *r4SpyRefreshService) ApplyCharacterMakerSetState(_ context.Context, _ *domainchar.Character) {
}

func (s *r4SpyRefreshService) AggregateEquipmentStats(_ context.Context, _ int64) domainchar.EquipmentStatBonuses {
	return s.bonuses
}

type r4ExpCallbackRecorder struct {
	callbackRecorder
}

func (r *r4ExpCallbackRecorder) AddExpSkill(amount int64) int64 {
	return amount
}

func TestR4_BattleEndCharacterProgress_KeepsRecomputedElement(t *testing.T) {
	rec := &r4ExpCallbackRecorder{}
	char := &domainchar.Character{
		ID:       7,
		Name:     "hero",
		Level:    30,
		Strength: 20,
		Ee:       "0",
	}
	bonuses := domainchar.NewEquipmentStatBonuses()
	bonuses.AddFlat(domainchar.PropAttack, 100)
	spy := &r4SpyRefreshService{bonuses: bonuses, setEe: "6"}

	sendBattleCharacterProgressWithRefresh(context.Background(), rec, spy, char, 120, false, nil)

	var foundEe interface{}
	for _, call := range rec.calls {
		if call.method == "onUPP" && len(call.args) > 0 {
			if body, ok := call.args[0].(map[string]interface{}); ok {
				if ee, exists := body["ee"]; exists {
					foundEe = ee
				}
			}
		}
	}
	if foundEe != "6" {
		t.Fatalf("post-battle onUPP ee = %v, want \"6\"", foundEe)
	}
}
