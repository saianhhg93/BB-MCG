// Mệnh Hồn slot unlocking: the client's PET_SOUL_LEVEL table opens the first five outer slots at pet level 80 and
// one more at 100, 120 and 140. The count is derived from the level, so pets that were already past a threshold
// have their slots without any stored state; a stored count only ever adds to it.
package pet

const (
	SoulOuterSlots = 8
	SoulMaxSlots   = 16
)

var soulSlotLevels = [SoulOuterSlots]int{80, 80, 80, 80, 80, 100, 120, 140}

func SoulOpenNum(level int) int {
	open := 0
	for _, required := range soulSlotLevels {
		if level >= required {
			open++
		}
	}
	return open
}

func (p *Pet) SoulOpenSlots() int {
	if p == nil {
		return 0
	}
	open := SoulOpenNum(p.Level)
	if p.SoulInfo != nil {
		open = max(open, int(petStatNumberValue(p.SoulInfo["openNum"])))
	}
	return min(open, SoulOuterSlots)
}
