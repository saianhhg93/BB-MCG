// FIX_82 round card: only battles with a card carry the extra onBattleStart fields.
package combat

import (
	"testing"

	combatdomain "mcgame-server/internal/domain/combat"
)

func TestRoundCardOnlyForBattlesThatHaveOne(t *testing.T) {
	plain := combatdomain.NewBattle(combatdomain.BattleTypePVE, 1)
	if data := withBattleCard(plain, map[string]interface{}{}); len(data) != 0 {
		t.Fatalf("plain battle got %v", data)
	}
	b := combatdomain.NewBattle(combatdomain.BattleTypePVE, 626)
	b.BossCtx = &combatdomain.BossContext{Rules: &combatdomain.BattleRules{
		MaxRounds: 20, WinFrom: 3, WinTo: 6, Card: &combatdomain.BattleCard{Type: 41, Stage: 2, Floor: 6},
	}}
	data := withBattleCard(b, map[string]interface{}{})
	for key, want := range map[string]int{"type": 41, "stage": 2, "floor": 6, "maxRound": 6, "from": 3, "to": 6} {
		if data[key] != want {
			t.Fatalf("%s = %v, want %d", key, data[key], want)
		}
	}
}
