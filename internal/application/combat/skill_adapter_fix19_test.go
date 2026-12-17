// Regression tests for skill multiplier regex, passive filtering, and buff status resolution.
package combat

import (
	"encoding/json"
	"testing"

	domcombat "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/gamedata"
	gamedatamodels "mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func TestSkillAdapter_Fix19MultiplierPassiveAndBuffResolution(t *testing.T) {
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

	load(gamedatamodels.TableSkill,
		`{"id":1726,"name":"Xuyên Phá","type":1,"kind":1,"dex_skill":-1,"description":"Tấn công xuyên phòng ngự x2 lên mục tiêu"}`,
		`{"id":6001,"name":"Bí Thuật","type":3,"kind":1,"dex_skill":-1,"description":"Sát thương gây ra là 165% lực tấn công"}`,
		`{"id":6002,"name":"Bị Động","type":1,"kind":2,"dex_skill":100,"description":"Tăng 10% công"}`,
		`{"id":6003,"name":"Hàn Băng Chú","type":6,"kind":1,"buff_id":2400,"buff_rate":100,"buff_round":2,"description":"Gây đóng băng mục tiêu"}`,
	)
	load(gamedatamodels.TableBuff,
		`{"id":2400,"name":"Đóng Băng","description":"Đóng băng trong 2 lượt"}`,
	)
	load(gamedatamodels.TableCreatureSkill,
		`{"id":1,"cid":500,"sid":6001}`,
		`{"id":2,"cid":500,"sid":6002}`,
	)

	adapter := NewGamedataSkillAdapter(mgr)

	if got := adapter.GetSkillInfo(1726).Template.Multiplier; got != 1.0 {
		t.Fatalf("skill 1726 (xuyên phòng ngự x2) multiplier = %v, want 1.0", got)
	}
	if got := adapter.GetSkillInfo(6001).Template.Multiplier; got != 1.65 {
		t.Fatalf("skill 6001 (là 165%%) multiplier = %v, want 1.65", got)
	}
	if got := adapter.GetSkillInfo(6003).BuffEffect; got != domcombat.StatusIce {
		t.Fatalf("skill 6003 buff effect = %v, want StatusIce", got)
	}
	ids := adapter.GetCreatureSkillIDs(500)
	if len(ids) != 1 || ids[0] != 6001 {
		t.Fatalf("GetCreatureSkillIDs(500) = %v, want [6001] (passive 6002 filtered)", ids)
	}
}
