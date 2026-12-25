// FIX_62(C2) and N3 tests: verifies C2 profile registration (including non-contiguous IDs and lv1/lv10 values)
// and guards all 15 real untouched skill families (11 correct + 4 keep-as-is) from getting a ClassSkillProfile.
package combat

import (
	"testing"

	"mcgame-server/internal/testsupport/memrepo"
)

func TestFIX62C2_ProfilesRegisteredWithExactValues(t *testing.T) {
	mgr := memrepo.GameData(t, map[string][]string{
		"TBL_SKILL": {
			`{"id":1778,"name":"Phòng Ngự","type":6,"targetType":2,"useMp":30,"buffId":162}`,
			`{"id":1787,"name":"Phòng Ngự","type":6,"targetType":2,"useMp":150,"buffId":171}`,
			`{"id":10501,"name":"Phòng Ngự!","type":6,"targetType":2,"useMp":30,"buffId":10401}`,
			`{"id":10510,"name":"Phòng Ngự!","type":6,"targetType":2,"useMp":150,"buffId":10410}`,
			`{"id":2652,"name":"Tứ Diện Sở Ca","type":3,"targetType":4,"useMp":50,"buffId":172,"buffRate":36,"buffRound":2}`,
			`{"id":2031,"name":"Tứ Diện Sở Ca","type":3,"targetType":4,"useMp":400,"buffId":181,"buffRate":64,"buffRound":3}`,
			`{"id":2043,"name":"Điệp Khúc Miên Hoa","type":6,"targetType":4,"useMp":30,"buffId":121,"buffRate":36,"buffRound":3}`,
			`{"id":2054,"name":"Điệp Khúc Miên Hoa","type":6,"targetType":4,"useMp":500,"buffId":130,"buffRate":64,"buffRound":4}`,
			`{"id":2144,"name":"Thối Độc Chi Đinh","type":2,"targetType":4,"useMp":10,"buffId":682,"buffRate":57,"buffRound":4}`,
			`{"id":2153,"name":"Thối Độc Chi Đinh","type":2,"targetType":4,"useMp":100,"buffId":694,"buffRate":100,"buffRound":4}`,
			`{"id":50310,"name":"Thối Độc Chi Đinh!","type":2,"targetType":4,"useMp":100,"buffId":50110,"buffRate":100,"buffRound":4}`,
			`{"id":2289,"name":"Ma Tính","type":6,"targetType":2,"useMp":100,"buffId":250}`,
			`{"id":2298,"name":"Ma Tính","type":6,"targetType":2,"useMp":500,"buffId":259}`,
			`{"id":6047,"name":"Khiêu Khích","type":6,"targetType":4,"useMp":100,"buffId":2531}`,
			`{"id":6066,"name":"Ôm Bom Cùng Chết","type":6,"targetType":2,"useMp":100,"buffId":2550}`,
			`{"id":1933,"name":"Hộ Thân Pháp","type":6,"targetType":8,"useMp":25,"buffId":745}`,
			`{"id":1976,"name":"Cuồng Bạo Chi Hồn","type":6,"targetType":8,"useMp":800,"buffId":249}`,
			`{"id":3390,"name":"Thiên Bích Chúc Phúc","type":6,"targetType":8,"useMp":75,"buffId":837}`,
			`{"id":6086,"name":"Sinh Mệnh Chúc Phúc","type":6,"targetType":8,"useMp":100,"buffId":2570}`,
			`{"id":3432,"name":"Linh Năng Minh Mẫn","type":6,"targetType":8,"useMp":150,"buffId":851}`,
			`{"id":6166,"name":"Ly Tử Ngoại Xác","type":6,"targetType":8,"useMp":100,"buffId":2650}`,
			`{"id":6136,"name":"Phục Thù Đẫm Máu","type":6,"targetType":14,"useMp":100,"buffId":2620}`,
			`{"id":6146,"name":"Nhất Kích Phản Chiến","type":6,"targetType":15,"useMp":100,"buffId":2630}`,
			`{"id":6106,"name":"Linh Hồn Võ Thánh","type":6,"targetType":8,"useMp":100,"buffId":2590}`,
		},
	})
	adapter := NewGamedataSkillAdapter(mgr)

	if info := adapter.GetSkillInfo(2652); info == nil || info.Class == nil || info.Class.DamageMult != 0.35 {
		t.Fatalf("2652 DamageMult = %v, want 0.35", info)
	}
	for _, id := range []int{1778, 1787, 10501, 10510, 2031, 2043, 2054, 2144, 2153, 50310, 2289, 2298, 6047, 6066, 1933, 1976, 3390, 6086, 3432, 6166, 6136, 6146, 6106} {
		if info := adapter.GetSkillInfo(id); info == nil || info.Class == nil {
			t.Fatalf("expected C2 ClassSkillProfile for skill %d", id)
		}
	}
}

func TestFIX62N3_RealUntouched15SkillsStayUnchanged(t *testing.T) {
	realUntouched := []struct {
		name string
		ids  []int
	}{
		{"Quang Trừng Giới", []int{1892, 1902}},
		{"Thần Thánh Phẫn Nộ", []int{1913, 1922}},
		{"Bài Sơn Đảo Hải", []int{2215, 2224}},
		{"Thiên Ma Giải Thể", []int{2299, 2308}},
		{"Mê Mị Chi Âm", []int{2067, 2075}},
		{"Trọng Kim Chi Hồn", []int{2100, 2109}},
		{"Thôi Miên Khúc", []int{2032, 2040}},
		{"Thần Ân Khôi Phục", []int{1990, 2000}},
		{"Mê Mị Chi Âm!", []int{20401, 20410}},
		{"Trọng Kim Chi Hồn!", []int{20601, 20610}},
		{"Hoành Tảo Thiên Quân!", []int{60201, 60210}},
		{"Quang Trừng Giới!", []int{30101, 30110}},
		{"Thần Thánh Phẫn Nộ!", []int{30301, 30310}},
		{"Bài Sơn Đảo Hải!", []int{60101, 60110}},
		{"Phấn Lực Đầu Cầu!", []int{50101, 50110}},
	}
	for _, fam := range realUntouched {
		for _, id := range fam.ids {
			if _, ok := classSkillRegistry[id]; ok {
				t.Fatalf("N3 violation: untouched skill %s (%d) must NOT have a ClassSkillProfile", fam.name, id)
			}
		}
	}
}
