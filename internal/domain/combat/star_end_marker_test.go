// Unit tests for Battle.EndMarkerType across StarInstance, normal, and nil battles.
package combat

import "testing"

func TestBattleEndMarkerType(t *testing.T) {
	var nilBattle *Battle
	if got := nilBattle.EndMarkerType(1); got != 0 {
		t.Fatalf("nil battle win = %d, want 0", got)
	}
	starBattle := &Battle{BattleType: BattleTypeStarInstance}
	if got := starBattle.EndMarkerType(1); got != 1 {
		t.Fatalf("star win = %d, want 1", got)
	}
	if got := starBattle.EndMarkerType(0); got != 0 {
		t.Fatalf("star loss = %d, want 0", got)
	}
	if got := starBattle.EndMarkerType(2); got != 0 {
		t.Fatalf("star flee = %d, want 0", got)
	}
	normalBattle := &Battle{BattleType: BattleTypePVE}
	if got := normalBattle.EndMarkerType(1); got != 0 {
		t.Fatalf("normal win = %d, want 0", got)
	}
}
