package pet

import "testing"

func TestSWFSafeSkillIDAndToDTOMapping(t *testing.T) {
	if got := SWFSafeSkillID(7065); got != 7050 {
		t.Fatalf("SWFSafeSkillID(7065) = %d, want 7050", got)
	}
	if got := SWFSafeSkillID(7074); got != 7054 {
		t.Fatalf("SWFSafeSkillID(7074) = %d, want 7054", got)
	}
	if got := SWFSafeSkillID(7050); got != 7050 {
		t.Fatalf("SWFSafeSkillID(7050) = %d, want 7050", got)
	}

	p := NewPet(1, &PetTemplate{ID: 2331, Name: "Kim Lan Tinh Trạch"}, "Kim Lan Tinh Trạch")
	p.Property["skill1"] = 7065
	p.Property["skill2"] = 7074
	dto := p.ToDTO()
	dataMap, ok := dto["data"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected ToDTO().data to be map[string]interface{}")
	}
	if got := dataMap["skill1"]; got != 7050 {
		t.Fatalf("ToDTO().data[skill1] = %v, want 7050", got)
	}
	if got := dataMap["skill2"]; got != 7054 {
		t.Fatalf("ToDTO().data[skill2] = %v, want 7054", got)
	}
	if _, ok := dto["pi"].(map[string]interface{}); !ok {
		t.Fatalf("expected top-level ToDTO().pi map for Flash/H5 unpacking, got %T", dto["pi"])
	}
	topSoul, ok := dto["soulInfo"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected top-level ToDTO().soulInfo map for Flash/H5 unpacking, got %T", dto["soulInfo"])
	}
	if _, hasData := topSoul["data"].(map[string]interface{}); !hasData {
		t.Fatalf("expected top-level soulInfo.data map, got %T", topSoul["data"])
	}
	if _, hasOpen1 := topSoul["openNum"]; !hasOpen1 {
		t.Fatalf("expected top-level soulInfo.openNum key")
	}
	if _, hasOpen2 := topSoul["openNum2"]; !hasOpen2 {
		t.Fatalf("expected top-level soulInfo.openNum2 key")
	}

	p.SoulInfo = map[string]interface{}{"openNum": 2}
	dtoPop := p.ToDTO()
	popSoul := dtoPop["soulInfo"].(map[string]interface{})
	if popSoul["data"] == nil || popSoul["openNum"] != 2 || popSoul["openNum2"] == nil {
		t.Fatalf("expected normalized populated top-level soulInfo, got %+v", popSoul)
	}
}
