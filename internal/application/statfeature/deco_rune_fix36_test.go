package statfeature

import (
	"encoding/json"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func TestDecoHoleAndRuneBonus_Fix36(t *testing.T) {
	mgr := gamedata.NewManager(nil, zap.NewNop())
	holeJSON, _ := json.Marshal(map[string]interface{}{
		"id": 5, "level": 1, "next_id": 6, "position": 1, "per": 0,
		"prop_type1": 1, "prop_num1": 27,
		"prop_type2": 4, "prop_num2": 7,
	})
	runeChaJSON, _ := json.Marshal(map[string]interface{}{
		"id": 100, "kind": 1, "type": 4, "per": 0, "prop_type": 4, "prop_num": 50,
	})
	runePetJSON, _ := json.Marshal(map[string]interface{}{
		"id": 200, "kind": 2, "type": 1, "per": 0, "prop_type": 1, "prop_num": 999,
	})
	if err := mgr.GetCache().LoadTable(models.TableDecoHole, []json.RawMessage{holeJSON}); err != nil {
		t.Fatalf("load deco_hole: %v", err)
	}
	if err := mgr.GetCache().LoadTable(models.TableDecoRune, []json.RawMessage{runeChaJSON, runePetJSON}); err != nil {
		t.Fatalf("load deco_rune: %v", err)
	}

	svc := NewService(nil, zap.NewNop())
	svc.SetGameDataManager(mgr)

	state := map[string]interface{}{
		"positions": map[string]interface{}{
			"1": map[string]interface{}{
				"hid":        float64(5),
				"r1":         float64(100),
				"r2":         float64(200),
				"activeFlag": `{"r":[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],"s":{}}`,
			},
		},
	}

	charBonuses := domainchar.NewEquipmentStatBonuses()
	svc.applyDecoRuneBonus(&charBonuses, state)
	if charBonuses.Flat[1001] != 27 {
		t.Fatalf("expected deco hole HP=27 (no pet rune leak), got %+v", charBonuses.Flat)
	}
	if charBonuses.Flat[1004] != 57 {
		t.Fatalf("expected deco hole + char rune Attack=57, got %+v", charBonuses.Flat)
	}

	petBonuses := domainpet.NewEquipmentStatBonuses()
	svc.applyCharDecoPetRuneBonuses(&petBonuses, state)
	if petBonuses.Flat[1] != 999 {
		t.Fatalf("expected pet rune (kind=2, id=200) to boost pet HP bonus=999, got %+v", petBonuses.Flat)
	}
}
