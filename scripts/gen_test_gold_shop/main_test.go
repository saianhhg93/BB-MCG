package main

import "testing"

func TestClassifyPetUpgradeAndSpecialSkillItemsToPetTab(t *testing.T) {
	cases := []struct {
		id       int
		itemType int
		useType  int
		name     string
		info     string
		desc     string
		wantSid  int
	}{
		{6859, 550, 2, "Vạn Linh Bội", "", "Kỹ năng đặc biệt", sidPet},
		{2793, 550, 2, "Cà Rốt Thần Kỳ", "", "Chỉ có Thỏ Baby mới có thể ăn", sidPet},
		{5945, 550, 2, "Bá Thể Vô Song", "", "Kỹ năng đặc biệt của Đại Thánh", sidPet},
		{7325, 550, 2, "Tuệ Nguyên Đan", "", "Kỹ năng đặc biệt pet", sidPet},
		{961, 501, 2, "Thuốc Tăng Trưởng Pet Loại A", "", "Tăng kinh nghiệm cho pet", sidPet},
		{406, 507, 4, "Nội Đơn Tinh Thụ", "", "Dùng ở phần Luyện pet", sidPet},
		{2809, 513, 4, "Linh Giáp Tinh Thạch", "", "Trang bị pet", sidPet},
		{3239, 550, 1, "Hộp Sách Kỹ Năng Pet", "", "Mở nhận sách kỹ năng pet", sidPet},
		{6831, 550, 1, "Rương Kỹ Năng Pet Cao Cấp", "", "Chọn nhận sách kỹ năng pet", sidPet},
		{6273, 501, 4, "Dược Thủy Tiến Hóa Thú Cưỡi Cao Cấp", "", "", sidTreasure},
		{6279, 550, 1, "Túi Quà Dược Thủy Tiến Hóa Thú Cưỡi Cao Cấp (20 Cái)", "", "", sidFlyer},
	}

	for _, tc := range cases {
		got := classifyGoldShopSid(tc.id, tc.itemType, tc.useType, tc.name, tc.info, tc.desc, nil)
		if got != tc.wantSid {
			t.Errorf("item %d (%s): got sid=%d, want sid=%d", tc.id, tc.name, got, tc.wantSid)
		}
	}
}
