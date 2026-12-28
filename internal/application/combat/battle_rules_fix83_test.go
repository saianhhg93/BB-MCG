// FIX_83: a battle rule that makes the players stronger for one battle and leaves the enemies as they are.
package combat

import (
	"testing"

	"mcgame-server/internal/domain/combat"
)

func TestFix83_PlayerBoost(t *testing.T) {
	battle := &combat.Battle{BossCtx: &combat.BossContext{Rules: &combat.BattleRules{PlayerBoostPct: 20}}}
	for id, side := range map[string]combat.Side{"hero": combat.SidePlayer, "pet": combat.SidePlayer, "beast": combat.SideEnemy} {
		p := combat.NewParticipant(id, id, side, side == combat.SideEnemy)
		p.Attack, p.MagicAttack, p.Defense, p.MagicDefense, p.Speed, p.MaxHP, p.CurrentHP = 100, 200, 300, 400, 50, 1000, 500
		battle.Participants = append(battle.Participants, p)
	}
	applyBattleRules(battle)
	for _, p := range battle.Participants {
		got := [7]int{p.Attack, p.MagicAttack, p.Defense, p.MagicDefense, p.Speed, p.MaxHP, p.CurrentHP}
		want := [7]int{120, 240, 360, 480, 60, 1200, 600}
		if p.ID == "beast" {
			want = [7]int{100, 200, 300, 400, 50, 1000, 500}
		}
		if got != want {
			t.Fatalf("%s: %v, want %v", p.ID, got, want)
		}
	}
}
