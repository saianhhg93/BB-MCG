// FIX_55: the signature set and the shining set over the twelve gear positions, their percentages and their sum, and the
// jewel properties of the gear stones.
package item

import (
	"context"
	"testing"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

func fix55Gear(star, color int, props func(slot int) map[string]interface{}) []*domainitem.Item {
	gear := make([]*domainitem.Item, 12)
	for slot := range gear {
		gear[slot] = &domainitem.Item{ID: int64(slot + 1), CharacterID: 1, TemplateID: 100 + slot, ItemType: domainitem.ItemTypeEquipment,
			SlotType: domainitem.SlotTypeEquipped, SlotIndex: slot, StackCount: 1, StarLevel: star, ColorCode: color, Properties: props(slot)}
	}
	return gear
}

func fix55Signed(q int) func(int) map[string]interface{} {
	return func(int) map[string]interface{} { return map[string]interface{}{"maker": "Thợ", "q": q} }
}

func fix55Hero(items *memrepo.Items) (*character.Character, character.EquipmentStatBonuses) {
	svc := NewService(items, zap.NewNop())
	hero := &character.Character{ID: 1, MaxHP: 1000, Attack: 1000, MagicAttack: 1000}
	svc.ApplyCharacterMakerSetState(context.Background(), hero)
	bonuses := svc.AggregateEquipmentStats(context.Background(), 1)
	hero.ApplyEquipmentBonuses(bonuses)
	return hero, bonuses
}

func TestFIX55_ShiningSet(t *testing.T) {
	unsigned := func(int) map[string]interface{} { return map[string]interface{}{} }
	for _, tc := range []struct{ star, starType, hp, attack int }{
		{7, 0, 1000, 1000}, {8, 8, 1100, 1050}, {9, 9, 1200, 1100}, {10, 10, 1300, 1150},
	} {
		items := memrepo.NewItems(fix55Gear(tc.star, 5, unsigned)...)
		wing := &domainitem.Item{ID: 50, CharacterID: 1, TemplateID: 900, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeEquipped, SlotIndex: 20, StackCount: 1}
		items.Put(wing)
		if hero, _ := fix55Hero(items); hero.StarType != tc.starType || hero.MaxHP != tc.hp || hero.Attack != tc.attack || hero.MagicAttack != tc.attack {
			t.Fatalf("%d stars: type %d hp %d attack %d magic %d, want %+v", tc.star, hero.StarType, hero.MaxHP, hero.Attack, hero.MagicAttack, tc)
		}
		for slot := 0; slot < 12; slot++ {
			short := memrepo.NewItems(fix55Gear(tc.star, 5, unsigned)...)
			if err := short.Delete(context.Background(), int64(slot+1)); err != nil {
				t.Fatal(err)
			}
			if hero, _ := fix55Hero(short); hero.StarType != 0 || hero.MaxHP != 1000 || hero.Attack != 1000 {
				t.Fatalf("%d stars without position %d still give a bonus: %+v", tc.star, slot+1, hero.StarType)
			}
		}
	}
	mixed := fix55Gear(10, 5, unsigned)
	mixed[11].StarLevel = 8
	if hero, _ := fix55Hero(memrepo.NewItems(mixed...)); hero.StarType != 8 {
		t.Fatalf("the lowest star decides, got %d", hero.StarType)
	}
}

func TestFIX55_SignatureSetTiers(t *testing.T) {
	first := func(low, rest int) func(int) map[string]interface{} {
		return func(slot int) map[string]interface{} {
			if slot == 0 {
				return fix55Signed(low)(slot)
			}
			return fix55Signed(rest)(slot)
		}
	}
	prefixOnly := func(prefix interface{}) func(int) map[string]interface{} {
		return func(int) map[string]interface{} {
			return map[string]interface{}{"maker": "Thợ", "q": 0, "preNameType": prefix}
		}
	}
	for _, tc := range []struct {
		name             string
		color            int
		props            func(int) map[string]interface{}
		tier, hp, attack int
	}{
		{"ordinary blue", 3, fix55Signed(14), 0, 1000, 1000},
		{"excellent blue", 3, fix55Signed(15), 10, 1100, 1020},
		{"mixed purple", 4, first(16, 20), 11, 1100, 1050},
		{"excellent purple", 4, fix55Signed(20), 15, 1160, 1080},
		{"mixed orange", 5, first(21, 25), 16, 1300, 1150},
		{"excellent orange", 5, fix55Signed(25), 20, 1400, 1200},
		{"excellent orange stored as text", 5, func(int) map[string]interface{} { return map[string]interface{}{"maker": "Thợ", "q": "25"} }, 20, 1400, 1200},
		{"excellent orange known by its prefix", 5, prefixOnly(5), 20, 1400, 1200},
		{"ordinary orange known by its prefix", 5, prefixOnly(3), 16, 1300, 1150},
	} {
		hero, _ := fix55Hero(memrepo.NewItems(fix55Gear(0, tc.color, tc.props)...))
		if hero.QualityType != tc.tier || hero.MakerActive != (tc.tier > 0) || hero.MaxHP != tc.hp || hero.Attack != tc.attack || hero.MagicAttack != tc.attack {
			t.Fatalf("%s: tier %d hp %d attack %d magic %d", tc.name, hero.QualityType, hero.MaxHP, hero.Attack, hero.MagicAttack)
		}
	}

	blend := fix55Gear(0, 5, fix55Signed(25))
	blend[3].ColorCode, blend[3].Properties["q"] = 4, 20
	if hero, _ := fix55Hero(memrepo.NewItems(blend...)); hero.QualityType != 15 {
		t.Fatalf("orange with one excellent purple piece is tier %d, want 15", hero.QualityType)
	}
	foreign := fix55Gear(0, 5, fix55Signed(25))
	foreign[11].Properties["maker"] = "Người khác"
	if hero, _ := fix55Hero(memrepo.NewItems(foreign...)); hero.MakerActive {
		t.Fatal("position 12 signed by someone else keeps the set")
	}
}

func TestFIX55_BothSetsAddUp(t *testing.T) {
	hero, bonuses := fix55Hero(memrepo.NewItems(fix55Gear(10, 5, fix55Signed(25))...))
	if hero.QualityType != 20 || hero.StarType != 10 {
		t.Fatalf("sets %d and %d", hero.QualityType, hero.StarType)
	}
	if bonuses.Percent[character.PropMaxHP] != 70 || bonuses.Percent[character.PropAttack] != 35 || bonuses.Percent[character.PropMagicAttack] != 35 {
		t.Fatalf("percentages %v, want hp 70 and attack 35", bonuses.Percent)
	}
	if hero.MaxHP != 1700 || hero.Attack != 1350 || hero.MagicAttack != 1350 {
		t.Fatalf("hp %d attack %d magic %d", hero.MaxHP, hero.Attack, hero.MagicAttack)
	}
}

func TestFIX55_JewelProperties(t *testing.T) {
	bonuses := character.NewEquipmentStatBonuses()
	for jewel := character.JewelStrength; jewel <= character.JewelResiRage; jewel++ {
		character.ApplyJewelBonus(&bonuses, jewel, 10+jewel)
	}
	hero := &character.Character{Level: 1}
	hero.RecalculateStats()
	hero.ApplyEquipmentBonuses(bonuses)
	if hero.Strength != 11 || hero.Agility != 12 || hero.Stamina != 13 || hero.Intelligence != 14 || hero.Spirit != 15 || hero.FinalLuck != 16 {
		t.Fatalf("attributes %d %d %d %d %d luck %d", hero.Strength, hero.Agility, hero.Stamina, hero.Intelligence, hero.Spirit, hero.FinalLuck)
	}
	if hero.FinalResiDizzy != 17 || hero.FinalResiConfusion != 18 || hero.FinalResiSleep != 19 || hero.FinalResiPoison != 20 || hero.FinalResiLight != 23 || hero.FinalResiRage != 24 {
		t.Fatalf("resistances %v %v %v %v %v %v", hero.FinalResiDizzy, hero.FinalResiConfusion, hero.FinalResiSleep, hero.FinalResiPoison, hero.FinalResiLight, hero.FinalResiRage)
	}
}
