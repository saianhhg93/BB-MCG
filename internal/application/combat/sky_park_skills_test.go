// FIX_111-4: every Sky Park skill read from rows of the database does what its text says.
package combat

import (
	"encoding/json"
	"os"
	"testing"

	"mcgame-server/internal/domain/combat"
	"mcgame-server/internal/gamedata"

	"go.uber.org/zap"
)

func TestSkyParkSkillRows(t *testing.T) {
	raw, err := os.ReadFile("../skypark/testdata/gamedata.json")
	if err != nil {
		t.Fatal(err)
	}
	var tables map[string][]json.RawMessage
	if err := json.Unmarshal(raw, &tables); err != nil {
		t.Fatal(err)
	}
	gd := gamedata.NewManager(nil, zap.NewNop())
	for name, rows := range tables {
		if err := gd.GetCache().LoadTable(name, rows); err != nil {
			t.Fatal(err)
		}
	}
	skills := NewGamedataSkillAdapter(gd)
	for id, want := range map[int]float64{71055: 0.7, 71056: 0.3, 71057: 0.5, 71058: 0.5, 71059: 0.7, 71061: 1.6, 71062: 1, 71068: 0.1, 71069: 100, 71071: 0.7, 71073: 0.5, 71074: 1.6, 71077: 1.6} {
		if got := skills.GetSkillInfo(id).Template.Multiplier; got != want {
			t.Errorf("skill %d multiplies by %v, want %v", id, got, want)
		}
	}
	for _, id := range []int{71062, 71071, 71078} {
		if spec := skills.GetSkillInfo(id).CreatureDebuff; spec == nil || spec.Status != combat.StatusPoison || spec.TickCurHPPct != -20 || spec.TickMaxHPPct != 0 {
			t.Errorf("skill %d poisons with %+v", id, spec)
		}
	}
	if spec := skills.GetSkillInfo(71065).CreatureDebuff; spec == nil || len(spec.Props) != 1 || spec.Props[0].Value != -34 {
		t.Errorf("71065 weakens with %+v", spec)
	}
	for _, id := range []int{71056, 71059, 71068, 71075} {
		if got := skills.GetSkillInfo(id); got.BuffEffect != combat.StatusDizzy || got.BuffDuration != 2 {
			t.Errorf("skill %d must hold for 2 rounds, got %v %d", id, got.BuffEffect, got.BuffDuration)
		}
	}
	if got := skills.GetSkillInfo(71066); got.HealMaxHPPct != 30 || got.CombatTarget != combat.TargetSelf {
		t.Errorf("71066 heals %+v", got)
	}
}
