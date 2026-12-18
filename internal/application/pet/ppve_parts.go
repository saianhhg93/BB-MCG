// Open-sourced by BaoLT

// Pet PVE carve part normalization (FIX_26). The Flash PetPVESystem and the H5
// port both index ppveData.p["s"+partIndex] for partIndex 0..7 and read icon slots
// 0..5 inside each part; a missing part triggers the PET_PVE_PANEL[13] data-error
// alert. normalizePPVEParts returns a fresh map that always contains s0..s7 with
// icon keys "0".."5" (carve id or 0) while preserving any stored carve ids, whether
// the part was persisted as an object or a legacy array.
package pet

import "strconv"

const (
	ppvePartCount = 8
	ppveIconCount = 6
)

func normalizePPVEParts(p map[string]interface{}) map[string]interface{} {
	out := make(map[string]interface{}, ppvePartCount)
	for partIdx := 0; partIdx < ppvePartCount; partIdx++ {
		key := "s" + strconv.Itoa(partIdx)
		out[key] = normalizePPVEPart(p[key])
	}
	return out
}

func normalizePPVEPart(raw interface{}) map[string]interface{} {
	part := make(map[string]interface{}, ppveIconCount)
	for iconIdx := 0; iconIdx < ppveIconCount; iconIdx++ {
		part[strconv.Itoa(iconIdx)] = 0
	}
	switch v := raw.(type) {
	case map[string]interface{}:
		for iconIdx := 0; iconIdx < ppveIconCount; iconIdx++ {
			k := strconv.Itoa(iconIdx)
			if id := ppveAnyInt(v[k]); id > 0 {
				part[k] = id
			}
		}
	case []interface{}:
		for iconIdx := 0; iconIdx < ppveIconCount && iconIdx < len(v); iconIdx++ {
			if id := ppveAnyInt(v[iconIdx]); id > 0 {
				part[strconv.Itoa(iconIdx)] = id
			}
		}
	}
	return part
}
