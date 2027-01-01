// Red-first FIX_115 Track C review round 1 tests covering R2 rawProperties, R3 update_item, and default sends.
package adminhttp

import (
	"net/http"
	"testing"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
)

func addR1Feathers(srv *Server) {
	tplProv := srv.templateProvider.(*expiryTestTemplateProvider)
	tplProv.items[6001] = &models.ItemTemplateTemplate{ID: 6001, Name: "Lông Vũ Đỏ", Kind: 14, Type: 1401, Color: 3, I1: 1, N1: 10}
	tplProv.items[6002] = &models.ItemTemplateTemplate{ID: 6002, Name: "Lông Vũ Trùng Stat", Kind: 14, Type: 1402, Color: 3, I1: 1, N1: 20}
	tplProv.items[6003] = &models.ItemTemplateTemplate{ID: 6003, Name: "Lông Vũ Thường", Kind: 14, Type: 1401, Color: 3, I1: 2, N1: 15}
	tplProv.items[6004] = &models.ItemTemplateTemplate{ID: 6004, Name: "Lông Vũ Công Thức", Kind: 14, Type: 1400, Color: 0}
}

func r1NumEq(a, b interface{}) bool {
	ai, aok := parseStrictPropInt(a)
	bi, bok := parseStrictPropInt(b)
	if aok && bok {
		return ai == bi
	}
	return a == b
}

func TestFix115R1_R2RawPropertiesRejectedWithoutDBWrites(t *testing.T) {
	cases := []struct {
		name string
		body map[string]interface{}
	}{
		{
			name: "rawHoleNum99",
			body: map[string]interface{}{
				"playerId": 101, "itemId": 1001, "templateTableId": 19, "count": 1,
				"options": map[string]interface{}{"rawProperties": map[string]interface{}{"holeNum": 99}},
			},
		},
		{
			name: "wingRawHoleNum20",
			body: map[string]interface{}{
				"playerId": 101, "itemId": 3001, "templateTableId": 19, "count": 1,
				"options": map[string]interface{}{"color": 4, "rawProperties": map[string]interface{}{"holeNum": 20}},
			},
		},
		{
			name: "rawMissingGem999999",
			body: map[string]interface{}{
				"playerId": 101, "itemId": 1001, "templateTableId": 19, "count": 1,
				"options": map[string]interface{}{"rawProperties": map[string]interface{}{"t1": 999999}},
			},
		},
		{
			name: "rawPotionInGemSlot",
			body: map[string]interface{}{
				"playerId": 101, "itemId": 1001, "templateTableId": 19, "count": 1,
				"options": map[string]interface{}{"rawProperties": map[string]interface{}{"t1": 5003}},
			},
		},
		{
			name: "rawBindMainPropNum1_999",
			body: map[string]interface{}{
				"playerId": 101, "itemId": 1001, "templateTableId": 19, "count": 1,
				"options": map[string]interface{}{"rawProperties": map[string]interface{}{"bindMainPropNum1": 999}},
			},
		},
		{
			name: "rawColorNeg7",
			body: map[string]interface{}{
				"playerId": 101, "itemId": 1001, "templateTableId": 19, "count": 1,
				"options": map[string]interface{}{"rawProperties": map[string]interface{}{"color": -7}},
			},
		},
		{
			name: "wingRawColorCode5",
			body: map[string]interface{}{
				"playerId": 101, "itemId": 3001, "templateTableId": 19, "count": 1,
				"options": map[string]interface{}{"rawProperties": map[string]interface{}{"colorCode": 5}},
			},
		},
		{
			name: "colorConflictWithRawColorCode",
			body: map[string]interface{}{
				"playerId": 101, "itemId": 1001, "templateTableId": 19, "count": 1,
				"options": map[string]interface{}{"color": 2, "rawProperties": map[string]interface{}{"colorCode": 5}},
			},
		},
		{
			name: "starConflictWithRawUpgradeNum",
			body: map[string]interface{}{
				"playerId": 101, "itemId": 1001, "templateTableId": 19, "count": 1,
				"options": map[string]interface{}{"strengthenLevel": 2, "rawProperties": map[string]interface{}{"upgradeNum": 7}},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv, repo := newFix115TestServer(nil)
			rec := postSendItemJSON(srv, tc.body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("%s: expected 400, got %d body=%s", tc.name, rec.Code, rec.Body.String())
			}
			if repo.createCount != 0 || repo.updateStack != 0 {
				t.Fatalf("%s: expected 0 DB writes, got create=%d updateStack=%d", tc.name, repo.createCount, repo.updateStack)
			}
		})
	}
}

func TestFix115R1_R2RawColorCodeAndUpgradeNumSync(t *testing.T) {
	srv, repo := newFix115TestServer(nil)
	rec := postSendItemJSON(srv, map[string]interface{}{
		"playerId": 101, "itemId": 1001, "templateTableId": 19, "count": 1,
		"options": map[string]interface{}{"rawProperties": map[string]interface{}{"colorCode": 4}},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	got := repo.items[0]
	if got.ColorCode != 4 || got.Properties["colorCode"] != 4 || got.Properties["color"] != 3 {
		t.Fatalf("expected synced colorCode=4 color=3, got ColorCode=%d props=%v", got.ColorCode, got.Properties)
	}

	rec2 := postSendItemJSON(srv, map[string]interface{}{
		"playerId": 101, "itemId": 1001, "templateTableId": 19, "count": 1,
		"options": map[string]interface{}{"rawProperties": map[string]interface{}{"upgradeNum": 7}},
	})
	if rec2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec2.Code, rec2.Body.String())
	}
	got2 := repo.items[1]
	if got2.StarLevel != 7 || got2.Properties["upgradeNum"] != 7 {
		t.Fatalf("expected synced starLevel=7 upgradeNum=7, got StarLevel=%d props=%v", got2.StarLevel, got2.Properties)
	}
}

func TestFix115R1_R3ReloadCurrentWithQualityAndLegacyKey(t *testing.T) {
	for _, replace := range []bool{false, true} {
		name := "merge"
		if replace {
			name = "replace"
		}
		t.Run(name, func(t *testing.T) {
			srv, repo := newFix115TestServer(nil)
			it := domainitem.NewItem(101, 1001, domainitem.ItemTypeEquipment, domainitem.SlotTypeBag, 0)
			it.ID = 10
			it.ColorCode = 3
			it.StarLevel = 2
			it.Properties = map[string]interface{}{
				"quality":         15,
				"colorCode":       3,
				"color":           2,
				"preNameType":     3,
				"holeNum":         2,
				"t1":              0,
				"t2":              0,
				"customLegacyKey": "keep",
			}
			repo.items = append(repo.items, it)

			rec := postUpdateItemJSON(srv, map[string]interface{}{
				"instanceId":        10,
				"replaceProperties": replace,
				"properties": map[string]interface{}{
					"quality":         15,
					"colorCode":       3,
					"color":           2,
					"preNameType":     3,
					"holeNum":         2,
					"t1":              0,
					"t2":              0,
					"customLegacyKey": "keep",
				},
			})
			if rec.Code != http.StatusOK {
				t.Fatalf("%s: expected 200, got %d body=%s", name, rec.Code, rec.Body.String())
			}
			saved := repo.items[0]
			if !r1NumEq(saved.Properties["quality"], 15) || saved.Properties["customLegacyKey"] != "keep" {
				t.Fatalf("%s: lost keys after update: %v", name, saved.Properties)
			}
		})
	}
}

func TestFix115R1_R3ChangedInvalidFieldsRejected(t *testing.T) {
	cases := []struct {
		name       string
		templateID int
		payload    map[string]interface{}
	}{
		{"badSoul", 1001, map[string]interface{}{"instanceId": 50, "properties": map[string]interface{}{"activeProp": 77, "activePropNum": 900}}},
		{"badHoleAndGem", 1001, map[string]interface{}{"instanceId": 50, "properties": map[string]interface{}{"holeNum": 99, "t1": 999999}}},
		{"badMaker", 1001, map[string]interface{}{"instanceId": 50, "properties": map[string]interface{}{"maker": "<b>x</b>"}}},
		{"badBindMain", 1001, map[string]interface{}{"instanceId": 50, "properties": map[string]interface{}{"bindMainPropNum1": 999}}},
		{"wingColorCode5", 3001, map[string]interface{}{"instanceId": 50, "properties": map[string]interface{}{"colorCode": 5}}},
		{"wingTopColorCode5", 3001, map[string]interface{}{"instanceId": 50, "colorCode": 5}},
		{"fashionElement3", 4001, map[string]interface{}{"instanceId": 50, "properties": map[string]interface{}{"element": 3}}},
		{"starConflict", 1001, map[string]interface{}{"instanceId": 50, "starLevel": 2, "properties": map[string]interface{}{"upgradeNum": 7}}},
		{"colorConflict", 1001, map[string]interface{}{"instanceId": 50, "colorCode": 3, "properties": map[string]interface{}{"colorCode": 5}}},
		{"enchant9999", 1001, map[string]interface{}{"instanceId": 50, "enchantLevel": 9999}},
		{"durabilityNeg5", 1001, map[string]interface{}{"instanceId": 50, "durability": -5}},
		{"durabilityOverMax", 1001, map[string]interface{}{"instanceId": 50, "durability": 200, "maxDurability": 100}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv, repo := newFix115TestServer(nil)
			d, md := 50, 100
			it := domainitem.NewItem(101, tc.templateID, domainitem.ItemTypeEquipment, domainitem.SlotTypeBag, 0)
			it.ID = 50
			it.ColorCode = 3
			it.StarLevel = 2
			it.Durability = &d
			it.MaxDurability = &md
			it.Properties = map[string]interface{}{"colorCode": 3, "color": 2, "upgradeNum": 2, "holeNum": 2, "t1": 0, "t2": 0}
			repo.items = append(repo.items, it)

			rec := postUpdateItemJSON(srv, tc.payload)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("%s: expected 400, got %d body=%s", tc.name, rec.Code, rec.Body.String())
			}
			if repo.updateCount != 0 {
				t.Fatalf("%s: expected 0 updates, got %d", tc.name, repo.updateCount)
			}
		})
	}
}

func TestFix115R1_R3SyncWithoutTopLevelField(t *testing.T) {
	srv, repo := newFix115TestServer(nil)
	it := domainitem.NewItem(101, 1001, domainitem.ItemTypeEquipment, domainitem.SlotTypeBag, 0)
	it.ID = 60
	it.ColorCode = 3
	it.StarLevel = 2
	it.Properties = map[string]interface{}{"colorCode": 3, "color": 2, "upgradeNum": 2}
	repo.items = append(repo.items, it)

	rec := postUpdateItemJSON(srv, map[string]interface{}{
		"instanceId": 60,
		"properties": map[string]interface{}{"upgradeNum": 7},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	if repo.items[0].StarLevel != 7 || repo.items[0].Properties["upgradeNum"] != 7 {
		t.Fatalf("expected synced StarLevel=7 upgradeNum=7, got %d %v", repo.items[0].StarLevel, repo.items[0].Properties["upgradeNum"])
	}

	rec2 := postUpdateItemJSON(srv, map[string]interface{}{
		"instanceId": 60,
		"properties": map[string]interface{}{"colorCode": 5},
	})
	if rec2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec2.Code, rec2.Body.String())
	}
	if repo.items[0].ColorCode != 5 || repo.items[0].Properties["colorCode"] != 5 || repo.items[0].Properties["color"] != 4 {
		t.Fatalf("expected synced ColorCode=5 color=4, got %d %v", repo.items[0].ColorCode, repo.items[0].Properties)
	}
}

func TestFix115R1_R3LegacyOutOfRangeEditOnlyMaker(t *testing.T) {
	srv, repo := newFix115TestServer(nil)
	it := domainitem.NewItem(101, 1001, domainitem.ItemTypeEquipment, domainitem.SlotTypeBag, 0)
	it.ID = 70
	it.ColorCode = 3
	it.Properties = map[string]interface{}{
		"holeNum":       99,
		"activeProp":    77,
		"activePropNum": 900,
		"quality":       25,
	}
	repo.items = append(repo.items, it)

	rec := postUpdateItemJSON(srv, map[string]interface{}{
		"instanceId": 70,
		"properties": map[string]interface{}{"maker": "GM"},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for maker-only edit, got %d body=%s", rec.Code, rec.Body.String())
	}
	if repo.items[0].Properties["maker"] != "GM" || !r1NumEq(repo.items[0].Properties["holeNum"], 99) {
		t.Fatalf("unexpected saved props: %v", repo.items[0].Properties)
	}

	rec2 := postUpdateItemJSON(srv, map[string]interface{}{
		"instanceId": 70,
		"properties": map[string]interface{}{
			"holeNum":       99,
			"activeProp":    77,
			"activePropNum": 900,
			"quality":       25,
			"maker":         "GM2",
		},
	})
	if rec2.Code != http.StatusOK {
		t.Fatalf("expected 200 for full reload with maker change, got %d body=%s", rec2.Code, rec2.Body.String())
	}
	if repo.items[0].Properties["maker"] != "GM2" {
		t.Fatalf("expected maker=GM2, got %v", repo.items[0].Properties["maker"])
	}
}

func TestFix115R1_DefaultSendsUnchanged(t *testing.T) {
	cases := []struct {
		name      string
		itemID    int
		tableID   int
		wantColor int
		wantProp  interface{}
	}{
		{"equip", 1001, 19, 3, 2},
		{"wing", 3001, 19, 4, 4},
		{"artifact", 1003, 19, 4, 3},
		{"material", 5001, 29, 0, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv, repo := newFix115TestServer(nil)
			rec := postSendItemJSON(srv, map[string]interface{}{
				"playerId": 101, "itemId": tc.itemID, "templateTableId": tc.tableID, "count": 1,
			})
			if rec.Code != http.StatusOK {
				t.Fatalf("%s: expected 200, got %d body=%s", tc.name, rec.Code, rec.Body.String())
			}
			got := repo.items[0]
			if got.ColorCode != tc.wantColor || got.Properties["color"] != tc.wantProp {
				t.Fatalf("%s: got ColorCode=%d color=%v want %d/%v", tc.name, got.ColorCode, got.Properties["color"], tc.wantColor, tc.wantProp)
			}
		})
	}
}
