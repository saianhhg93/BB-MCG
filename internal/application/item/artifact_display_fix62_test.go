// FIX_62(A): main/sub artifacts keep column colorCode, omit preNameType, report holeNum=0, preserve t1..t10, and reject holes.
package item_test

import (
	"context"
	"testing"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

func fix62ArtifactGameData(t *testing.T) (*appitem.Service, *memrepo.Items) {
	t.Helper()
	mainArtifact := &domainitem.Item{
		ID:          296,
		CharacterID: 1,
		TemplateID:  2300,
		ItemType:    domainitem.ItemTypeEquipment,
		SlotType:    domainitem.SlotTypeEquipped,
		SlotIndex:   14,
		StackCount:  1,
		StarLevel:   13,
		ColorCode:   5,
		IsBound:     true,
		Properties: map[string]interface{}{
			"color":       3,
			"colorCode":   4,
			"preNameType": 4,
			"t1":          4802,
			"t2":          4808,
			"t3":          4867,
		},
	}
	subArtifact := &domainitem.Item{
		ID:          297,
		CharacterID: 1,
		TemplateID:  2301,
		ItemType:    domainitem.ItemTypeEquipment,
		SlotType:    domainitem.SlotTypeEquipped,
		SlotIndex:   15,
		StackCount:  1,
		ColorCode:   4,
		IsBound:     true,
		Properties: map[string]interface{}{
			"preNameType": 4,
			"t1":          4823,
		},
	}
	normalGear := &domainitem.Item{
		ID:          298,
		CharacterID: 1,
		TemplateID:  500,
		ItemType:    domainitem.ItemTypeEquipment,
		SlotType:    domainitem.SlotTypeBag,
		SlotIndex:   0,
		StackCount:  1,
		ColorCode:   5,
		IsBound:     true,
		Properties: map[string]interface{}{
			"t1": 0,
			"t2": 0,
		},
	}
	repo := memrepo.NewItems(mainArtifact, subArtifact, normalGear)
	svc := appitem.NewService(repo, zap.NewNop())
	svc.SetGameDataManager(memrepo.GameData(t, map[string][]string{
		"TBL_EQUIPT_TEMPLATE": {
			`{"id":2300,"kind":8,"type":800,"position":15,"reqLevel":50,"name":"Thần Khí Chính","mainPropNum1":1000}`,
			`{"id":2301,"kind":8,"type":801,"position":16,"reqLevel":50,"name":"Thần Khí Phụ","mainPropNum1":500}`,
			`{"id":500,"kind":1,"type":101,"position":1,"reqLevel":60,"name":"Kiếm Sắt","mainPropNum1":100}`,
		},
	}))
	return svc, repo
}

func TestFIX62A_MainArtifactDTOAndRecordContract(t *testing.T) {
	svc, repo := fix62ArtifactGameData(t)
	it, err := repo.FindByID(context.Background(), 296)
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}

	dto := svc.BuildClientItemDTO(it)
	if dto["color"] != 4 {
		t.Fatalf("dto[color] = %v, want 4", dto["color"])
	}
	if dto["colorCode"] != 5 {
		t.Fatalf("dto[colorCode] = %v, want 5", dto["colorCode"])
	}
	if _, hasPrefix := dto["preNameType"]; hasPrefix {
		t.Fatalf("dto unexpectedly has preNameType=%v", dto["preNameType"])
	}
	if dto["holeNum"] != 0 {
		t.Fatalf("dto[holeNum] = %v, want 0", dto["holeNum"])
	}
	if dto["t1"] != 4802 || dto["t2"] != 4808 || dto["t3"] != 4867 {
		t.Fatalf("dto skills = (%v,%v,%v), want (4802,4808,4867)", dto["t1"], dto["t2"], dto["t3"])
	}

	record := map[string]interface{}{
		"color":       3,
		"colorCode":   5,
		"preNameType": 4,
		"t1":          4802,
		"t2":          4808,
		"t3":          4867,
	}
	appitem.ApplyEquipmentDisplayContract(record, map[string]interface{}{"kind": 8, "mainPropNum1": 1000})
	if record["color"] != 4 || record["colorCode"] != 5 {
		t.Fatalf("record color = (%v,%v), want (4,5)", record["color"], record["colorCode"])
	}
	if _, hasPrefix := record["preNameType"]; hasPrefix {
		t.Fatalf("record unexpectedly has preNameType=%v", record["preNameType"])
	}
	if record["holeNum"] != 0 {
		t.Fatalf("record[holeNum] = %v, want 0", record["holeNum"])
	}
	if record["t1"] != 4802 || record["t2"] != 4808 || record["t3"] != 4867 {
		t.Fatalf("record skills = (%v,%v,%v), want (4802,4808,4867)", record["t1"], record["t2"], record["t3"])
	}
}

func TestFIX62A_SubArtifactAndNormalGearContracts(t *testing.T) {
	svc, repo := fix62ArtifactGameData(t)
	ctx := context.Background()

	sub, _ := repo.FindByID(ctx, 297)
	subDTO := svc.BuildClientItemDTO(sub)
	if _, hasPrefix := subDTO["preNameType"]; hasPrefix {
		t.Fatalf("sub artifact unexpectedly has preNameType=%v", subDTO["preNameType"])
	}
	if subDTO["holeNum"] != 0 {
		t.Fatalf("sub artifact holeNum = %v, want 0", subDTO["holeNum"])
	}

	gear, _ := repo.FindByID(ctx, 298)
	gearDTO := svc.BuildClientItemDTO(gear)
	if gearDTO["preNameType"] != 5 {
		t.Fatalf("normal gear preNameType = %v, want 5", gearDTO["preNameType"])
	}
	if gearDTO["holeNum"] != 2 {
		t.Fatalf("normal gear holeNum = %v, want 2", gearDTO["holeNum"])
	}
}

func TestFIX62A_HoleOperationsRejectArtifacts(t *testing.T) {
	svc, _ := fix62ArtifactGameData(t)
	ctx := context.Background()

	for _, id := range []int64{296, 297} {
		if _, err := svc.DrillEquipmentHole(ctx, 1, id); err == nil {
			t.Fatalf("DrillEquipmentHole(%d) succeeded, want error", id)
		}
		if _, err := svc.SetHoleGem(ctx, 1, id, 1, 100); err == nil {
			t.Fatalf("SetHoleGem(%d) succeeded, want error", id)
		}
		if _, err := svc.BulkSetHoleGems(ctx, 1, id, map[int]int{1: 100}); err == nil {
			t.Fatalf("BulkSetHoleGems(%d) succeeded, want error", id)
		}
	}
}
