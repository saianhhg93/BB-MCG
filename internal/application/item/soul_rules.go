// Shared soul property pools and value ranges used by in-game changeSoul/changePrefix and admin item validation.
package item

import "math/rand"

var (
	SoulAttackPool  = []int{1, 2, 3, 4}
	SoulDefensePool = []int{5, 6, 7, 8}
	SoulPropRanges  = map[int][2]int{
		1: {1, 6},
		2: {1, 6},
		3: {1, 6},
		4: {1, 6},
		5: {1, 6},
		6: {1, 6},
		7: {1, 4},
		8: {1, 6},
	}
)

func SoulPoolForPosition(position int) []int {
	switch position {
	case 3, 6, 7, 8, 9, 11, 50, 51, 52, 56:
		return SoulAttackPool
	default:
		return SoulDefensePool
	}
}

func SoulPropRange(propType, templateCap int) (int, int) {
	r, ok := SoulPropRanges[propType]
	if !ok {
		r = [2]int{1, 6}
	}
	minVal, maxVal := r[0], r[1]
	if templateCap > 0 && templateCap < maxVal {
		maxVal = templateCap
	}
	if maxVal < minVal {
		maxVal = minVal
	}
	return minVal, maxVal
}

func IsValidSoulType(position, templateActiveProp, propType int) bool {
	if propType <= 0 {
		return false
	}
	if templateActiveProp > 0 && propType == templateActiveProp {
		return true
	}
	for _, allowed := range SoulPoolForPosition(position) {
		if allowed == propType {
			return true
		}
	}
	return false
}

func RollSoulPropType(position int) int {
	pool := SoulPoolForPosition(position)
	return pool[rand.Intn(len(pool))]
}

func RollSoulPropNum(propType, templateCap int) int {
	minVal, maxVal := SoulPropRange(propType, templateCap)
	if maxVal <= minVal {
		return minVal
	}
	return minVal + rand.Intn(maxVal-minVal+1)
}
