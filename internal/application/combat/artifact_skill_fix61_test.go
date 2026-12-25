// FIX_61 adapter test: every one of the 54 active artifact skill IDs gets a hardcoded ArtifactSkillProfile and never
// falls back to resolveBuffStatusEffect keyword guessing.
package combat

import (
	"fmt"
	"testing"

	domaincombat "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

func TestFIX61_All54ArtifactSkillsUseHardcodedProfile(t *testing.T) {
	var skillRows []string
	var buffRows []string
	seenBuffs := map[int]bool{}
	for id, def := range artifactDefs {
		buffID := -1
		if def.buff != nil {
			buffID = def.buff.ID
			if !seenBuffs[buffID] {
				seenBuffs[buffID] = true
				buffRows = append(buffRows, fmt.Sprintf(`{"id":%d,"name":%q}`, buffID, def.buff.Name))
			}
		}
		skillRows = append(skillRows, fmt.Sprintf(`{"id":%d,"name":"skill_%d","use_env":5,"kind":1,"type":6,"use_sp":50,"buff_id":%d,"buff_rate":95,"buff_round":2}`, id, id, buffID))
	}
	if len(skillRows) != 54 {
		t.Fatalf("artifactDefs count = %d, want 54", len(skillRows))
	}
	data := memrepo.GameData(t, map[string][]string{
		models.TableSkill: skillRows,
		models.TableBuff:  buffRows,
	})
	adapter := NewGamedataSkillAdapter(data)
	for id := range artifactDefs {
		info := adapter.GetSkillInfo(id)
		if info == nil || info.Artifact == nil {
			t.Fatalf("skill %d missing Artifact profile", id)
		}
		if info.BuffEffect != domaincombat.StatusNormal {
			t.Fatalf("skill %d BuffEffect = %d, want StatusNormal", id, info.BuffEffect)
		}
	}
	empty := gamedata.NewManager(nil, zap.NewNop())
	if got := NewGamedataSkillAdapter(empty).GetSkillInfo(4811); got != nil {
		t.Fatalf("expected nil for unseeded manager, got %+v", got)
	}
}
