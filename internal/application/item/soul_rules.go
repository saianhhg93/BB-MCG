// Shared soul property pools and value ranges used by in-game changeSoul/changePrefix and admin item validation.
package item

import "math/rand"

var (
	SoulAttackPool  = []int{1, 2, 3, 4}
	SoulDefensePool = []int{5, 6, 7, 8}
	SoulPropRanges  = map[int][2]int{
		1: {1, 14},
		2: {1, 14},
		3: {1, 6},
		4: {1, 6},
		5: {1, 14},
		6: {1, 14},
		7: {1, 8},
		8: {1, 16},
	}
)

func SoulPoolForEquip(position, equipType int) []int {
	switch position {
	case 3, 6, 8, 9, 11:
		return SoulAttackPool
	case 1, 2, 4, 5, 10, 12:
		return SoulDefensePool
	case 7:
		switch equipType {
		case 202, 203, 204:
			return SoulAttackPool
		case 200, 201, 205:
			return SoulDefensePool
		default:
			return nil
		}
	default:
		return nil
	}
}

func SoulPropAllowedForEquip(position, equipType, propType int) bool {
	if propType <= 0 {
		return false
	}
	for _, allowed := range SoulPoolForEquip(position, equipType) {
		if allowed == propType {
			return true
		}
	}
	return false
}

func SoulPropRange(propType int) (int, int, bool) {
	r, ok := SoulPropRanges[propType]
	if !ok {
		return 0, 0, false
	}
	return r[0], r[1], true
}

func RollSoulPropType(position, equipType int) int {
	pool := SoulPoolForEquip(position, equipType)
	if len(pool) == 0 {
		return 0
	}
	return pool[rand.Intn(len(pool))]
}

func RollSoulPropNum(propType int) int {
	minVal, maxVal, ok := SoulPropRange(propType)
	if !ok {
		return 0
	}
	if maxVal <= minVal {
		return minVal
	}
	return minVal + rand.Intn(maxVal-minVal+1)
}
