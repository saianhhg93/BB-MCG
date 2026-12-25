// FIX_62(C1) adapter tests: target types 13/14/15, C1 class skill profile registration,
// and regression guard ensuring 15 non-C1 skills stay untouched (Class == nil).
package combat

import (
	"testing"

	"mcgame-server/internal/domain/combat"
	"mcgame-server/internal/testsupport/memrepo"
)

func TestFIX62C1_TargetTypes13_14_15(t *testing.T) {
	if got := mapCombatTargetType(13); got != combat.TargetTeam {
		t.Fatalf("targetType 13 = %v, want TargetTeam", got)
	}
	if got := mapCombatTargetType(14); got != combat.TargetSelf {
		t.Fatalf("targetType 14 = %v, want TargetSelf", got)
	}
	if got := mapCombatTargetType(15); got != combat.TargetSelf {
		t.Fatalf("targetType 15 = %v, want TargetSelf", got)
	}
}

func TestFIX62C1_AdapterProfilesAndUntouchedGuard(t *testing.T) {
	mgr := memrepo.GameData(t, map[string][]string{
		"TBL_SKILL": {
			`{"id":1943,"name":"Thần Thánh Tịnh Hóa","type":7,"targetType":8,"useMp":100}`,
			`{"id":30501,"name":"Thần Thánh Tịnh Hóa!","type":7,"targetType":8,"useMp":100,"buffId":30301}`,
			`{"id":6067,"name":"Nguyên Quang Dũng Động","type":7,"targetType":8,"useMp":100}`,
			`{"id":6147,"name":"Nguyên Tố Tịnh Hóa","type":7,"targetType":8,"useMp":100,"buffId":2631}`,
			`{"id":1955,"name":"Phục Sinh Thuật","type":5,"targetType":8,"useMp":80}`,
			`{"id":30601,"name":"Phục Sinh Thuật!","type":5,"targetType":8,"useMp":80,"buffId":30401}`,
			`{"id":2124,"name":"Khẩn Cấp Bao Trát","type":5,"targetType":3,"useMp":10}`,
			`{"id":50201,"name":"Khẩn Cấp Bao Trát!","type":5,"targetType":3,"useMp":10}`,
			`{"id":2185,"name":"Kích Tâm Thuật","type":5,"targetType":3,"useMp":30}`,
			`{"id":50401,"name":"Kích Tâm Thuật!","type":5,"targetType":3,"useMp":30,"buffId":50201}`,
			`{"id":3426,"name":"Tấn Tiệp Thủ Hộ","type":8,"targetType":3,"useMp":75,"buffId":839}`,
			`{"id":50601,"name":"Tấn Tiệp Thủ Hộ!","type":8,"targetType":3,"useMp":75,"buffId":50401}`,
			`{"id":2012,"name":"Khinh Nhu Chi Âm","type":7,"targetType":4,"useMp":0.05}`,
			`{"id":60601,"name":"Nộ Lôi Chiến","type":6,"targetType":8,"targetNum":5,"areaAttack":2,"useMp":75,"buffId":60201}`,
			`{"id":1726,"name":"Hậu Phát Chế Nhân","type":1,"targetType":4,"useHp":0.05}`,
			`{"id":1746,"name":"Xung Kích","type":1,"targetType":4,"useHp":0.10}`,
			`{"id":10301,"name":"Xung Kích!","type":1,"targetType":4,"useMp":10}`,
			`{"id":1001,"name":"Attack","type":1,"targetType":4}`,
			`{"id":1002,"name":"Skill2","type":1,"targetType":4}`,
			`{"id":1003,"name":"Skill3","type":1,"targetType":4}`,
			`{"id":1004,"name":"Skill4","type":1,"targetType":4}`,
			`{"id":1005,"name":"Skill5","type":1,"targetType":4}`,
			`{"id":1701,"name":"Untouched1","type":1,"targetType":4}`,
			`{"id":1702,"name":"Untouched2","type":1,"targetType":4}`,
			`{"id":1703,"name":"Untouched3","type":1,"targetType":4}`,
			`{"id":1801,"name":"Untouched4","type":3,"targetType":4}`,
			`{"id":1802,"name":"Untouched5","type":3,"targetType":4}`,
			`{"id":1901,"name":"Untouched6","type":5,"targetType":8}`,
			`{"id":2001,"name":"Untouched7","type":3,"targetType":4}`,
			`{"id":2101,"name":"Untouched8","type":1,"targetType":4}`,
			`{"id":4795,"name":"Artifact1","type":1,"targetType":4,"useEnv":5,"useSp":50}`,
		},
	})
	adapter := NewGamedataSkillAdapter(mgr)

	c1IDs := []int{1943, 30501, 6067, 6147, 1955, 30601, 2124, 50201, 2185, 50401, 3426, 50601, 2012, 60601, 1726, 1746}
	for _, id := range c1IDs {
		info := adapter.GetSkillInfo(id)
		if info == nil || info.Class == nil {
			t.Fatalf("expected C1 ClassSkillProfile for skill %d", id)
		}
	}

	untouchedIDs := []int{10301, 1001, 1002, 1003, 1004, 1005, 1701, 1702, 1703, 1801, 1802, 1901, 2001, 2101, 4795}
	for _, id := range untouchedIDs {
		info := adapter.GetSkillInfo(id)
		if info != nil && info.Class != nil {
			t.Fatalf("untouched skill %d unexpectedly got ClassSkillProfile", id)
		}
	}
}

func TestFIX62N6_FirstAidBaseHealPctMatchesUpgraded(t *testing.T) {
	mgr := memrepo.GameData(t, map[string][]string{
		"TBL_SKILL": {
			`{"id":2124,"name":"Khẩn Cấp Bao Trát","type":5,"targetType":3,"useMp":10}`,
			`{"id":2133,"name":"Khẩn Cấp Bao Trát","type":5,"targetType":3,"useMp":100}`,
		},
	})
	adapter := NewGamedataSkillAdapter(mgr)
	lv1 := adapter.GetSkillInfo(2124)
	if lv1 == nil || lv1.Class == nil || lv1.Class.HealMaxHPPct != 23 {
		t.Fatalf("2124 HealMaxHPPct = %v, want 23", lv1)
	}
	lv10 := adapter.GetSkillInfo(2133)
	if lv10 == nil || lv10.Class == nil || lv10.Class.HealMaxHPPct != 50 {
		t.Fatalf("2133 HealMaxHPPct = %v, want 50", lv10)
	}
}
