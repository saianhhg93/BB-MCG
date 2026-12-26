// FIX_74 Step 1 invariance test: ensures BuildPlaybackRounds produces byte-identical output for
// sequences that contain neither bullets nor global effects compared to the pre-FIX_74 baseline.
package combat

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	domainskill "mcgame-server/internal/domain/skill"
)

type fix74BaselineCase struct {
	Name   string                     `json:"name"`
	Rounds [][]map[string]interface{} `json:"rounds"`
}

func buildFix74NoEffectBaselineCases() []fix74BaselineCase {
	meleeNormal := []*BattleAction{
		{Round: 1, ActorID: "1", ActorPosition: 10, TargetID: "2", TargetPosition: 0, ActionType: ActionTypeTurnTo},
		{Round: 1, ActorID: "1", ActorPosition: 10, TargetID: "2", TargetPosition: 0, ActionType: ActionTypeMoveToTarget},
		{Round: 1, ActorID: "1", ActorPosition: 10, TargetID: "2", TargetPosition: 0, ActionType: ActionTypeAttack, SkillID: 1001, Damage: 100, TargetNewHP: 400, TargetDisplayHP: 400, HasDisplayHP: true, AttackEffID: 2080130010008},
		{Round: 1, ActorID: "2", ActorPosition: 0, TargetID: "1", TargetPosition: 10, ActionType: ActionTypeHurt},
		{Round: 1, ActorID: "2", ActorPosition: 0, TargetID: "2", TargetPosition: 0, ActionType: ActionTypeIdle},
		{Round: 1, ActorID: "1", ActorPosition: 10, TargetID: "1", TargetPosition: 10, ActionType: ActionTypeBack},
		{Round: 1, ActorID: "1", ActorPosition: 10, TargetID: "1", TargetPosition: 10, ActionType: ActionTypeTurnBack},
	}

	singleMagic := []*BattleAction{
		{Round: 1, ActorID: "1", ActorPosition: 10, TargetID: "2", TargetPosition: 0, ActionType: ActionTypeSkill, BehaviorID: 7, SkillID: 3001, SkillType: domainskill.SkillTypeMagic, SkillName: "Fireball", ActorNewMP: 90, FrontEffID: 3004001, SkillEffID: 3001002, Damage: 150, TargetNewHP: 350, TargetDisplayHP: 350, HasDisplayHP: true},
		{Round: 1, ActorID: "2", ActorPosition: 0, TargetID: "1", TargetPosition: 10, ActionType: ActionTypeHurt},
		{Round: 1, ActorID: "2", ActorPosition: 0, TargetID: "2", TargetPosition: 0, ActionType: ActionTypeIdle},
		{Round: 1, ActorID: "1", ActorPosition: 10, TargetID: "1", TargetPosition: 10, ActionType: ActionTypeTurnBack},
	}

	aoe3 := []*BattleAction{
		{Round: 1, ActorID: "1", ActorPosition: 10, TargetID: "2", TargetPosition: 0, ActionType: ActionTypeSkill, BehaviorID: 7, SkillID: 4001, SkillType: domainskill.SkillTypeMagic, SkillName: "Wave", ActorNewMP: 70, SkillEffID: 3001002, Damage: 100, TargetNewHP: 400, TargetDisplayHP: 400, HasDisplayHP: true},
		{Round: 1, ActorID: "2", ActorPosition: 0, TargetID: "1", TargetPosition: 10, ActionType: ActionTypeHurt},
		{Round: 1, ActorID: "2", ActorPosition: 0, TargetID: "2", TargetPosition: 0, ActionType: ActionTypeIdle},
		{Round: 1, ActorID: "1", ActorPosition: 10, TargetID: "3", TargetPosition: 2, ActionType: ActionTypeSkill, BehaviorID: 7, SkillID: 4001, SkillType: domainskill.SkillTypeMagic, SkillName: "Wave", ActorNewMP: 70, SkillEffID: 3001002, Damage: 110, TargetNewHP: 390, TargetDisplayHP: 390, HasDisplayHP: true},
		{Round: 1, ActorID: "3", ActorPosition: 2, TargetID: "1", TargetPosition: 10, ActionType: ActionTypeHurt},
		{Round: 1, ActorID: "3", ActorPosition: 2, TargetID: "3", TargetPosition: 2, ActionType: ActionTypeIdle},
		{Round: 1, ActorID: "1", ActorPosition: 10, TargetID: "4", TargetPosition: 4, ActionType: ActionTypeSkill, BehaviorID: 7, SkillID: 4001, SkillType: domainskill.SkillTypeMagic, SkillName: "Wave", ActorNewMP: 70, SkillEffID: 3001002, Damage: 90, TargetNewHP: 410, TargetDisplayHP: 410, HasDisplayHP: true},
		{Round: 1, ActorID: "4", ActorPosition: 4, TargetID: "1", TargetPosition: 10, ActionType: ActionTypeHurt},
		{Round: 1, ActorID: "4", ActorPosition: 4, TargetID: "4", TargetPosition: 4, ActionType: ActionTypeDie, IsNPC: true},
		{Round: 1, ActorID: "1", ActorPosition: 10, TargetID: "1", TargetPosition: 10, ActionType: ActionTypeTurnBack},
	}

	heal := []*BattleAction{
		{Round: 1, ActorID: "1", ActorPosition: 10, TargetID: "1", TargetPosition: 10, ActionType: ActionTypeSkill, SkillID: 1004, SkillType: domainskill.SkillTypeHeal, SkillName: "Heal", ActorNewMP: 70, Damage: -80, TargetNewHP: 480},
		{Round: 1, ActorID: "1", ActorPosition: 10, TargetID: "1", TargetPosition: 10, ActionType: ActionTypeTurnBack},
	}

	buff := []*BattleAction{
		{Round: 1, ActorID: "1", ActorPosition: 10, TargetID: "1", TargetPosition: 10, ActionType: ActionTypeSkill, SkillID: 5001, SkillType: domainskill.SkillTypeBuff, SkillName: "Shield", ActorNewMP: 85, Damage: 0, TargetNewHP: 400},
		{Round: 1, ActorID: "1", ActorPosition: 10, TargetID: "1", TargetPosition: 10, ActionType: ActionTypeIdle, SourceState: map[string]interface{}{"buffAdd": map[string]interface{}{"id": 10}}},
		{Round: 1, ActorID: "1", ActorPosition: 10, TargetID: "1", TargetPosition: 10, ActionType: ActionTypeTurnBack},
	}

	defended := []*BattleAction{
		{Round: 1, ActorID: "1", ActorPosition: 10, TargetID: "2", TargetPosition: 0, ActionType: ActionTypeSkill, BehaviorID: 7, SkillID: 3001, SkillType: domainskill.SkillTypeMagic, SkillName: "Bolt", ActorNewMP: 90, Damage: 50, TargetNewHP: 450, TargetDisplayHP: 450, HasDisplayHP: true},
		{Round: 1, ActorID: "2", ActorPosition: 0, TargetID: "1", TargetPosition: 10, ActionType: ActionTypeDefended},
		{Round: 1, ActorID: "2", ActorPosition: 0, TargetID: "2", TargetPosition: 0, ActionType: ActionTypeIdle},
		{Round: 1, ActorID: "1", ActorPosition: 10, TargetID: "1", TargetPosition: 10, ActionType: ActionTypeTurnBack},
	}

	miss := []*BattleAction{
		{Round: 1, ActorID: "1", ActorPosition: 10, TargetID: "2", TargetPosition: 0, ActionType: ActionTypeSkill, BehaviorID: 7, SkillID: 3001, SkillType: domainskill.SkillTypeMagic, SkillName: "Bolt", ActorNewMP: 90, IsMiss: true},
		{Round: 1, ActorID: "1", ActorPosition: 10, TargetID: "1", TargetPosition: 10, ActionType: ActionTypeTurnBack},
	}

	killComboCounter := []*BattleAction{
		{Round: 1, ActorID: "1", ActorPosition: 10, TargetID: "2", TargetPosition: 0, ActionType: ActionTypeAttack, SkillID: 1001, Damage: 120, TargetNewHP: 380, TargetDisplayHP: 380, HasDisplayHP: true, AttackEffID: 2080130010008},
		{Round: 1, ActorID: "2", ActorPosition: 0, TargetID: "1", TargetPosition: 10, ActionType: ActionTypeHurt},
		{Round: 1, ActorID: "2", ActorPosition: 0, TargetID: "2", TargetPosition: 0, ActionType: ActionTypeIdle},
		{Round: 1, ActorID: "1", ActorPosition: 10, TargetID: "2", TargetPosition: 0, ActionType: ActionTypeAttack, SkillID: 1001, Damage: 72, TargetNewHP: 308, TargetDisplayHP: 308, HasDisplayHP: true, AttackEffID: 2080130010008},
		{Round: 1, ActorID: "2", ActorPosition: 0, TargetID: "1", TargetPosition: 10, ActionType: ActionTypeHurt},
		{Round: 1, ActorID: "2", ActorPosition: 0, TargetID: "2", TargetPosition: 0, ActionType: ActionTypeIdle},
		{Round: 1, ActorID: "2", ActorPosition: 0, TargetID: "1", TargetPosition: 10, ActionType: ActionTypeTurnTo},
		{Round: 1, ActorID: "2", ActorPosition: 0, TargetID: "1", TargetPosition: 10, ActionType: ActionTypeMoveToTarget},
		{Round: 1, ActorID: "2", ActorPosition: 0, TargetID: "1", TargetPosition: 10, ActionType: ActionTypeAttack, SkillID: 1001, Damage: 60, TargetNewHP: 440, TargetDisplayHP: 440, HasDisplayHP: true, AttackEffID: 2080130010008},
		{Round: 1, ActorID: "1", ActorPosition: 10, TargetID: "2", TargetPosition: 0, ActionType: ActionTypeHurt},
		{Round: 1, ActorID: "1", ActorPosition: 10, TargetID: "1", TargetPosition: 10, ActionType: ActionTypeIdle},
		{Round: 1, ActorID: "2", ActorPosition: 0, TargetID: "2", TargetPosition: 0, ActionType: ActionTypeBack},
		{Round: 1, ActorID: "2", ActorPosition: 0, TargetID: "2", TargetPosition: 0, ActionType: ActionTypeTurnBack},
	}

	return []fix74BaselineCase{
		{Name: "melee_normal", Rounds: BuildPlaybackRounds(meleeNormal)},
		{Name: "single_magic", Rounds: BuildPlaybackRounds(singleMagic)},
		{Name: "aoe_3_targets_with_kill", Rounds: BuildPlaybackRounds(aoe3)},
		{Name: "heal", Rounds: BuildPlaybackRounds(heal)},
		{Name: "buff", Rounds: BuildPlaybackRounds(buff)},
		{Name: "defended", Rounds: BuildPlaybackRounds(defended)},
		{Name: "miss", Rounds: BuildPlaybackRounds(miss)},
		{Name: "combo_and_counter", Rounds: BuildPlaybackRounds(killComboCounter)},
	}
}

func TestFIX74_PlaybackInvarianceNoBulletNoGlobal(t *testing.T) {
	cases := buildFix74NoEffectBaselineCases()
	got, err := json.MarshalIndent(cases, "", "  ")
	if err != nil {
		t.Fatalf("marshal cases: %v", err)
	}
	got = append(got, '\n')

	fixturePath := filepath.Join("testdata", "fix74_playback_invariance_baseline.json")
	want, err := os.ReadFile(fixturePath)
	if err != nil {
		t.Fatalf("read baseline: %v", err)
	}
	if !bytes.Equal(bytes.ReplaceAll(got, []byte("\r\n"), []byte("\n")), bytes.ReplaceAll(want, []byte("\r\n"), []byte("\n"))) {
		t.Fatalf("BuildPlaybackRounds output changed for no-bullet/no-gfe cases:\n--- GOT ---\n%s\n--- WANT ---\n%s", got, want)
	}
}
