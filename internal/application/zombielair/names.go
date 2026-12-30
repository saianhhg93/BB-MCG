// Name sets for the 10 zombies spawned per floor in Sào Huyệt Cương Thi.
package zombielair

const NamePrefix = "Cương Thi "

type NameSet struct {
	Right string
	Wrong [WrongPerFloor]string
}

var NameSets = []NameSet{
	{Right: "Tham Ăn", Wrong: [WrongPerFloor]string{"Tham Ân", "Tham Án", "Than Ăn", "Thăm Ăn", "Tham Anh"}},
	{Right: "Mê Ngủ", Wrong: [WrongPerFloor]string{"Mê Ngũ", "Mê Ngư", "Mẹ Ngủ", "Mê Ngụ", "Mê Người"}},
	{Right: "Nhảy Nhót", Wrong: [WrongPerFloor]string{"Nhảy Nhọt", "Nhẩy Nhót", "Nháy Nhót", "Nhảy Nhột", "Nhạy Nhót"}},
	{Right: "Lắm Lời", Wrong: [WrongPerFloor]string{"Lắm Lợi", "Lắm Lỗi", "Lầm Lời", "Lắm Lờ", "Làm Lời"}},
	{Right: "Ham Vui", Wrong: [WrongPerFloor]string{"Hâm Vui", "Ham Vùi", "Ham Vai", "Hàm Vui", "Ham Tui"}},
	{Right: "Sợ Ma", Wrong: [WrongPerFloor]string{"Sờ Ma", "Sợ Mã", "Sợ Má", "Sợ Mưa", "Sơ Ma"}},
}

func FullZombieName(suffix string) string {
	return NamePrefix + suffix
}

func PickNameSet(prev int, roll func(int) int) (int, NameSet) {
	cands := make([]int, 0, len(NameSets))
	for i := range NameSets {
		if i != prev {
			cands = append(cands, i)
		}
	}
	pick := 0
	if len(cands) > 1 && roll != nil {
		pick = roll(len(cands))
		if pick < 0 || pick >= len(cands) {
			pick = 0
		}
	}
	idx := cands[pick]
	return idx, NameSets[idx]
}
