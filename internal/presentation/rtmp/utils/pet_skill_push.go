// Pushes the pet's skill slots as the client must show them: gear-enhanced skills replace their base skill, and the
// Flash client gets ids its own skill table knows.
package utils

import (
	"fmt"

	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/infrastructure/rtmp"
)

func PetSkillWireID(conn *rtmp.Connection, p *domainpet.Pet, skillID int) int {
	if skillID <= 0 {
		return skillID
	}
	effective := p.EffectiveSkillID(skillID)
	if conn != nil && conn.IsWebSocket() {
		return effective
	}
	return domainpet.SWFSafeSkillID(effective)
}

func SendPetSkillSlots(conn *rtmp.Connection, p *domainpet.Pet, changedEquipSlot int) {
	if conn == nil || p == nil || !domainpet.EnhancesSkills(changedEquipSlot) {
		return
	}
	for _, skill := range p.LearnedSkillSlots() {
		_ = conn.SendCallback("onUpdatePet", float64(p.ID), fmt.Sprintf("skill%d", skill.Slot), float64(PetSkillWireID(conn, p, skill.ID)))
	}
}
