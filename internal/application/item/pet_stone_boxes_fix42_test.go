// FIX_42 regressions: talent and gear stone bags grant the named stone to the feature bag instead of filler awards.
package item

import (
	"context"
	"testing"

	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"
)

type fakeStoneGranter struct{ page, level, prop int }

type fakeTalentGranter struct{ fakeStoneGranter }

func (g *fakeTalentGranter) GrantStone(_ context.Context, _ int64, page, level, propType int) (string, map[string]interface{}, error) {
	g.page, g.level, g.prop = page, level, propType
	return "stone", map[string]interface{}{"a": map[string]interface{}{}}, nil
}

type fakeGearGranter struct{ fakeStoneGranter }

func (g *fakeGearGranter) GrantStone(_ context.Context, _ int64, level, propType int) (string, []interface{}, error) {
	g.level, g.prop = level, propType
	return "stone", []interface{}{}, nil
}

func TestFIX42_PetStoneBags(t *testing.T) {
	talent, gear := &fakeTalentGranter{}, &fakeGearGranter{}
	h := &questItemEffectHandler{service: &Service{petTalentStoneGranter: talent, petGearStoneGranter: gear}}
	char := &character.Character{ID: 1}
	cases := []struct {
		name, desc string
		talent     bool
		want       fakeStoneGranter
	}{
		{"Túi Thiên Phú Thạch Tăng Sát Thương MP Tím Cấp 3", "", true, fakeStoneGranter{3, 3, 63}},
		{"Túi Thiên Phú Thạch Ma Pháp Lục Cấp 1", "", true, fakeStoneGranter{1, 1, 2}},
		{"Túi Quà Thiên Phú Thạch Vô Địch", "Mở nhận ngẫu nhiên 1 Thiên Phú Thạch Tím cấp 2", true, fakeStoneGranter{3, 2, 0}},
		{"Túi Quà Pháp Công Thú Thạch Cam", "", false, fakeStoneGranter{0, 5, 5}},
		{"Túi Quà Thú Thạch Trắng", "Mở nhận ngẫu nhiên 1 Thú Thạch Trắng", false, fakeStoneGranter{0, 1, 0}},
	}
	for _, tc := range cases {
		talent.fakeStoneGranter, gear.fakeStoneGranter = fakeStoneGranter{}, fakeStoneGranter{}
		res, handled, err := h.tryOpenPetStoneBag(context.Background(), char, &models.ItemTemplateTemplate{Name: tc.name, Description: tc.desc})
		if err != nil || !handled || !res.ConsumeItem {
			t.Fatalf("%s: handled=%v err=%v", tc.name, handled, err)
		}
		got := gear.fakeStoneGranter
		if tc.talent {
			got = talent.fakeStoneGranter
		}
		if got != tc.want {
			t.Fatalf("%s: granted %+v, want %+v", tc.name, got, tc.want)
		}
	}
	if _, handled, _ := h.tryOpenPetStoneBag(context.Background(), char, &models.ItemTemplateTemplate{Name: "Túi Quà Mùa Hè", Description: "Túi Thú Thạch Cam Tự Chọn*5"}); handled {
		t.Fatal("ordinary gift bags must keep their award rows")
	}
}
