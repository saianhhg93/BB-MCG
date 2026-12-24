// FIX_45: a wing taken out of a gift box carries fixed stats inside the allowed range, keeps them after a
// relog and adds exactly those numbers to the character. Rows and templates come from the committed seeds.
package item

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/giftseed"
)

var fix45WingLines = []struct{ prop, num string }{
	{"mainProp1", "mainPropNum1"}, {"mainProp2", "mainPropNum2"}, {"prop1", "propNum1"}, {"prop2", "propNum2"},
}

func openFix45Wing(t *testing.T, boxID int) (*fix43World, *domainitem.Item, *models.EquiptTemplateTemplate) {
	t.Helper()
	seed := giftseed.FairyWings
	rows := giftseed.Rows(t, seed, boxID)
	if len(rows) == 0 {
		rows = giftseed.Rows(t, giftseed.AutoMatch, boxID)
	}
	if len(rows) == 0 {
		t.Fatalf("box %d has no rows", boxID)
	}
	for i := range rows {
		delete(rows[i].Payload, "choose")
	}
	w := newFix43World(t, []models.ItemTemplateTemplate{{ID: int64(boxID), Name: "Túi Quà Cánh", Type: 550}}, giftseed.Equipment(t, rows), rows)
	w.open(boxID)
	for _, wing := range w.pieces() {
		if tpl := w.manager.GetEquipment(wing.TemplateID); isWingTemplate(tpl) {
			return w, wing, tpl
		}
	}
	t.Fatalf("box %d gave no wing", boxID)
	return nil, nil, nil
}

func assertFixedWing(t *testing.T, dto map[string]interface{}, tpl *models.EquiptTemplateTemplate, color int) {
	t.Helper()
	for _, key := range []string{"q", "quality"} {
		if value, ok := dto[key]; ok {
			t.Fatalf("%s = %v makes the client print a range", key, value)
		}
	}
	if got := fmt.Sprint(dto["color"]); got != fmt.Sprint(color) {
		t.Fatalf("color = %s, want %d", got, color)
	}
	base := WingBaseStatsFromTemplate(tpl)
	want := []struct{ prop, num int }{
		{base.MainProp1, base.MainPropNum1}, {base.MainProp2, base.MainPropNum2}, {base.Prop1, base.PropNum1}, {base.Prop2, base.PropNum2},
	}
	for i, line := range fix45WingLines {
		low, high := domainitem.WingStatRange(want[i].num, color, 1)
		value := equipPropertyInt(dto, line.num)
		if value < low || value > high {
			t.Fatalf("%s = %d outside [%d,%d]", line.num, value, low, high)
		}
		if got := equipPropertyInt(dto, line.prop); got != want[i].prop {
			t.Fatalf("%s = %d, want %d", line.prop, got, want[i].prop)
		}
	}
}

func TestFix45_WingBoxGivesFixedStatsInRange(t *testing.T) {
	for boxID, color := range map[int]int{3000: 0, 2840: 2, 3376: 2, 3377: 3, 3846: 4} {
		t.Run(fmt.Sprint(boxID), func(t *testing.T) {
			for i := 0; i < 40; i++ {
				w, wing, tpl := openFix45Wing(t, boxID)
				if wing.ColorCode != color {
					t.Fatalf("stored colour %d, want %d", wing.ColorCode, color)
				}
				assertFixedWing(t, w.svc.BuildClientItemDTO(wing), tpl, color)
			}
		})
	}
}

func TestFix45_WingStatsSurviveRelogAndAddUp(t *testing.T) {
	w, wing, tpl := openFix45Wing(t, 3846)
	before := w.svc.BuildClientItemDTO(wing)
	raw, err := json.Marshal(wing.Properties)
	if err != nil {
		t.Fatal(err)
	}
	reloaded := *wing
	reloaded.Properties = nil
	if err := json.Unmarshal(raw, &reloaded.Properties); err != nil {
		t.Fatal(err)
	}
	reloaded.SlotType, reloaded.SlotIndex = domainitem.SlotTypeEquipped, 21
	w.repo.items = map[int64]*domainitem.Item{reloaded.ID: &reloaded}
	after := w.svc.BuildClientItemDTO(&reloaded)
	assertFixedWing(t, after, tpl, 4)

	want := character.NewEquipmentStatBonuses()
	for _, line := range fix45WingLines {
		if equipPropertyInt(before, line.num) != equipPropertyInt(after, line.num) {
			t.Fatalf("%s changed after relog: %v -> %v", line.num, before[line.num], after[line.num])
		}
		addEquipmentPropBonus(&want, equipPropertyInt(after, line.prop), equipPropertyInt(after, line.num))
	}
	got := w.svc.AggregateEquipmentStats(context.Background(), w.char.ID)
	if len(want.Flat)+len(want.Percent) == 0 {
		t.Fatal("wing has no stats to add")
	}
	for prop, value := range want.Flat {
		if got.Flat[prop] != value {
			t.Fatalf("flat stat %v = %v, want %v", prop, got.Flat[prop], value)
		}
	}
	if !wing.IsBound {
		for prop, value := range want.Percent {
			if got.Percent[prop] != value {
				t.Fatalf("percent stat %v = %v, want %v", prop, got.Percent[prop], value)
			}
		}
	}
}

func TestFix45_OldWingWithQualityIsShownAsFixed(t *testing.T) {
	w, wing, tpl := openFix45Wing(t, 3846)
	wing.Properties["q"], wing.Properties["quality"] = 16, 16
	assertFixedWing(t, w.svc.BuildClientItemDTO(wing), tpl, 4)
}

func TestFix45_BoughtWingIsFixed(t *testing.T) {
	w, _, tpl := openFix45Wing(t, 3000)
	bought, err := w.svc.AddItem(context.Background(), w.char.ID, int(tpl.ID), domainitem.ItemTypeEquipment, 1)
	if err != nil {
		t.Fatal(err)
	}
	assertFixedWing(t, w.svc.BuildClientItemDTO(bought), tpl, bought.ColorCode)
}
