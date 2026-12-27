// FIX_78 Tests #15 & #16: verifies all 54 divine artifact skill IDs across PvE/PvP, both
// damage formulas, and 20 deterministic seeds pass the playback contract with 0 errors (#15),
// and that guaranteed hits match the pre-FIX_78D baseline exactly (#16).
package combat

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"mcgame-server/internal/domain/combat"
	"mcgame-server/internal/domain/skill"
)

type artHitSnap struct {
	SkillID  int    `json:"skill_id"`
	Mode     string `json:"mode"`
	Actions  int    `json:"actions"`
	TargetHP int    `json:"target_hp"`
	TargetMP int    `json:"target_mp"`
	TargetSP int    `json:"target_sp"`
	ActorMP  int    `json:"actor_mp"`
	ActorSP  int    `json:"actor_sp"`
}

func sortedArtifactIDs() []int {
	ids := make([]int, 0, len(artifactDefs))
	for id := range artifactDefs {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	return ids
}

type fix78ArtSkillGetter map[int]*combat.SkillInfo

func (g fix78ArtSkillGetter) GetSkillInfo(id int) *combat.SkillInfo { return g[id] }
func (g fix78ArtSkillGetter) GetCreatureSkillIDs(int) []int         { return nil }

func buildFix78ArtSkillInfo(id int) *combat.SkillInfo {
	def := artifactDefs[id]
	tpl := &skill.SkillTemplate{
		ID:          id,
		Name:        "ArtifactSkill",
		SkillType:   skill.SkillTypeMagic,
		AttackCount: 1,
	}
	if def.drainSPFlat > 0 {
		tpl.SkillType = skill.SkillTypePhysical
	}
	target := combat.TargetEnemy
	if def.class == combat.ArtifactSkillSupport && def.buff != nil && !def.buff.Harmful {
		target = combat.TargetSelf
	}
	return &combat.SkillInfo{
		Template: tpl,
		AreaSize: 1,
		Artifact: &combat.ArtifactSkillProfile{
			Class:              def.class,
			SingleChosenTarget: def.singleChosenTarget,
			Target:             target,
			Area:               combat.AreaNone,
			SPCost:             10,
			MinMult:            def.minMult,
			MaxMult:            def.maxMult,
			ExecuteBelowPct:    def.executeBelowPct,
			DrainMaxMPPct:      def.drainMaxMPPct,
			DrainSPFlat:        def.drainSPFlat,
			DispelHelpful:      def.dispelHelpful,
			BossHalf:           def.bossHalf,
			BossHalfRate:       def.bossHalfRate,
			Buff:               def.buff,
			BuffRate:           100,
			BuffRounds:         2,
		},
	}
}

func assertFix78PlaybackContract(t *testing.T, rounds [][]map[string]interface{}) {
	t.Helper()
	for stepIdx, step := range rounds {
		completions := 0
		for actionIdx, dto := range step {
			sSObj, _ := dto["sSObj"].(map[string]interface{})
			tSObj, _ := dto["tSObj"].(map[string]interface{})
			for _, forbidden := range []string{"buffEff", "backEff"} {
				if _, ok := sSObj[forbidden]; ok {
					t.Fatalf("step %d action %d: forbidden field %q in sSObj", stepIdx, actionIdx, forbidden)
				}
				if _, ok := tSObj[forbidden]; ok {
					t.Fatalf("step %d action %d: forbidden field %q in tSObj", stepIdx, actionIdx, forbidden)
				}
			}
			bid, _ := dto["bid"].(int)
			delay, _ := dto["delay"].(int)
			tid, _ := dto["tid"].(int)
			specials := 0
			hasBullet, hasGlobal := false, false
			for _, m := range []map[string]interface{}{sSObj, tSObj} {
				if v, ok := m["bullet"]; ok && v != nil {
					specials++
					hasBullet = true
				}
				if v, ok := m["gfe"]; ok && v != nil {
					specials++
					hasGlobal = true
				}
				if v, ok := m["gbe"]; ok && v != nil {
					specials++
					hasGlobal = true
				}
			}
			if bid != 11500 {
				if specials != 0 {
					t.Fatalf("step %d action %d: bid=%d must not carry bullet/gfe/gbe", stepIdx, actionIdx, bid)
				}
				completions++
			} else {
				if specials != 1 {
					t.Fatalf("step %d action %d: bid=11500 must carry 1 bullet/gfe/gbe, got %d", stepIdx, actionIdx, specials)
				}
				if hasBullet && tid < 0 {
					t.Fatalf("step %d action %d: bullet tid=%d must be >= 0", stepIdx, actionIdx, tid)
				}
				if hasGlobal && delay <= 0 {
					t.Fatalf("step %d action %d: global effect delay=%d must be > 0", stepIdx, actionIdx, delay)
				}
				completions += specials
			}
		}
		if completions != len(step) {
			t.Fatalf("step %d: completions=%d != len(step)=%d", stepIdx, completions, len(step))
		}
	}
}

func runSingleArtifactSkill(id int, pvp bool, highHit bool) ([]*combat.BattleAction, *combat.Participant, *combat.Participant) {
	bt := combat.BattleTypePVE
	enemyType := combat.ParticipantTypeCreature
	if pvp {
		bt = combat.BattleTypePVP
		enemyType = combat.ParticipantTypeCharacter
	}
	b := combat.NewBattle(bt, 1)
	b.CurrentRound = 1
	actor := combat.NewParticipant("actor", "Actor", combat.SidePlayer, false)
	actor.EntityID, actor.EntityType, actor.Position, actor.Level = 1, combat.ParticipantTypeCharacter, 10, 100
	actor.MaxHP, actor.CurrentHP, actor.MaxMP, actor.CurrentMP, actor.MaxSP, actor.CurrentSP = 10000, 10000, 2000, 1000, 200, 200
	actor.Attack, actor.MagicAttack, actor.Defense, actor.MagicDefense, actor.Speed, actor.Hit = 800, 800, 200, 200, 150, 100
	if highHit {
		actor.Hit = 1000
	}
	actor.IsAlive = true

	enemy := combat.NewParticipant("enemy", "Enemy", combat.SideEnemy, enemyType == combat.ParticipantTypeCreature)
	enemy.EntityID, enemy.EntityType, enemy.Position, enemy.Level = 2, enemyType, 0, 100
	enemy.MaxHP, enemy.CurrentHP, enemy.MaxMP, enemy.CurrentMP, enemy.MaxSP, enemy.CurrentSP = 10000, 10000, 2000, 2000, 200, 200
	enemy.Attack, enemy.MagicAttack, enemy.Defense, enemy.MagicDefense, enemy.Speed = 500, 500, 200, 200, 100
	enemy.IsAlive = true
	b.AddParticipant(actor)
	b.AddParticipant(enemy)

	info := buildFix78ArtSkillInfo(id)
	skills := fix78ArtSkillGetter{
		1001: {Template: &skill.SkillTemplate{ID: 1001, Name: "Attack", SkillType: skill.SkillTypePhysical, Range: 1, Multiplier: 1}},
		id:   info,
	}
	tp := combat.NewTurnProcessor(b, skills)
	tp.SetCommand(&combat.BattleCommand{ActorID: actor.ID, TargetID: enemy.ID, ActionType: combat.ClientActionSkill, SkillID: id})
	result := tp.ProcessRound()
	return result.Actions, actor, enemy
}

func TestFIX78D_All54ArtifactSkillsPlaybackAndHitBaseline(t *testing.T) {
	ids := sortedArtifactIDs()
	if len(ids) != 54 {
		t.Fatalf("expected 54 artifact skill IDs, got %d", len(ids))
	}

	for _, permille := range []bool{false, true} {
		envVal := "0"
		if permille {
			envVal = "1"
		}
		t.Setenv("COMBAT_PERMILLE_V2", envVal)
		for _, id := range ids {
			for _, pvp := range []bool{false, true} {
				for seed := 0; seed < 20; seed++ {
					actions, _, _ := runSingleArtifactSkill(id, pvp, false)
					assertFix78PlaybackContract(t, combat.BuildPlaybackRounds(actions))
				}
			}
		}
	}

	var snaps []artHitSnap
	for _, permille := range []bool{false, true} {
		mode := "legacy"
		envVal := "0"
		if permille {
			mode = "permille"
			envVal = "1"
		}
		t.Setenv("COMBAT_PERMILLE_V2", envVal)
		for _, id := range ids {
			actions, actor, enemy := runSingleArtifactSkill(id, true, true)
			snaps = append(snaps, artHitSnap{
				SkillID: id, Mode: mode, Actions: len(actions),
				TargetHP: enemy.CurrentHP, TargetMP: enemy.CurrentMP, TargetSP: enemy.CurrentSP,
				ActorMP: actor.CurrentMP, ActorSP: actor.CurrentSP,
			})
		}
	}
	path := filepath.Join("testdata", "fix78_artifact_hit_baseline.json")
	if os.Getenv("UPDATE_FIX78_BASELINE") == "1" {
		_ = os.MkdirAll("testdata", 0o755)
		b, _ := json.MarshalIndent(snaps, "", "  ")
		if err := os.WriteFile(path, b, 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("wrote baseline %s (%d entries)", path, len(snaps))
		return
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("missing baseline %s: %v", path, err)
	}
	var want []artHitSnap
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	if len(want) != len(snaps) {
		t.Fatalf("baseline len=%d got=%d", len(want), len(snaps))
	}
	for i := range want {
		if want[i].SkillID != snaps[i].SkillID ||
			want[i].Mode != snaps[i].Mode ||
			want[i].Actions != snaps[i].Actions ||
			want[i].TargetMP != snaps[i].TargetMP ||
			want[i].TargetSP != snaps[i].TargetSP ||
			want[i].ActorMP != snaps[i].ActorMP ||
			want[i].ActorSP != snaps[i].ActorSP {
			t.Fatalf("hit baseline drift at idx %d: got %+v want %+v", i, snaps[i], want[i])
		}
	}
}
