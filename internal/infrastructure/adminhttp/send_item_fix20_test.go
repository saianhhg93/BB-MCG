// Regression tests verifying adminhttp send-item aligns with display_contract.go across all 6 equipment fields.
package adminhttp

import (
	"testing"

	"mcgame-server/internal/domain/item"
	domainmw "mcgame-server/internal/domain/magicweapon"
)

func intOpt(v int) *int {
	return &v
}

func TestBuildAdminSendItemInstance_MatchesDisplayContract(t *testing.T) {
	tpl := &adminSendItemTemplate{
		ItemID:   2001,
		ItemType: item.ItemTypeEquipment,
		Kind:     2,
		HoleNum:  2,
	}
	opts := &adminSendItemOptions{StrengthenLevel: intOpt(5)}
	inst := buildAdminSendItemInstance(1, 0, 1, tpl, opts, false, 3, "GM")

	if inst.StarLevel != 5 || inst.EnchantLevel != 5 {
		t.Fatalf("expected StarLevel=5 EnchantLevel=5, got star=%d enchant=%d", inst.StarLevel, inst.EnchantLevel)
	}
	if inst.Properties["t1"] != 0 || inst.Properties["t2"] != 0 || inst.Properties["t3"] != -1 || inst.Properties["t10"] != -1 {
		t.Fatalf("unexpected socket initialization: t1=%v t2=%v t3=%v t10=%v",
			inst.Properties["t1"], inst.Properties["t2"], inst.Properties["t3"], inst.Properties["t10"])
	}
	if inst.Properties["color"] != item.EquipmentDisplayColorFromColorCode(3) || inst.Properties["colorCode"] != 3 {
		t.Fatalf("unexpected color=%v colorCode=%v", inst.Properties["color"], inst.Properties["colorCode"])
	}
	if inst.Properties["tid"] != 2001 {
		t.Fatalf("expected int tid 2001, got %T(%v)", inst.Properties["tid"], inst.Properties["tid"])
	}

	wingTpl := &adminSendItemTemplate{ItemID: 3001, ItemType: item.ItemTypeEquipment, Kind: 13, HoleNum: 3}
	wing := buildAdminSendItemInstance(1, 0, 1, wingTpl, opts, false, 2, "GM")
	if wing.Properties["t1"] != -1 || wing.Properties["holeNum"] != 3 {
		t.Fatalf("wing should preserve holeNum=3 without auto-drilling t1: t1=%v holeNum=%v",
			wing.Properties["t1"], wing.Properties["holeNum"])
	}

	mwTpl := &adminSendItemTemplate{ItemID: 4001, ItemType: item.ItemTypeEquipment, Kind: domainmw.ItemKind}
	mw := buildAdminSendItemInstance(1, 0, 1, mwTpl, opts, false, 4, "GM")
	if mw.Properties["q"] != 5 {
		t.Fatalf("expected magic weapon q=5, got %v", mw.Properties["q"])
	}
	if _, hasPre := mw.Properties["preNameType"]; hasPre {
		t.Fatalf("magic weapon should omit preNameType, got %v", mw.Properties["preNameType"])
	}
}
