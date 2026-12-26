// FIX_74 B tests: independent per-field DB overrides (>0, 0, -1), passive skill zeroing,
// and AttackEffID direct pass-through in applySkillEffects.
package combat

import (
	"testing"

	gamedatamodels "mcgame-server/internal/gamedata/models"
)

func TestFIX74_DBOverridesPerFieldIndependent(t *testing.T) {
	tpl := &gamedatamodels.SkillTemplate{
		ID:          50001,
		CodeName:    "SKILL1000401",
		Type:        2,
		Element:     1,
		TargetType:  4,
		TargetNum:   1,
		FrontEffID:  -1,
		AttackEffID: 2080130010009,
		SkillEffID:  0,
		BulletID:    2080130000407,
	}
	info := buildSkillInfoFromGamedata(tpl)
	st := info.Template
	if st.FrontEffID != 0 {
		t.Fatalf("FrontEffID = %d, want 0 (suppressed by -1)", st.FrontEffID)
	}
	if st.AttackEffID != 2080130010009 {
		t.Fatalf("AttackEffID = %d, want 2080130010009", st.AttackEffID)
	}
	if st.SkillEffID != 2080130000422 {
		t.Fatalf("SkillEffID = %d, want 2080130000422 from effectmap", st.SkillEffID)
	}
	if st.BulletID != 2080130000407 {
		t.Fatalf("BulletID = %d, want 2080130000407 DB override", st.BulletID)
	}

	suppressAll := &gamedatamodels.SkillTemplate{
		ID:         50002,
		CodeName:   "SKILL1000401",
		Type:       2,
		Element:    1,
		TargetType: 4,
		TargetNum:  1,
		FrontEffID: -1,
		SkillEffID: -1,
		BulletID:   -1,
	}
	st2 := buildSkillInfoFromGamedata(suppressAll).Template
	if st2.FrontEffID != 0 || st2.SkillEffID != 0 || st2.BulletID != 0 {
		t.Fatalf("expected all -1 fields suppressed to 0, got %+v", st2)
	}
}

func TestFIX74_PassiveSkillHasNoVisualEffects(t *testing.T) {
	tpl := &gamedatamodels.SkillTemplate{
		ID:          50003,
		CodeName:    "SKILL1000407",
		Kind:        2,
		Type:        2,
		Element:     1,
		TargetType:  4,
		TargetNum:   5,
		FrontEffID:  2080130010007,
		AttackEffID: 2080130010008,
		SkillEffID:  2080130000422,
		BulletID:    2080130100005,
	}
	st := buildSkillInfoFromGamedata(tpl).Template
	if st.FrontEffID != 0 || st.AttackEffID != 0 || st.SkillEffID != 0 || st.BulletID != 0 || st.GlobalEffID != 0 || st.GlobalEffMS != 0 {
		t.Fatalf("passive skill must have zero visual effects, got %+v", st)
	}
}
