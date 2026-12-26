// Updated in FIX_74 B: tests gamedata skill visual effect mapping via effectmap and DB overrides.
package combat

import (
	"testing"

	domaincombat "mcgame-server/internal/domain/combat"
	gamedatamodels "mcgame-server/internal/gamedata/models"
)

func TestBuildSkillInfoFromGamedata_PassesThroughEffectIDs(t *testing.T) {
	tpl := &gamedatamodels.SkillTemplate{
		ID:          12345,
		Name:        "Test",
		Type:        float64(gamedataTypeMagic),
		FrontEffID:  1111111111111,
		AttackEffID: 2222222222222,
		SkillEffID:  3333333333333,
		BulletID:    4444444444444,
	}
	info := buildSkillInfoFromGamedata(tpl)
	if info.Template.FrontEffID != 1111111111111 {
		t.Fatalf("FrontEffID = %d, want 1111111111111", info.Template.FrontEffID)
	}
	if info.Template.AttackEffID != 2222222222222 {
		t.Fatalf("AttackEffID = %d, want 2222222222222", info.Template.AttackEffID)
	}
	if info.Template.SkillEffID != 3333333333333 {
		t.Fatalf("SkillEffID = %d, want 3333333333333", info.Template.SkillEffID)
	}
	if info.Template.BulletID != 4444444444444 {
		t.Fatalf("BulletID = %d, want 4444444444444", info.Template.BulletID)
	}
}

func TestBuildSkillInfoFromGamedata_UsesEffectMapByTypeAndCodeName(t *testing.T) {
	normal := &gamedatamodels.SkillTemplate{
		ID:         1001,
		CodeName:   "SKILL200043",
		Type:       float64(gamedataTypeClose),
		TargetType: 4,
		TargetNum:  1,
	}
	if got := buildSkillInfoFromGamedata(normal).Template.SkillEffID; got != domaincombat.DefaultImpactEffectID {
		t.Fatalf("normal attack SkillEffID = %d, want %d", got, domaincombat.DefaultImpactEffectID)
	}

	magic := &gamedatamodels.SkillTemplate{
		ID:         12345,
		Name:       "Test",
		Type:       float64(gamedataTypeMagic),
		TargetType: 4,
		TargetNum:  1,
		SkillEffID: 0,
	}
	if got := buildSkillInfoFromGamedata(magic).Template.SkillEffID; got != 2080130000313 {
		t.Fatalf("magic SkillEffID = %d, want 2080130000313", got)
	}

	buff := &gamedatamodels.SkillTemplate{
		ID:         12346,
		Type:       float64(gamedataTypeStateAdd),
		TargetType: 8,
		TargetNum:  1,
		SkillEffID: 0,
	}
	if got := buildSkillInfoFromGamedata(buff).Template.SkillEffID; got != 2080130000417 {
		t.Fatalf("state-add ally SkillEffID = %d, want 2080130000417", got)
	}
}
