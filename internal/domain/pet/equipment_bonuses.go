// Open-sourced by BaoLT

// Pet equipment bonuses persist equipped item ids and apply their stat bonuses to the final pet sheet.
package pet

import (
	"fmt"
	"math"
	"strconv"
)

const (
	TotalPetEquipmentSlots = 8
	MaxPetEquipmentGroups  = 25
)

type EquipmentStatBonuses struct {
	Flat         map[int]int
	Percent      map[int]int
	PercentFloat map[int]float64
	Float        map[int]float64
}

func NewEquipmentStatBonuses() EquipmentStatBonuses {
	return EquipmentStatBonuses{
		Flat:         make(map[int]int),
		Percent:      make(map[int]int),
		PercentFloat: make(map[int]float64),
		Float:        make(map[int]float64),
	}
}

func (b *EquipmentStatBonuses) AddFlat(propType, value int) {
	if b == nil || propType <= 0 || value == 0 {
		return
	}
	if b.Flat == nil {
		b.Flat = make(map[int]int)
	}
	b.Flat[propType] += value
}

func (b *EquipmentStatBonuses) AddPercent(propType, value int) {
	if b == nil || propType <= 0 || value == 0 {
		return
	}
	if b.Percent == nil {
		b.Percent = make(map[int]int)
	}
	b.Percent[propType] += value
}

func (b *EquipmentStatBonuses) AddPercentFloat(propType int, value float64) {
	if b == nil || propType <= 0 || value == 0 {
		return
	}
	if b.PercentFloat == nil {
		b.PercentFloat = make(map[int]float64)
	}
	b.PercentFloat[propType] += value
}

func (b *EquipmentStatBonuses) AddFloat(propType int, value float64) {
	if b == nil || propType <= 0 || value == 0 {
		return
	}
	if b.Float == nil {
		b.Float = make(map[int]float64)
	}
	b.Float[propType] += value
}

func (b *EquipmentStatBonuses) AddFeatureFloat(rawPropID int, value float64) {
	if b == nil || rawPropID <= 0 || value == 0 {
		return
	}
	switch rawPropID {
	case 31:
		b.AddFloat(27, value)
	case 32:
		b.AddFloat(28, value)
	case 59:
		b.AddFloat(15, value)
	case 60:
		b.AddFloat(16, value)
	case 61:
		b.AddFloat(29, value)
	case 62:
		b.AddFloat(30, value)
	case 63:
		b.AddFloat(31, value)
	case 71:
		b.AddFloat(26, value)
	case 72:
		b.AddFloat(32, value)
	case 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 19, 34,
		43, 44, 45, 46, 49, 50, 52, 53, 54, 55, 56, 57, 58:
		b.AddFloat(rawPropID, value)
	}
}

func (b EquipmentStatBonuses) IsZero() bool {
	return len(b.Flat) == 0 && len(b.Percent) == 0 && len(b.PercentFloat) == 0 && len(b.Float) == 0
}

func (p *Pet) SetEquipmentBonuses(bonuses EquipmentStatBonuses) {
	p.equipmentBonuses = bonuses
}

func (p *Pet) EquipmentBonuses() EquipmentStatBonuses {
	if p == nil {
		return NewEquipmentStatBonuses()
	}
	return p.equipmentBonuses
}

func (p *Pet) applyEquipmentBonuses() {
	if p == nil || p.equipmentBonuses.IsZero() {
		return
	}
	if p.Property == nil {
		p.Property = make(map[string]interface{})
	}

	p.applyEquipmentFlatBonuses(p.equipmentBonuses.Flat)
	p.applyEquipmentFloatBonuses(p.equipmentBonuses.Float)
	p.applyEquipmentPercentBonuses(p.equipmentBonuses.Percent, p.equipmentBonuses.PercentFloat)
}

func (p *Pet) applyEquipmentFlatBonuses(flat map[int]int) {
	if len(flat) == 0 {
		return
	}

	p.MaxHP += flat[1]
	p.MaxMP += flat[2]

	p.Property["finalHp"] = p.MaxHP
	p.Property["finalMp"] = p.MaxMP
	p.Property["finalAttack"] = petCombatStatIntValue(p.Property, "finalAttack") + flat[4]
	p.Property["finalMAttack"] = petCombatStatIntValue(p.Property, "finalMAttack") + flat[5]
	p.Property["finalDefence"] = petCombatStatIntValue(p.Property, "finalDefence") + flat[6]
	p.Property["finalMDefence"] = petCombatStatIntValue(p.Property, "finalMDefence") + flat[7]
	p.Property["finalHit"] = petCombatStatIntValue(p.Property, "finalHit") + flat[8]
	p.Property["finalDodge"] = petCombatStatIntValue(p.Property, "finalDodge") + flat[9]
	p.Property["finalSpeed"] = petCombatStatIntValue(p.Property, "finalSpeed") + flat[11]
	p.Property["finalCombo"] = roundedIntValue(petStatNumberValue(p.Property["finalCombo"]) + float64(flat[12]))
	p.Property["finalCritical"] = roundedIntValue(petStatNumberValue(p.Property["finalCritical"]) + float64(flat[13]))
	p.Property["finalPraDef"] = roundedIntValue(petStatNumberValue(p.Property["finalPraDef"]) + float64(flat[14]))
	p.Property["finalReduceHurt1"] = roundedIntValue(petStatNumberValue(p.Property["finalReduceHurt1"]) + float64(flat[15]))
	p.Property["finalReduceHurt2"] = roundedIntValue(petStatNumberValue(p.Property["finalReduceHurt2"]) + float64(flat[16]))
	p.Property["finalResiDizzy"] = roundedIntValue(petStatNumberValue(p.Property["finalResiDizzy"]) + float64(flat[17]))
	p.Property["finalResiConfusion"] = roundedIntValue(petStatNumberValue(p.Property["finalResiConfusion"]) + float64(flat[18]))
	p.Property["finalResiSleep"] = roundedIntValue(petStatNumberValue(p.Property["finalResiSleep"]) + float64(flat[19]))
	p.Property["finalRebornRate"] = roundedIntValue(petStatNumberValue(p.Property["finalRebornRate"]) + float64(flat[34]))

	if expBonus := flat[25]; expBonus != 0 {
		p.Property["petBattleExpPct"] = expBonus
	} else {
		delete(p.Property, "petBattleExpPct")
	}
}

func (p *Pet) applyEquipmentFloatBonuses(float map[int]float64) {
	if len(float) == 0 {
		return
	}

	for propID, value := range float {
		key := petFloatPropertyKey(propID)
		if key == "" {
			continue
		}
		p.Property[key] = petStatNumberValue(p.Property[key]) + value
	}
}

func (p *Pet) applyEquipmentPercentBonuses(percent map[int]int, percentFloat map[int]float64) {
	if len(percent) == 0 && len(percentFloat) == 0 {
		return
	}

	pctOf := func(propID int) float64 {
		return float64(percent[propID]) + percentFloat[propID]
	}

	if pct := pctOf(1); pct != 0 {
		p.MaxHP = applyPetPctFloat(p.MaxHP, pct)
		p.Property["finalHp"] = p.MaxHP
	}
	if pct := pctOf(2); pct != 0 {
		p.MaxMP = applyPetPctFloat(p.MaxMP, pct)
		p.Property["finalMp"] = p.MaxMP
	}
	if pct := pctOf(4); pct != 0 {
		p.Property["finalAttack"] = applyPetPctFloat(petCombatStatIntValue(p.Property, "finalAttack"), pct)
	}
	if pct := pctOf(5); pct != 0 {
		p.Property["finalMAttack"] = applyPetPctFloat(petCombatStatIntValue(p.Property, "finalMAttack"), pct)
	}
	if pct := pctOf(6); pct != 0 {
		p.Property["finalDefence"] = applyPetPctFloat(petCombatStatIntValue(p.Property, "finalDefence"), pct)
	}
	if pct := pctOf(7); pct != 0 {
		p.Property["finalMDefence"] = applyPetPctFloat(petCombatStatIntValue(p.Property, "finalMDefence"), pct)
	}
	if pct := percentFloat[8]; pct != 0 {
		p.Property["finalHit"] = petStatNumberValue(p.Property["finalHit"]) * (1 + pct/100)
	}
	if pct := percentFloat[9]; pct != 0 {
		p.Property["finalDodge"] = petStatNumberValue(p.Property["finalDodge"]) * (1 + pct/100)
	}
	if pct := pctOf(11); pct != 0 {
		p.Property["finalSpeed"] = applyPetPctFloat(petCombatStatIntValue(p.Property, "finalSpeed"), pct)
	}
}

func applyPetPctFloat(base int, pct float64) int {
	return int(math.Round(float64(base) * (1.0 + pct/100.0)))
}

func petFloatPropertyKey(propID int) string {
	switch propID {
	case 8:
		return "finalHit"
	case 9:
		return "finalDodge"
	case 10:
		return "finalCounter"
	case 12:
		return "finalCombo"
	case 13:
		return "finalCritical"
	case 14:
		return "finalDefy"
	case 15, 59:
		return "finalReduceHurt1"
	case 16, 60:
		return "finalReduceHurt2"
	case 17, 43:
		return "finalResiDizzy"
	case 18, 44:
		return "finalResiConfusion"
	case 19, 45:
		return "finalResiSleep"
	case 26, 71:
		return "finalCriticalDamage"
	case 27:
		return "finalResiCritical"
	case 28:
		return "finalDebuffSuccRate"
	case 29, 61:
		return "finalResiDefy"
	case 30, 62:
		return "finalEnhPhyHurt"
	case 31, 63:
		return "finalEnhMagicHurt"
	case 32, 72:
		return "finalBreakReborn"
	case 34:
		return "finalRebornRate"
	case 46:
		return "finalResiPoison"
	case 49:
		return "finalResiLight"
	case 50:
		return "finalResiRage"
	case 52:
		return "finalConfusion"
	case 53:
		return "finalDizzy"
	case 54:
		return "finalPoison"
	case 55:
		return "finalRage"
	case 56:
		return "finalSleep"
	case 57:
		return "finalLight"
	case 58:
		return "finalDebuffResiRate"
	default:
		return ""
	}
}

func (p *Pet) EquipmentItemID(slot int) int64 {
	if slot < 1 || slot > TotalPetEquipmentSlots {
		return 0
	}
	if p == nil || p.Property == nil {
		return 0
	}

	value, ok := parsePetEquipmentValue(p.Property[petEquipmentSlotKey(slot)])
	if !ok || value <= 0 {
		return 0
	}

	return value
}

func (p *Pet) SetEquipmentItemID(slot int, itemID int64) {
	if p == nil || slot < 1 || slot > TotalPetEquipmentSlots {
		return
	}
	if p.Property == nil {
		p.Property = make(map[string]interface{})
	}
	p.Property[petEquipmentSlotKey(slot)] = itemID
}

func (p *Pet) EquipmentGroup() (int, bool) {
	if p == nil || p.Property == nil {
		return 0, false
	}
	value, ok := parsePetEquipmentGroupValue(p.Property["equipGroup"])
	if !ok || value < 0 || value >= MaxPetEquipmentGroups {
		return 0, false
	}
	return value, true
}

func (p *Pet) SetEquipmentGroup(group int) {
	if p == nil {
		return
	}
	if p.Property == nil {
		p.Property = make(map[string]interface{})
	}
	p.Property["equipGroup"] = group
}

func (p *Pet) HasEquippedItems() bool {
	for slot := 1; slot <= TotalPetEquipmentSlots; slot++ {
		if p.EquipmentItemID(slot) > 0 {
			return true
		}
	}
	return false
}

func petEquipmentSlotKey(slot int) string {
	return fmt.Sprintf("equ%d", slot)
}

func parsePetEquipmentValue(value interface{}) (int64, bool) {
	switch typed := value.(type) {
	case int:
		return int64(typed), true
	case int32:
		return int64(typed), true
	case int64:
		return typed, true
	case float32:
		return int64(typed), true
	case float64:
		return int64(typed), true
	case string:
		if typed == "" {
			return 0, false
		}
		parsed, err := strconv.ParseInt(typed, 10, 64)
		if err != nil {
			return 0, false
		}
		return parsed, true
	default:
		return 0, false
	}
}

func parsePetEquipmentGroupValue(value interface{}) (int, bool) {
	parsed, ok := parsePetEquipmentValue(value)
	if !ok {
		return 0, false
	}
	return int(parsed), true
}
