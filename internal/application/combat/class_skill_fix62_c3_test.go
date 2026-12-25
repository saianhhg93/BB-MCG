// FIX_62(C3) coverage tests: verifies C3 heal/damage values and checks EVERY skill ID from .handoff/FIX62_SKILL_IDS.md
// is either registered in classSkillRegistry or explicitly excluded (C4 Archer, 15 untouched, 2 kind=3 triggers).
package combat

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"mcgame-server/internal/testsupport/memrepo"
)

func TestFIX62C3_HealMultipliersExact(t *testing.T) {
	mgr := memrepo.GameData(t, map[string][]string{
		"TBL_SKILL": {
			`{"id":1912,"name":"Thần Chi Mệnh","type":5,"targetType":8,"useMp":180}`,
			`{"id":30210,"name":"Thần Chi Mệnh!","type":5,"targetType":8,"useMp":180}`,
			`{"id":30410,"name":"Quang Minh Hộ Thân!","type":5,"targetType":8,"useMp":400,"buffId":30210}`,
			`{"id":30708,"name":"Thần Ân Khôi Phục!","type":5,"targetType":8,"useMp":400}`,
			`{"id":30710,"name":"Thần Ân Khôi Phục!","type":5,"targetType":8,"useMp":500}`,
		},
	})
	adapter := NewGamedataSkillAdapter(mgr)
	want := map[int]float64{1912: 7.0, 30210: 7.0, 30410: 3.5, 30708: 2.95, 30710: 1.80}
	for id, mult := range want {
		info := adapter.GetSkillInfo(id)
		if info == nil || info.Class == nil || info.Class.HealMult != mult {
			t.Fatalf("skill %d HealMult = %v, want %v", id, info, mult)
		}
	}
}

func TestFIX62_AllAppendixSkillIDsAccountedFor(t *testing.T) {
	appendixPath := filepath.Join("..", "..", "..", ".handoff", "FIX62_SKILL_IDS.md")
	raw, err := os.ReadFile(appendixPath)
	if err != nil {
		t.Skipf("appendix not available: %v", err)
	}
	excludedNames := map[string]bool{
		"Quang Trừng Giới": true, "Thần Thánh Phẫn Nộ": true, "Bài Sơn Đảo Hải": true, "Thiên Ma Giải Thể": true,
		"Mê Mị Chi Âm": true, "Trọng Kim Chi Hồn": true, "Thôi Miên Khúc": true, "Thần Ân Khôi Phục": true,
		"Mê Mị Chi Âm!": true, "Trọng Kim Chi Hồn!": true, "Hoành Tảo Thiên Quân!": true,
		"Quang Trừng Giới!": true, "Thần Thánh Phẫn Nộ!": true, "Bài Sơn Đảo Hải!": true, "Phấn Lực Đầu Cầu!": true,
		"Cường Dũ!": true, "Trúng Độc!": true,
		"Phi Vũ": true, "Cuồng Phong Đạn": true, "Đại Địa Chi Nộ": true, "Băng Trùy": true, "Vẫn Thạch": true,
		"Viêm Bạo": true, "Tinh Hà Chấn Động": true, "Hải Vương Hống": true, "Vân Phong Biến Chuyển": true, "Nộ Hỏa Xung Thiên": true,
		"Phi Vũ!": true, "Cuồng Phong Đạn!": true, "Đại Địa Chi Nộ!": true, "Băng Trùy!": true, "Vẫn Thạch!": true,
		"Viêm Bạo!": true, "Tinh Hà Chấn Động!": true, "Hải Vương Hống!": true, "Vân Phong Biến Chuyển!": true, "Nộ Hỏa Xung Thiên!": true,
	}
	var missing []string
	for _, line := range strings.Split(string(raw), "\n") {
		if !strings.HasPrefix(line, "| ") || strings.HasPrefix(line, "| Nghề") || strings.HasPrefix(line, "|---") {
			continue
		}
		cols := strings.Split(line, "|")
		if len(cols) < 5 {
			continue
		}
		name := strings.TrimSpace(cols[2])
		if excludedNames[name] {
			continue
		}
		for _, tok := range strings.Split(cols[4], ",") {
			id, err := strconv.Atoi(strings.TrimSpace(tok))
			if err != nil {
				continue
			}
			if _, ok := classSkillRegistry[id]; !ok {
				missing = append(missing, name+":"+strconv.Itoa(id))
			}
		}
	}
	if len(missing) > 0 {
		t.Fatalf("missing ClassSkillProfile for %d appendix IDs: %v", len(missing), missing)
	}
}
