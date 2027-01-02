// FIX_33 Bugs 3 & 7 tests verifying MagicCrystal, ExplorerMedal cumulative, Medal bag/100, MysteryTreasure, and DecoRune bonuses.
package statfeature

import (
	"encoding/json"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func TestFIX33_StatFeatureAuditFixes(t *testing.T) {
	mgr := gamedata.NewManager(nil, zap.NewNop())
	em1, _ := json.Marshal(models.ExplorerMedalTemplate{ID: 1, PropType1: 1, PropNum1: 100})
	em2, _ := json.Marshal(models.ExplorerMedalTemplate{ID: 2, PropType1: 2, PropNum1: 50})
	_ = mgr.GetCache().LoadTable(models.TableExplorerMedal, []json.RawMessage{em1, em2})

	md, _ := json.Marshal(models.MedalTemplate{ID: 501, Sid: 2001, PropType: 2, PropVal: 500})
	_ = mgr.GetCache().LoadTable(models.TableMedal, []json.RawMessage{md})

	mt, _ := json.Marshal(models.MystreTemplate{ID: 701, PropType: 1, PropNum: 200, Per: 0})
	_ = mgr.GetCache().LoadTable(models.TableMystre, []json.RawMessage{mt})

	dr, _ := json.Marshal(models.DecoRuneTemplate{ID: 801, Kind: 1, Type: 1, PropType: 2, PropNum: 30, Per: 0})
	_ = mgr.GetCache().LoadTable(models.TableDecoRune, []json.RawMessage{dr})

	svc := NewService(nil, zap.NewNop())
	svc.SetGameDataManager(mgr)
	bonuses := domainchar.NewEquipmentStatBonuses()

	applyMagicCrystalBonus(&bonuses, map[string]interface{}{
		"crystals": []interface{}{
			map[string]interface{}{"index": 7, "a": 1, "lv": 1, "l": 50, "s": 0},
		},
	})
	if bonuses.FinalAdds[13] <= 0 {
		t.Fatalf("expected MagicCrystal slot 7 to add FinalAdds[13], got %+v", bonuses.FinalAdds)
	}

	svc.applyExplorerMedalBonus(&bonuses, map[string]interface{}{"id": 2})
	if bonuses.Flat[1001] < 100 || bonuses.Flat[1002] < 50 {
		t.Fatalf("expected cumulative ExplorerMedal lv1+lv2 bonuses, got Flat=%+v", bonuses.Flat)
	}

	svc.applyMedalBonus(&bonuses, map[string]interface{}{
		"bag": map[string]interface{}{
			"2001": map[string]interface{}{"i": 2001, "t": 501, "n": 1},
		},
	})
	if bonuses.Flat[1002] < 55 {
		t.Fatalf("expected Medal bag[2001] 500/100=5 added to Flat[1002], got %+v", bonuses.Flat)
	}

	svc.applyMysteryTreasureBonus(&bonuses, map[string]interface{}{
		"mysBook": map[string]interface{}{
			"1": map[string]interface{}{"701": 1},
		},
	})
	if bonuses.Flat[1001] < 300 {
		t.Fatalf("expected MysteryTreasure 200 added to Flat[1001], got %+v", bonuses.Flat)
	}

	svc.applyDecoCharacterBonus(&bonuses, map[string]interface{}{
		"1": map[string]interface{}{
			"r1": 801, "activeFlag": `{"r":[1,1,0,0,0,0,0,0,0,0,0,0,0,0,0,0],"s":{}}`,
		},
	})
	if bonuses.Flat[1002] < 85 {
		t.Fatalf("expected DecoRune 801 (+30) added to Flat[1002], got %+v", bonuses.Flat)
	}
}
