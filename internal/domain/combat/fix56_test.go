// FIX_56: artifact passives inside a battle: SP every turn up to the maximum, and physical or magic hits blocked by chance.
package combat

import (
	"testing"

	"mcgame-server/internal/domain/skill"
)

func TestFIX56_SPComesBackEveryTurn(t *testing.T) {
	b, player, _, _ := fix45Battle()
	player.MaxSP, player.CurrentSP, player.TurnSP = 100, 90, 7
	tp := NewTurnProcessor(b, nil)
	for _, want := range []int{97, 100} {
		actions, able := tp.beginActorTurn(player)
		if !able || player.CurrentSP != want || len(actions) != 1 || actions[0].SourceState["rSp"] != want {
			t.Fatalf("sp %d actions %d, want %d shown as rSp", player.CurrentSP, len(actions), want)
		}
		assertPlayable(t, actions)
	}
	if actions, _ := tp.beginActorTurn(player); len(actions) != 0 {
		t.Fatalf("full SP still shows %d actions", len(actions))
	}
}

func TestFIX56_BlockStopsOnlyItsOwnKindOfHit(t *testing.T) {
	b, player, _, enemy := fix45Battle()
	tp := NewTurnProcessor(b, nil)
	physical, magic := &skill.SkillTemplate{SkillType: skill.SkillTypePhysical}, &skill.SkillTemplate{SkillType: skill.SkillTypeMagic}
	player.BlockPhysicalPct = 100
	if a, c := tp.buffedDamage(enemy, player, physical, 50), tp.buffedDamage(enemy, player, magic, 50); a != 0 || c != 50 {
		t.Fatalf("Chiến Phách: physical %d magic %d, want 0 and 50", a, c)
	}
	player.BlockPhysicalPct, player.BlockMagicPct = 0, 100
	if a, c := tp.buffedDamage(enemy, player, nil, 50), tp.buffedDamage(enemy, player, magic, 50); a != 50 || c != 0 {
		t.Fatalf("Ảo Linh: physical %d magic %d, want 50 and 0", a, c)
	}
	player.BlockMagicPct = 7
	blocked := 0
	for i := 0; i < 20000; i++ {
		if tp.buffedDamage(enemy, player, magic, 50) == 0 {
			blocked++
		}
	}
	if blocked < 1100 || blocked > 1700 {
		t.Fatalf("7%% blocked %d of 20000 hits", blocked)
	}
}
