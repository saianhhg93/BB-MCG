// Unit tests verifying endPlayback emits type=1 only for StarInstance victories and type=0 otherwise.
package battle

import (
	"testing"

	"mcgame-server/internal/domain/combat"
)

func TestEndPlaybackStarInstanceType(t *testing.T) {
	star := &combat.Battle{BattleType: combat.BattleTypeStarInstance}
	winMarker := endPlaybackForBattle(star, 1)[0]
	if winMarker["end"] != true || winMarker["type"] != 1 || winMarker["result"] != 1 {
		t.Fatalf("star win marker = %#v, want end=true type=1 result=1", winMarker)
	}
	lossMarker := endPlaybackForBattle(star, 0)[0]
	if lossMarker["type"] != 0 || lossMarker["result"] != 0 {
		t.Fatalf("star loss marker = %#v, want type=0 result=0", lossMarker)
	}
	normal := &combat.Battle{BattleType: combat.BattleTypePVE}
	normalWin := endPlaybackForBattle(normal, 1)[0]
	if normalWin["type"] != 0 || normalWin["result"] != 1 {
		t.Fatalf("normal win marker = %#v, want type=0 result=1", normalWin)
	}
}
