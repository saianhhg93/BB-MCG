// Unit tests of the gift box classifier on a small hand-made catalogue.
package main

import (
	"testing"

	"mcgame-server/internal/gamedata/models"
)

func smallWorld(boxes ...*models.ItemTemplateTemplate) *world {
	w := &world{
		itemByID: map[int]*models.ItemTemplateTemplate{}, equipByID: map[int]*models.EquiptTemplateTemplate{},
		petNames: map[int]string{1672: "Hắc Nhân Mã"}, petAlias: map[string]int{"hac nhan ma": 1672},
		awards: map[int][]*models.ItemAwardTemplate{},
	}
	w.items = append(w.items,
		&models.ItemTemplateTemplate{ID: 101, Name: "Đá Sao Xanh", Type: 508, UseType: 4},
		&models.ItemTemplateTemplate{ID: 102, Name: "Đá Sao Xanh Lớn", Type: 508, UseType: 4},
		&models.ItemTemplateTemplate{ID: 103, Name: "Bùa Gió Lành", Type: 508, UseType: 4},
	)
	w.items = append(w.items, boxes...)
	for _, it := range w.items {
		w.itemByID[int(it.ID)] = it
	}
	for id := int64(1); id <= 3; id++ {
		eq := &models.EquiptTemplateTemplate{ID: id, Name: "Cánh Thử Nghiệm", Kind: 13, Type: 1300, T: -1}
		w.equips = append(w.equips, eq)
		w.equipByID[int(id)] = eq
	}
	return w
}

func decideOne(t *testing.T, name, description string) *decision {
	t.Helper()
	box := &models.ItemTemplateTemplate{ID: 900, Name: name, Description: description, Type: 550, UseType: 1}
	c := newClassifier(smallWorld(box))
	if !c.isBox(box) {
		t.Fatalf("%q is not seen as a box", name)
	}
	return c.decide(box)
}

func TestToneMarksAreCompared(t *testing.T) {
	a, plainA := normalizeWord("Hoá")
	b, plainB := normalizeWord("hóa")
	if a != b || plainA != "hoa" || plainB != "hoa" {
		t.Fatalf("%q/%q %q/%q", a, b, plainA, plainB)
	}
	co, _ := normalizeWord("cổ")
	coHave, _ := normalizeWord("có")
	if co == coHave {
		t.Fatal("cổ and có must stay distinct")
	}
}

func TestLongestNameWinsAndCountsAreRead(t *testing.T) {
	d := decideOne(t, "Túi Quà Thử", "Mở nhận Đá Sao Xanh Lớn*3, Bùa Gió Lành*2")
	if len(d.rows) != 2 {
		t.Fatalf("rows = %+v", d.rows)
	}
	want := map[int]int{102: 3, 103: 2}
	for _, r := range d.rows {
		if r.Type != typeItem || want[r.ID] != r.Count {
			t.Fatalf("row = %+v", r)
		}
	}
}

func TestChooseMarkerMarksEveryRow(t *testing.T) {
	d := decideOne(t, "Túi Quà Thử", "Mở chọn 1 trong: Đá Sao Xanh, Bùa Gió Lành")
	if len(d.rows) != 2 || !d.rows[0].Choose || !d.rows[1].Choose {
		t.Fatalf("rows = %+v", d.rows)
	}
}

func TestPetBoxKeepsBonusIndependent(t *testing.T) {
	d := decideOne(t, "Túi Quà Hắc Nhân Mã", "Chứa 1 Hắc Nhân Mã phẩm chất 1.5, ngoài ra còn có cơ hội nhận thêm Bùa Gió Lành")
	if d.group != groupPet || len(d.rows) != 2 {
		t.Fatalf("group %d, rows %+v", d.group, d.rows)
	}
	for _, r := range d.rows {
		switch {
		case r.Type == typePet && r.ID == 1672 && r.Sure && r.Chance == 0:
		case r.ID == 103 && !r.Sure && r.Chance == bonusChance:
		default:
			t.Fatalf("row = %+v", r)
		}
	}
}

func TestUnknownNameFallsBackToDefault(t *testing.T) {
	d := decideOne(t, "Túi Quà Thử", "Mở nhận Ngọc Rồng Huyền Thoại Vô Danh")
	if !d.isDefault || d.group != groupDefault || d.near != nil {
		t.Fatalf("group %d default %v rows %d", d.group, d.isDefault, len(d.rows))
	}
}

func TestOrdinaryConsumablesAreNotBoxes(t *testing.T) {
	c := newClassifier(smallWorld())
	for _, it := range []*models.ItemTemplateTemplate{
		{ID: 1, Name: "Bình Máu Nhỏ", Type: 501, UseType: 1}, {ID: 2, Name: "Sách Kỹ Năng", Type: 505, UseType: 1},
		{ID: 3, Name: "Phù Dịch Chuyển", Type: 550, UseType: 1}, {ID: 4, Name: "Túi Quà Trưng Bày", Type: 550, UseType: 4},
	} {
		if c.isBox(it) {
			t.Errorf("%s must not be a box", it.Name)
		}
	}
}

func TestCyclesAreBroken(t *testing.T) {
	first := &models.ItemTemplateTemplate{ID: 901, Name: "Túi Quà Vòng Một", Description: "Mở nhận Túi Quà Vòng Hai*1", Type: 550, UseType: 1}
	second := &models.ItemTemplateTemplate{ID: 902, Name: "Túi Quà Vòng Hai", Description: "Mở nhận Túi Quà Vòng Một*1", Type: 550, UseType: 1}
	a := newClassifier(smallWorld(first, second)).run()
	next := map[int]int{}
	for _, d := range a.decisions {
		for _, r := range d.rows {
			if r.ID == 901 || r.ID == 902 {
				next[int(d.item.ID)] = r.ID
			}
		}
	}
	if len(a.cycles) == 0 || len(next) > 1 {
		t.Fatalf("cycles %v, links %v", a.cycles, next)
	}
}
