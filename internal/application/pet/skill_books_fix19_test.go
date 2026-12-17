// Regression test verifying active skills (kind != 2) never add permanent stats to pets.
package pet

import (
	"encoding/json"
	"testing"

	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func TestSyncPetSkillBonuses_SkipsActiveDebuffSkills(t *testing.T) {
	mgr := gamedata.NewManager(nil, zap.NewNop())
	load := func(table string, rows ...string) {
		t.Helper()
		raws := make([]json.RawMessage, 0, len(rows))
		for _, r := range rows {
			raws = append(raws, json.RawMessage(r))
		}
		if err := mgr.GetCache().LoadTable(table, raws); err != nil {
			t.Fatalf("LoadTable(%s): %v", table, err)
		}
	}

	load(models.TableSkill,
		`{"id":3610,"name":"Minh Nguyệt","kind":1,"type":7,"buff_id":9901}`,
		`{"id":5527,"name":"Bị Động HP","kind":2,"type":6,"buff_id":9902}`,
	)
	load(models.TableBuff,
		`{"id":9901,"percent_flag":1,"prop1":1,"prop_num1":-50}`,
		`{"id":9902,"percent_flag":1,"prop1":1,"prop_num1":20}`,
	)

	svc := NewService(nil, zap.NewNop())
	svc.SetGameDataManager(mgr)

	baseline := &domainpet.Pet{
		ID:          1,
		CharacterID: 1,
		TemplateID:  1001,
		Level:       10,
		Property:    map[string]interface{}{},
	}
	svc.syncPetSkillBonuses(baseline)
	baseline.RecalculateStats()

	p := &domainpet.Pet{
		ID:          2,
		CharacterID: 1,
		TemplateID:  1001,
		Level:       10,
		Property: map[string]interface{}{
			"skill1": 3610,
			"skill2": 5527,
		},
	}
	svc.syncPetSkillBonuses(p)
	p.RecalculateStats()
	wantHP := baseline.MaxHP * 120 / 100
	if p.MaxHP != wantHP {
		t.Fatalf("MaxHP = %d, want %d (passive +20%% only, active debuff 3610 skipped)", p.MaxHP, wantHP)
	}
}
