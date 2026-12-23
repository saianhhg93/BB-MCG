// FIX_42 regression: a pet with an activated attribute stone casts the empowered skill, or the base one without MP.
package combat

import (
	"testing"

	"mcgame-server/internal/domain/skill"
)

type overrideGetter struct{}

func (overrideGetter) GetSkillInfo(id int) *SkillInfo {
	cost := map[int]int{3303: 10, 60710: 70}
	return &SkillInfo{Kind: 1, Template: &skill.SkillTemplate{ID: id, MPCost: cost[id]}}
}
func (overrideGetter) GetCreatureSkillIDs(int) []int { return nil }

func TestFIX42_EmpoweredSkillCommand(t *testing.T) {
	tp := &TurnProcessor{skillGetter: overrideGetter{}}
	actor := &Participant{CurrentMP: 100, SkillOverrides: map[int]int{3303: 60710}}
	cmd := &BattleCommand{SkillID: 3303}
	if got := tp.empoweredSkillCommand(actor, cmd); got.SkillID != 60710 || cmd.SkillID != 3303 {
		t.Fatalf("cast %d (original %d), want 60710 with the command untouched", got.SkillID, cmd.SkillID)
	}
	actor.CurrentMP = 20
	if got := tp.empoweredSkillCommand(actor, cmd); got.SkillID != 3303 {
		t.Fatalf("cast %d without MP, want base 3303", got.SkillID)
	}
	if got := tp.empoweredSkillCommand(&Participant{CurrentMP: 100}, cmd); got.SkillID != 3303 {
		t.Fatalf("no stones, got %d", got.SkillID)
	}
}
