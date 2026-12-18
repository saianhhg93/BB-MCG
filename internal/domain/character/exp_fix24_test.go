// Regression tests for FIX_24 GainExperience and CumulativeExpCapped level-preservation invariants.
package character

import (
	"testing"

	"github.com/google/uuid"
)

func TestGainExperience_Lv150NeverDropsLevelOrCumulativeExp(t *testing.T) {
	c := NewCharacter(uuid.New(), "Hero150", 1, 0)
	c.Level = 150
	c.Experience = 0

	lv150Cum := playerLevelCumulativeExp(150)
	if got := c.CumulativeExpCapped(); got != lv150Cum {
		t.Fatalf("initial CumulativeExpCapped = %d, want %d", got, lv150Cum)
	}

	if leveled := c.GainExperience(30000); leveled {
		t.Fatalf("expected GainExperience(30000) at Lv150 not to report level-up")
	}
	if c.Level != 150 {
		t.Fatalf("expected Level to remain 150, got %d", c.Level)
	}
	if got := c.CumulativeExpCapped(); got < lv150Cum {
		t.Fatalf("CumulativeExpCapped dropped below Lv150 floor: got %d < %d", got, lv150Cum)
	}

	if leveled := c.GainExperience(-5000); leveled {
		t.Fatalf("negative GainExperience must be a no-op")
	}
	c.Experience = -100
	if got := c.CumulativeExpCapped(); got < lv150Cum {
		t.Fatalf("negative Experience should clamp cleanly: got %d < %d", got, lv150Cum)
	}
}
