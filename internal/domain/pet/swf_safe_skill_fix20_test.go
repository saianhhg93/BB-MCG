// Regression tests for FIX_20.4 SWFSafeSkillID consistency across ToDTO and ToDetailDTO.
package pet

import "testing"

func TestSWFSafeSkillID_ConsistentInPropertyAndDetailDTO(t *testing.T) {
	p := NewPet(1, &PetTemplate{ID: 2000, Name: "Pet"}, "Pet")
	p.Property["skill1"] = 7065
	p.Property["skill2"] = 72005

	wrapper := p.ToDTO()
	data := wrapper["data"].(map[string]interface{})
	if got := data["skill1"]; got != 7050 {
		t.Fatalf("expected root skill1 SWFSafe=7050, got %v", got)
	}
	if got := data["skill2"]; got != 7054 {
		t.Fatalf("expected root skill2 SWFSafe=7054, got %v", got)
	}
	prop := data["property"].(map[string]interface{})
	if got := prop["skill1"]; got != 7050 {
		t.Fatalf("expected property.skill1 SWFSafe=7050, got %v", got)
	}
	if got := prop["skill2"]; got != 7054 {
		t.Fatalf("expected property.skill2 SWFSafe=7054, got %v", got)
	}

	detail := p.ToDetailDTO()
	skills := detail["skills"].([]map[string]interface{})
	for _, s := range skills {
		if sid, ok := s["id"].(int); ok && sid > 7056 {
			t.Fatalf("expected ToDetailDTO skill id SWF-safe (<=7056), got %d", sid)
		}
	}
}
