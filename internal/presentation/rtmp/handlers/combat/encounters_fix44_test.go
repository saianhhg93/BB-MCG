// FIX_44 tests of the constant encounter book (buff 314) and of the full enemy field book (buff 1365).
package combat

import (
	"context"
	"testing"

	domainbuff "mcgame-server/internal/domain/buff"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/infrastructure/rtmp"
)

func encounterWith(t *testing.T, buffIDs ...int) *combatdomain.Battle {
	t.Helper()
	h, _, conn := setupCombatCBHandler(t, 0)
	lister := &stubCombatBuffLister{}
	for _, id := range buffIDs {
		lister.buffs = append(lister.buffs, &domainbuff.Buff{CharacterID: 77, BuffID: id})
	}
	h.SetBuffService(lister)
	ctx := &rtmp.RPCContext{Context: context.Background(), CharacterID: "77", Connection: conn}
	h.runRandomEncounterCheck(ctx, &domainchar.Character{ID: 77, Level: 10, MapID: 3}, 77, 120, 240)
	battle, _ := h.combatService.GetPlayerBattle(77)
	return battle
}

func enemiesOf(battle *combatdomain.Battle) int {
	n := 0
	for _, p := range battle.Participants {
		if p.Side == combatdomain.SideEnemy {
			n++
		}
	}
	return n
}

func TestFix44_ConstantEncounterAlwaysFights(t *testing.T) {
	for i := 0; i < 40; i++ {
		if encounterWith(t, domainbuff.ConstantEncounterID) == nil {
			t.Fatal("no battle although the constant encounter buff is active")
		}
	}
	if encounterWith(t, domainbuff.ConstantEncounterID, noEncounterBuffID) == nil {
		t.Fatal("the book must win over the repel buff")
	}
}

func TestFix44_FullFieldFillsTenSlots(t *testing.T) {
	battle := encounterWith(t, domainbuff.ConstantEncounterID, domainbuff.FullEnemyFieldBuffID)
	if battle == nil {
		t.Fatal("no battle")
	}
	slots := make(map[int]bool)
	for _, p := range battle.Participants {
		if p.Side == combatdomain.SideEnemy {
			slots[p.Position] = true
		}
	}
	if enemiesOf(battle) != 10 || len(slots) != 10 {
		t.Fatalf("%d enemies on %d slots, want 10", enemiesOf(battle), len(slots))
	}
	if plain := encounterWith(t, domainbuff.ConstantEncounterID); enemiesOf(plain) >= 10 {
		t.Fatalf("%d enemies without the full field book", enemiesOf(plain))
	}
}
