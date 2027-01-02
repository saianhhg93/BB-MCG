// Deep copy helper for Pet entities so cached snapshots cannot be mutated unsafely by callers.
package pet

import "time"

func (p *Pet) Clone() *Pet {
	if p == nil {
		return nil
	}
	copied := *p
	copied.Property = clonePetAnyMap(p.Property)
	copied.CreatureData = clonePetAnyMap(p.CreatureData)
	copied.SoulInfo = clonePetAnyMap(p.SoulInfo)
	copied.skillBonuses = clonePetSkillBonuses(p.skillBonuses)
	copied.equipmentBonuses = clonePetEquipmentBonuses(p.equipmentBonuses)
	copied.stoneSkills = p.StoneSkills()
	copied.equipSkills = p.EquipSkills()
	return &copied
}

func clonePetSkillBonuses(src SkillStatBonuses) SkillStatBonuses {
	dst := NewSkillStatBonuses()
	for k, v := range src.Scaled {
		dst.Scaled[k] = v
	}
	for k, v := range src.Direct {
		dst.Direct[k] = v
	}
	return dst
}

func clonePetEquipmentBonuses(src EquipmentStatBonuses) EquipmentStatBonuses {
	dst := NewEquipmentStatBonuses()
	for k, v := range src.Flat {
		dst.Flat[k] = v
	}
	for k, v := range src.FlatFloat {
		dst.FlatFloat[k] = v
	}
	for k, v := range src.Percent {
		dst.Percent[k] = v
	}
	for k, v := range src.PercentFloat {
		dst.PercentFloat[k] = v
	}
	for k, v := range src.Float {
		dst.Float[k] = v
	}
	return dst
}

func clonePetAnyMap(src map[string]interface{}) map[string]interface{} {
	if src == nil {
		return nil
	}
	dst := make(map[string]interface{}, len(src))
	for k, v := range src {
		dst[k] = clonePetAnyValue(v)
	}
	return dst
}

func clonePetAnyValue(v interface{}) interface{} {
	switch typed := v.(type) {
	case map[string]interface{}:
		return clonePetAnyMap(typed)
	case []interface{}:
		out := make([]interface{}, len(typed))
		for i, elem := range typed {
			out[i] = clonePetAnyValue(elem)
		}
		return out
	case []int:
		return append([]int(nil), typed...)
	case []string:
		return append([]string(nil), typed...)
	case time.Time:
		return typed
	default:
		return v
	}
}
